package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/team/team-know/internal/logger"
	"github.com/team/team-know/internal/model"
	"github.com/team/team-know/internal/retriever"
	"github.com/team/team-know/internal/store"
)

type Service struct {
	store        store.Store
	orchestrator *retriever.Orchestrator
	formatter    retriever.Formatter
}

func New(s store.Store, orch *retriever.Orchestrator, fmt retriever.Formatter) *Service {
	return &Service{
		store:        s,
		orchestrator: orch,
		formatter:    fmt,
	}
}

// --- Init / Check ---

func (s *Service) InitRepo(repoURL, repoName, domain string) (*model.Repo, bool, error) {
	repo, err := s.store.GetRepo(repoURL)
	if err == nil {
		return repo, true, nil
	}
	if !errors.Is(err, store.ErrNotFound) {
		return nil, false, fmt.Errorf("check repo: %w", err)
	}

	repo = &model.Repo{
		URL:       repoURL,
		Name:      repoName,
		Domain:    domain,
		Layers:    model.Layers{},
		UpdatedAt: time.Now(),
	}
	if err := s.store.SaveRepo(repo); err != nil {
		return nil, false, fmt.Errorf("register repo: %w", err)
	}
	logger.Info("service", "repo registered", "url", repoURL, "name", repoName)
	return repo, false, nil
}

// --- Save layers ---

func (s *Service) SaveLayers(repoURL string, layers model.Layers, mode, updatedBy string) (*model.Repo, error) {
	repo, err := s.store.GetRepo(repoURL)
	if err != nil {
		return nil, fmt.Errorf("repo not found: %w", err)
	}

	now := time.Now()

	switch mode {
	case "full":
		if layers.Rules.Content != "" {
			repo.Layers.Rules = layers.Rules
		}
		if layers.Patterns.Items != nil {
			repo.Layers.Patterns = layers.Patterns
		}
		if layers.Knowledge.Items != nil {
			repo.Layers.Knowledge = layers.Knowledge
		}
		if layers.Specs.Items != nil {
			repo.Layers.Specs = layers.Specs
		}
	case "merge":
		mergeLayers(&repo.Layers, &layers)
	default:
		return nil, fmt.Errorf("unknown update mode: %s", mode)
	}

	repo.UpdatedAt = now
	repo.UpdatedBy = updatedBy

	if layers.Rules.Content != "" {
		repo.Layers.Rules.UpdatedAt = now
	}
	if len(layers.Patterns.Items) > 0 {
		repo.Layers.Patterns.UpdatedAt = now
	}
	if len(layers.Knowledge.Items) > 0 {
		repo.Layers.Knowledge.UpdatedAt = now
	}
	if len(layers.Specs.Items) > 0 {
		repo.Layers.Specs.UpdatedAt = now
	}

	if err := s.store.SaveRepo(repo); err != nil {
		return nil, fmt.Errorf("save repo: %w", err)
	}

	logger.Info("service", "layers saved", "repo", repoURL, "mode", mode, "by", updatedBy)
	return repo, nil
}

// --- Pull: get merged layers ---

func (s *Service) GetMergedLayers(repoURL string) (*model.Layers, error) {
	repo, err := s.store.GetRepo(repoURL)
	if err != nil {
		return nil, err
	}

	global, _ := s.store.GetGlobal()
	var domainLayers *model.Layers
	if repo.Domain != "" {
		domainLayers, _ = s.store.GetDomain(repo.Domain)
	}

	merged := mergeThreeLevels(global, domainLayers, &repo.Layers)
	return merged, nil
}

func (s *Service) FormatOutput(layers *model.Layers, formats []string) map[string]string {
	return s.formatter.Format(layers, formats)
}

// --- Search ---

const maxSearchLimit = 100

func (s *Service) Search(ctx context.Context, repoURL, query, kType string, limit int) (*model.SearchResult, error) {
	if limit <= 0 {
		limit = retriever.DefaultSearchLimit
	}
	if limit > maxSearchLimit {
		limit = maxSearchLimit
	}

	if query == "" {
		q := model.SearchQuery{
			RepoURL: repoURL,
			Type:    kType,
			Limit:   limit,
		}
		result, err := s.orchestrator.Search(ctx, q)
		if err != nil {
			return nil, err
		}
		return result, nil
	}

	// Tier 1: repo-level knowledge
	q := model.SearchQuery{
		RepoURL: repoURL,
		Text:    query,
		Type:    kType,
		Scope:   "repo",
		Limit:   limit,
	}
	result, err := s.orchestrator.Search(ctx, q)
	if err != nil {
		return nil, err
	}
	if len(result.Items) >= limit {
		s.trackHitsAsync(result.Items)
		return result, nil
	}

	// Tier 2: domain-level knowledge
	repo, _ := s.store.GetRepo(repoURL)
	if repo != nil && repo.Domain != "" {
		q2 := model.SearchQuery{
			RepoURL: repoURL,
			Text:    query,
			Type:    kType,
			Scope:   "domain",
			Limit:   limit - len(result.Items),
		}
		domainResult, err := s.orchestrator.Search(ctx, q2)
		if err == nil {
			result.Items = append(result.Items, domainResult.Items...)
		} else {
			logger.Warn("service", "domain search failed", "query", query, "err", err)
		}
		if len(result.Items) >= limit {
			s.trackHitsAsync(result.Items)
			return result, nil
		}
	}

	// Tier 3: global knowledge
	q3 := model.SearchQuery{
		RepoURL: repoURL,
		Text:    query,
		Type:    kType,
		Scope:   "global",
		Limit:   limit - len(result.Items),
	}
	globalResult, err := s.orchestrator.Search(ctx, q3)
	if err == nil {
		result.Items = append(result.Items, globalResult.Items...)
	} else {
		logger.Warn("service", "global search failed", "query", query, "err", err)
	}

	if len(result.Items) > limit {
		result.Items = result.Items[:limit]
	}

	s.trackHitsAsync(result.Items)

	logger.Debug("service", "search complete", "query", query, "results", len(result.Items))
	return result, nil
}

