package filestore

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"github.com/wqm666/AI-team-know/internal/logger"
	"github.com/wqm666/AI-team-know/internal/model"
	"github.com/wqm666/AI-team-know/internal/store"
)

const (
	globalFile = "__global__.json"
	domainPfx  = "__domain__"
	repoPfx    = "repo_"
	indexFile  = "index.json"
)

var safeDomainRe = regexp.MustCompile(`^[a-zA-Z0-9_\-]+$`)

// FileStore implements store.Store using JSON files on disk.
type FileStore struct {
	dir string
	mu  sync.RWMutex
}

// New creates a FileStore rooted at the given directory.
func New(dir string) (*FileStore, error) {
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	fs := &FileStore{dir: dir}
	if _, err := fs.loadIndex(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if err := fs.saveIndex(&index{Repos: map[string]indexEntry{}, Domains: []string{}}); err != nil {
				return nil, err
			}
		} else {
			return nil, fmt.Errorf("index.json is corrupted, please fix manually: %w", err)
		}
	}
	return fs, nil
}

// --- index management ---

type indexEntry struct {
	File   string `json:"file"`
	Name   string `json:"name"`
	Domain string `json:"domain"`
}

type index struct {
	Repos   map[string]indexEntry `json:"repos"` // repo URL -> entry
	Domains []string              `json:"domains"`
}

func (fs *FileStore) loadIndex() (*index, error) {
	data, err := os.ReadFile(filepath.Join(fs.dir, indexFile))
	if err != nil {
		return nil, err
	}
	var idx index
	if err := json.Unmarshal(data, &idx); err != nil {
		return nil, err
	}
	if idx.Repos == nil {
		idx.Repos = make(map[string]indexEntry)
	}
	return &idx, nil
}

func (fs *FileStore) saveIndex(idx *index) error {
	data, err := json.MarshalIndent(idx, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(fs.dir, indexFile), data, 0644)
}

// --- repo operations ---

func (fs *FileStore) GetRepo(repoURL string) (*model.Repo, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	idx, err := fs.loadIndex()
	if err != nil {
		return nil, err
	}
	entry, ok := idx.Repos[repoURL]
	if !ok {
		return nil, fmt.Errorf("repo %s: %w", repoURL, store.ErrNotFound)
	}
	return fs.loadRepo(entry.File)
}

func (fs *FileStore) ListRepos(domain string) ([]*model.Repo, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	idx, err := fs.loadIndex()
	if err != nil {
		return nil, err
	}
	var repos []*model.Repo
	for _, entry := range idx.Repos {
		if domain != "" && entry.Domain != domain {
			continue
		}
		repo, err := fs.loadRepo(entry.File)
		if err != nil {
			logger.Warn("filestore", "skip corrupted repo file", "file", entry.File, "err", err)
			continue
		}
		repos = append(repos, repo)
	}
	return repos, nil
}

func (fs *FileStore) SaveRepo(repo *model.Repo) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	if repo.ID == "" {
		repo.ID = hashURL(repo.URL)
	}
	filename := repoPfx + repo.ID + ".json"

	// Save repo data
	if err := fs.saveJSON(filename, repo); err != nil {
		return err
	}

	// Update index
	idx, err := fs.loadIndex()
	if err != nil {
		idx = &index{Repos: map[string]indexEntry{}, Domains: []string{}}
	}
	idx.Repos[repo.URL] = indexEntry{
		File:   filename,
		Name:   repo.Name,
		Domain: repo.Domain,
	}
	// Ensure domain is tracked
	if repo.Domain != "" {
		found := false
		for _, d := range idx.Domains {
			if d == repo.Domain {
				found = true
				break
			}
		}
		if !found {
			idx.Domains = append(idx.Domains, repo.Domain)
		}
	}
	return fs.saveIndex(idx)
}

func (fs *FileStore) DeleteKnowledgeItem(repoURL, itemID string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	idx, err := fs.loadIndex()
	if err != nil {
		return err
	}
	entry, ok := idx.Repos[repoURL]
	if !ok {
		return fmt.Errorf("repo %s: %w", repoURL, store.ErrNotFound)
	}
	repo, err := fs.loadRepo(entry.File)
	if err != nil {
		return err
	}
	var filtered []model.KnowledgeItem
	for _, item := range repo.Layers.Knowledge.Items {
		if item.ID != itemID {
			filtered = append(filtered, item)
		}
	}
	repo.Layers.Knowledge.Items = filtered
	return fs.saveJSON(entry.File, repo)
}

func (fs *FileStore) IncrementHitCount(_ []string)  {}
func (fs *FileStore) IncrementUsefulCount(_ string) {}

func (fs *FileStore) DeleteRepo(repoURL string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()

	idx, err := fs.loadIndex()
	if err != nil {
		return err
	}
	entry, ok := idx.Repos[repoURL]
	if !ok {
		return nil
	}
	if err := os.Remove(filepath.Join(fs.dir, entry.File)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove repo file %s: %w", entry.File, err)
	}
	delete(idx.Repos, repoURL)
	return fs.saveIndex(idx)
}

// --- global layers ---

func (fs *FileStore) GetGlobal() (*model.Layers, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	return fs.loadLayers(globalFile)
}

func (fs *FileStore) SaveGlobal(layers *model.Layers) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	return fs.saveJSON(globalFile, layers)
}

// --- domain layers ---

func (fs *FileStore) GetDomain(domain string) (*model.Layers, error) {
	if !safeDomainRe.MatchString(domain) {
		return nil, fmt.Errorf("invalid domain name: %s", domain)
	}
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	return fs.loadLayers(domainPfx + domain + ".json")
}

func (fs *FileStore) SaveDomain(domain string, layers *model.Layers) error {
	if !safeDomainRe.MatchString(domain) {
		return fmt.Errorf("invalid domain name: %s", domain)
	}
	fs.mu.Lock()
	defer fs.mu.Unlock()

	if err := fs.saveJSON(domainPfx+domain+".json", layers); err != nil {
		return err
	}
	// Ensure domain is in index
	idx, _ := fs.loadIndex()
	if idx == nil {
		idx = &index{Repos: map[string]indexEntry{}, Domains: []string{}}
	}
	found := false
	for _, d := range idx.Domains {
		if d == domain {
			found = true
			break
		}
	}
	if !found {
		idx.Domains = append(idx.Domains, domain)
		return fs.saveIndex(idx)
	}
	return nil
}

func (fs *FileStore) ListDomains() ([]string, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()

	idx, err := fs.loadIndex()
	if err != nil {
		return nil, err
	}
	return idx.Domains, nil
}

// --- helpers ---

func (fs *FileStore) loadRepo(filename string) (*model.Repo, error) {
	data, err := os.ReadFile(filepath.Join(fs.dir, filename))
	if err != nil {
		return nil, err
	}
	var repo model.Repo
	if err := json.Unmarshal(data, &repo); err != nil {
		return nil, err
	}
	return &repo, nil
}

func (fs *FileStore) loadLayers(filename string) (*model.Layers, error) {
	data, err := os.ReadFile(filepath.Join(fs.dir, filename))
	if err != nil {
		return nil, err
	}
	var layers model.Layers
	if err := json.Unmarshal(data, &layers); err != nil {
		return nil, err
	}
	return &layers, nil
}

func (fs *FileStore) saveJSON(filename string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(fs.dir, filename), data, 0644)
}

func hashURL(url string) string {
	h := sha256.Sum256([]byte(url))
	return fmt.Sprintf("%x", h[:8])
}