func (s *Service) trackHitsAsync(items []model.SearchHit) {
	if len(items) == 0 {
		return
	}
	var ids []string
	for _, hit := range items {
		if hit.Item.ID != "" {
			ids = append(ids, hit.Item.ID)
		}
	}
	if len(ids) > 0 {
		go func() {
			s.store.IncrementHitCount(ids)
		}()
	}
}

// --- Repo & Domain management ---

func (s *Service) GetRepo(repoURL string) (*model.Repo, error) {
	return s.store.GetRepo(repoURL)
}

func (s *Service) ListRepos(domain string) ([]*model.Repo, error) {
	return s.store.ListRepos(domain)
}

func (s *Service) DeleteRepo(repoURL string) error {
	logger.Info("service", "deleting repo", "url", repoURL)
	return s.store.DeleteRepo(repoURL)
}

func (s *Service) DeleteKnowledgeItem(repoURL, itemID string) error {
	logger.Info("service", "deleting knowledge item", "repo", repoURL, "id", itemID)
	return s.store.DeleteKnowledgeItem(repoURL, itemID)
}

func (s *Service) MarkKnowledgeUseful(itemID string) {
	s.store.IncrementUsefulCount(itemID)
	logger.Debug("service", "knowledge marked useful", "id", itemID)
}

// --- Review workflow ---

func (s *Service) ListKnowledgeByStatus(status string, limit, offset int) ([]model.KnowledgeItem, int, error) {
	if limit <= 0 {
		limit = 20
	}
	return s.store.ListKnowledgeByStatus(status, limit, offset)
}

func (s *Service) ApproveKnowledge(itemID, reviewedBy string) error {
	logger.Info("service", "approving knowledge", "id", itemID, "by", reviewedBy)
	return s.store.UpdateKnowledgeStatus(itemID, "approved", reviewedBy)
}

func (s *Service) RejectKnowledge(itemID, reviewedBy string) error {
	logger.Info("service", "rejecting knowledge", "id", itemID, "by", reviewedBy)
	return s.store.UpdateKnowledgeStatus(itemID, "rejected", reviewedBy)
}

func (s *Service) RevokeKnowledge(itemID, reviewedBy string) error {
	logger.Info("service", "revoking knowledge to pending", "id", itemID, "by", reviewedBy)
	return s.store.UpdateKnowledgeStatus(itemID, "auto", reviewedBy)
}

func (s *Service) DeleteKnowledgeByID(itemID string) error {
	logger.Info("service", "deleting knowledge by id", "id", itemID)
	return s.store.DeleteKnowledgeItemByID(itemID)
}

func (s *Service) EditAndApproveKnowledge(item *model.KnowledgeItem, reviewedBy string) error {
	item.Status = "approved"
	logger.Info("service", "editing and approving knowledge", "id", item.ID, "by", reviewedBy)
	return s.store.UpdateKnowledgeItem(item)
}

func (s *Service) UpdateRepoDomain(repoURL, domain string) error {
	logger.Info("service", "updating repo domain", "repo", repoURL, "domain", domain)
	return s.store.UpdateRepoDomain(repoURL, domain)
}

func (s *Service) ListDomains() ([]string, error) {
	return s.store.ListDomains()
}

func (s *Service) CreateDomain(domain string) error {
	logger.Info("service", "creating domain", "domain", domain)
	return s.store.CreateDomain(domain)
}

func (s *Service) GetGlobal() (*model.Layers, error) {
	return s.store.GetGlobal()
}

func (s *Service) SaveGlobal(layers *model.Layers) error {
	logger.Info("service", "saving global layers")
	return s.store.SaveGlobal(layers)
}

func (s *Service) GetDomain(domain string) (*model.Layers, error) {
	return s.store.GetDomain(domain)
}

func (s *Service) SaveDomain(domain string, layers *model.Layers) error {
	logger.Info("service", "saving domain layers", "domain", domain)
	return s.store.SaveDomain(domain, layers)
}
