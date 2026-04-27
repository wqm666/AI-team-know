package pgstore

import (
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/team/team-know/internal/logger"
	"github.com/team/team-know/internal/model"
	"github.com/team/team-know/internal/store"
)

type PgStore struct {
	db       *sql.DB
	embedder interface {
		Embed(string) ([]float64, error)
	}
}

const maxPatternContentLen = 50000

type Options struct {
	EmbeddingDimensions int
	MaxOpenConns        int
	MaxIdleConns        int
}

func New(dsn string, opts ...Options) (*PgStore, error) {
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	dims := opt.EmbeddingDimensions
	if dims <= 0 {
		dims = defaultEmbeddingDimensions
	}
	maxOpen := opt.MaxOpenConns
	if maxOpen <= 0 {
		maxOpen = 20
	}
	maxIdle := opt.MaxIdleConns
	if maxIdle <= 0 {
		maxIdle = 5
	}

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("open pg: %w", err)
	}
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("ping pg: %w", err)
	}
	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(30 * time.Second)

	if _, err := db.Exec(schemaSQL(dims)); err != nil {
		return nil, fmt.Errorf("init schema: %w", err)
	}

	logger.Info("pgstore", "store initialized", "driver", "postgres", "embedding_dims", dims, "max_open", maxOpen, "max_idle", maxIdle)
	return &PgStore{db: db}, nil
}

func (s *PgStore) DB() *sql.DB { return s.db }

// --- Repo operations ---

func (s *PgStore) GetRepo(repoURL string) (*model.Repo, error) {
	row := s.db.QueryRow(`
		SELECT id, url, name, domain, rules_content, rules_updated,
		       patterns_json, patterns_updated, specs_json, specs_updated,
		       updated_at, updated_by
		FROM repos WHERE url = $1`, repoURL)

	repo, err := scanRepo(row)
	if err != nil {
		return nil, err
	}
	kl, err := s.getKnowledgeLayer(repo.URL)
	if err != nil {
		logger.Warn("pgstore", "failed to load knowledge layer", "repo", repo.URL, "err", err)
	}
	repo.Layers.Knowledge = kl
	return repo, nil
}

func (s *PgStore) ListRepos(domain string) ([]*model.Repo, error) {
	var rows *sql.Rows
	var err error
	if domain != "" {
		rows, err = s.db.Query(`
			SELECT id, url, name, domain, rules_content, rules_updated,
			       patterns_json, patterns_updated, specs_json, specs_updated,
			       updated_at, updated_by
			FROM repos WHERE domain = $1 ORDER BY updated_at DESC`, domain)
	} else {
		rows, err = s.db.Query(`
			SELECT id, url, name, domain, rules_content, rules_updated,
			       patterns_json, patterns_updated, specs_json, specs_updated,
			       updated_at, updated_by
			FROM repos ORDER BY updated_at DESC`)
	}
	if err != nil {
		return nil, fmt.Errorf("list repos: %w", err)
	}
	defer rows.Close()

	var repos []*model.Repo
	for rows.Next() {
		repo, err := scanRepoRows(rows)
		if err != nil {
			logger.Warn("pgstore", "failed to scan repo row", "err", err)
			continue
		}
		kl, err := s.getKnowledgeLayer(repo.URL)
		if err != nil {
			logger.Warn("pgstore", "failed to load knowledge layer", "repo", repo.URL, "err", err)
		}
		repo.Layers.Knowledge = kl
		repos = append(repos, repo)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate repos: %w", err)
	}
	return repos, nil
}

func (s *PgStore) SaveRepo(repo *model.Repo) error {
	if repo.ID == "" {
		repo.ID = hashURL(repo.URL)
	}

	patternsJSON, err := json.Marshal(repo.Layers.Patterns.Items)
	if err != nil {
		return fmt.Errorf("marshal patterns: %w", err)
	}
	specsJSON, err := json.Marshal(repo.Layers.Specs.Items)
	if err != nil {
		return fmt.Errorf("marshal specs: %w", err)
	}
	now := time.Now()

	_, err = s.db.Exec(`
		INSERT INTO repos (id, url, name, domain, rules_content, rules_updated,
		                    patterns_json, patterns_updated, specs_json, specs_updated,
		                    updated_at, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (url) DO UPDATE SET
			name = EXCLUDED.name,
			domain = EXCLUDED.domain,
			rules_content = EXCLUDED.rules_content,
			rules_updated = EXCLUDED.rules_updated,
			patterns_json = EXCLUDED.patterns_json,
			patterns_updated = EXCLUDED.patterns_updated,
			specs_json = EXCLUDED.specs_json,
			specs_updated = EXCLUDED.specs_updated,
			updated_at = EXCLUDED.updated_at,
			updated_by = EXCLUDED.updated_by`,
		repo.ID, repo.URL, repo.Name, repo.Domain,
		repo.Layers.Rules.Content, nullTime(repo.Layers.Rules.UpdatedAt),
		string(patternsJSON), nullTime(repo.Layers.Patterns.UpdatedAt),
		string(specsJSON), nullTime(repo.Layers.Specs.UpdatedAt),
		now, repo.UpdatedBy,
	)
	if err != nil {
		return fmt.Errorf("upsert repo: %w", err)
	}

	if len(repo.Layers.Knowledge.Items) > 0 {
		if err := s.saveKnowledgeItems(repo.URL, repo.Domain, "repo", repo.Layers.Knowledge.Items); err != nil {
			return fmt.Errorf("save knowledge items: %w", err)
		}
	}

	if len(repo.Layers.Patterns.Items) > 0 {
		var patternItems []model.KnowledgeItem
		for _, p := range repo.Layers.Patterns.Items {
			pid := p.ID
			if pid == "" {
				pid = "pattern-" + strings.ToLower(strings.ReplaceAll(p.Name, " ", "-"))
			}
			content := p.Description
			if len(p.Files) > 0 {
				content += "\n\n## 代码文件\n"
				for name, code := range p.Files {
					if len(content)+len(code) > maxPatternContentLen {
						content += "\n### " + name + "\n*(truncated: file too large)*\n"
						continue
					}
					content += "\n### " + name + "\n```\n" + code + "\n```\n"
				}
			}
			patternItems = append(patternItems, model.KnowledgeItem{
				ID:      pid,
				Type:    "pattern",
				Title:   p.Name,
				Content: content,
				Status:  "approved",
			})
		}
		if err := s.saveKnowledgeItems(repo.URL, repo.Domain, "repo", patternItems); err != nil {
			return fmt.Errorf("save pattern items: %w", err)
		}
	}

	if len(repo.Layers.Specs.Items) > 0 {
		var specItems []model.KnowledgeItem
		for i, sp := range repo.Layers.Specs.Items {
			sid := sp.ID
			if sid == "" {
				sid = fmt.Sprintf("spec-%d", i+1)
			}
			title := sp.Title
			if title == "" {
				title = fmt.Sprintf("接口规范 #%d", i+1)
			}
			specItems = append(specItems, model.KnowledgeItem{
				ID:      sid,
				Type:    "spec",
				Title:   title,
				Content: sp.Content,
				Status:  "approved",
			})
		}
		if err := s.saveKnowledgeItems(repo.URL, repo.Domain, "repo", specItems); err != nil {
			return fmt.Errorf("save spec items: %w", err)
		}
	}

	logger.Debug("pgstore", "repo saved", "url", repo.URL)
	return nil
}

func (s *PgStore) IncrementHitCount(ids []string) {
	if len(ids) == 0 {
		return
	}
	placeholders := make([]string, len(ids))
	args := make([]any, len(ids))
	for i, id := range ids {
		placeholders[i] = fmt.Sprintf("$%d", i+1)
		args[i] = id
	}
	query := fmt.Sprintf("UPDATE knowledge SET hit_count = hit_count + 1 WHERE id IN (%s)",
		strings.Join(placeholders, ","))
	if _, err := s.db.Exec(query, args...); err != nil {
		logger.Warn("pgstore", "failed to increment hit count", "err", err, "ids", strings.Join(ids, ","))
	}
}

func (s *PgStore) IncrementUsefulCount(id string) {
	if _, err := s.db.Exec("UPDATE knowledge SET useful_count = useful_count + 1 WHERE id = $1", id); err != nil {
		logger.Warn("pgstore", "failed to increment useful count", "err", err, "id", id)
	}
}

func (s *PgStore) DeleteKnowledgeItem(repoURL, itemID string) error {
	result, err := s.db.Exec(`DELETE FROM knowledge WHERE repo_url = $1 AND id = $2`, repoURL, itemID)
	if err != nil {
		return fmt.Errorf("delete knowledge item: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		logger.Warn("pgstore", "failed to get rows affected", "op", "delete", "repo", repoURL, "id", itemID, "err", err)
	}
	logger.Info("pgstore", "knowledge item deleted", "repo", repoURL, "id", itemID, "affected", n)
	return nil
}

func (s *PgStore) ListKnowledgeByStatus(status string, limit, offset int) ([]model.KnowledgeItem, int, error) {
	var total int
	if status != "" {
		err := s.db.QueryRow(`SELECT COUNT(*) FROM knowledge WHERE status = $1`, status).Scan(&total)
		if err != nil {
			return nil, 0, fmt.Errorf("count knowledge: %w", err)
		}
	} else {
		err := s.db.QueryRow(`SELECT COUNT(*) FROM knowledge`).Scan(&total)
		if err != nil {
			return nil, 0, fmt.Errorf("count knowledge: %w", err)
		}
	}

	var rows *sql.Rows
	var err error
	if status != "" {
		rows, err = s.db.Query(`
			SELECT id, repo_url, type, title, content, tags, status, hit_count, useful_count, created_at
			FROM knowledge WHERE status = $1
			ORDER BY created_at DESC
			LIMIT $2 OFFSET $3`, status, limit, offset)
	} else {
		rows, err = s.db.Query(`
			SELECT id, repo_url, type, title, content, tags, status, hit_count, useful_count, created_at
			FROM knowledge
			ORDER BY created_at DESC
			LIMIT $1 OFFSET $2`, limit, offset)
	}
	if err != nil {
		return nil, 0, fmt.Errorf("list knowledge: %w", err)
	}
	defer rows.Close()

	var items []model.KnowledgeItem
	for rows.Next() {
		var item model.KnowledgeItem
		var repoURL string
		var tags []byte
		if err := rows.Scan(&item.ID, &repoURL, &item.Type, &item.Title, &item.Content, &tags, &item.Status, &item.HitCount, &item.UsefulCount, &item.CreatedAt); err != nil {
			logger.Warn("pgstore", "failed to scan knowledge item", "err", err)
			continue
		}
		item.Tags = parsePgArray(tags)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, fmt.Errorf("iterate knowledge: %w", err)
	}
	return items, total, nil
}

func (s *PgStore) UpdateKnowledgeStatus(itemID, status, reviewedBy string) error {
	result, err := s.db.Exec(`UPDATE knowledge SET status = $1, updated_at = NOW() WHERE id = $2`, status, itemID)
	if err != nil {
		return fmt.Errorf("update knowledge status for %s: %w", itemID, err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		logger.Warn("pgstore", "failed to get rows affected", "op", "update_status", "id", itemID, "err", err)
	}
	if n == 0 {
		return store.ErrNotFound
	}
	logger.Info("pgstore", "knowledge status updated", "id", itemID, "status", status, "by", reviewedBy)
	return nil
}

func (s *PgStore) UpdateKnowledgeItem(item *model.KnowledgeItem) error {
	result, err := s.db.Exec(`
		UPDATE knowledge SET title = $1, content = $2, tags = $3, status = $4, updated_at = NOW()
		WHERE id = $5`,
		item.Title, item.Content, pgArray(item.Tags), item.Status, item.ID)
	if err != nil {
		return fmt.Errorf("update knowledge item %s: %w", item.ID, err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		logger.Warn("pgstore", "failed to get rows affected", "op", "update_item", "id", item.ID, "err", err)
	}
	if n == 0 {
		return store.ErrNotFound
	}
	logger.Info("pgstore", "knowledge item updated", "id", item.ID)
	return nil
}

func (s *PgStore) DeleteKnowledgeItemByID(itemID string) error {
	result, err := s.db.Exec(`DELETE FROM knowledge WHERE id = $1`, itemID)
	if err != nil {
		return fmt.Errorf("delete knowledge item: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	logger.Info("pgstore", "knowledge item deleted by id", "id", itemID)
	return nil
}

func (s *PgStore) DeleteRepo(repoURL string) error {
	_, err := s.db.Exec(`DELETE FROM repos WHERE url = $1`, repoURL)
	if err != nil {
		return fmt.Errorf("delete repo: %w", err)
	}
	_, err = s.db.Exec(`DELETE FROM knowledge WHERE repo_url = $1 AND scope = 'repo'`, repoURL)
	if err != nil {
		return fmt.Errorf("delete repo knowledge: %w", err)
	}
	logger.Info("pgstore", "repo deleted", "url", repoURL)
	return nil
}

// --- Global layers ---

func (s *PgStore) GetGlobal() (*model.Layers, error) {
	return s.getScopedLayers("__global__", "global")
}

func (s *PgStore) SaveGlobal(layers *model.Layers) error {
	return s.saveScopedLayers("__global__", "", "global", layers)
}

// --- Domain layers ---

func (s *PgStore) GetDomain(domain string) (*model.Layers, error) {
	return s.getScopedLayers("__domain__:"+domain, "domain")
}

func (s *PgStore) SaveDomain(domain string, layers *model.Layers) error {
	return s.saveScopedLayers("__domain__:"+domain, domain, "domain", layers)
}

func (s *PgStore) ListDomains() ([]string, error) {
	rows, err := s.db.Query(`
		SELECT DISTINCT d FROM (
			SELECT domain AS d FROM repos WHERE domain != '' AND url NOT LIKE '__domain__:%'
			UNION
			SELECT REPLACE(url, '__domain__:', '') AS d FROM repos WHERE url LIKE '__domain__:%'
		) sub ORDER BY d`)
	if err != nil {
		return nil, fmt.Errorf("list domains: %w", err)
	}
	defer rows.Close()

	var domains []string
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			logger.Warn("pgstore", "failed to scan domain", "err", err)
			continue
		}
		domains = append(domains, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate domains: %w", err)
	}
	return domains, nil
}

func (s *PgStore) UpdateRepoDomain(repoURL, domain string) error {
	result, err := s.db.Exec(`UPDATE repos SET domain = $1, updated_at = NOW() WHERE url = $2`, domain, repoURL)
	if err != nil {
		return fmt.Errorf("update repo domain: %w", err)
	}
	n, _ := result.RowsAffected()
	if n == 0 {
		return store.ErrNotFound
	}
	if _, err := s.db.Exec(`UPDATE knowledge SET domain = $1 WHERE repo_url = $2 AND scope = 'repo'`, domain, repoURL); err != nil {
		logger.Warn("pgstore", "failed to update knowledge domain", "repo", repoURL, "err", err)
	}
	logger.Info("pgstore", "repo domain updated", "repo", repoURL, "domain", domain)
	return nil
}

func (s *PgStore) CreateDomain(domain string) error {
	return s.SaveDomain(domain, &model.Layers{})
}

// --- Knowledge helpers ---

func (s *PgStore) saveKnowledgeItems(repoURL, domain, scope string, items []model.KnowledgeItem) error {
	var savedIDs []string
	for _, item := range items {
		if item.ID == "" {
			item.ID = "auto-" + uuid.New().String()[:8]
		}

		_, err := s.db.Exec(`
			INSERT INTO knowledge (id, repo_url, domain, scope, type, title, content, tags, status, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, NOW())
			ON CONFLICT (id) DO UPDATE SET
				type = EXCLUDED.type, title = EXCLUDED.title, content = EXCLUDED.content,
				tags = EXCLUDED.tags, status = EXCLUDED.status,
				updated_at = NOW()`,
			item.ID, repoURL, domain, scope,
			item.Type, item.Title, item.Content,
			pgArray(item.Tags), item.Status,
		)
		if err != nil {
			return fmt.Errorf("save knowledge %s: %w", item.ID, err)
		}
		savedIDs = append(savedIDs, item.ID)
	}

	if s.embedder != nil && len(savedIDs) > 0 {
		go func() {
			for _, id := range savedIDs {
				s.updateEmbeddingForItem(id)
			}
		}()
	}

	return nil
}

func (s *PgStore) updateEmbeddingForItem(id string) {
	var title, content string
	var tags []byte
	err := s.db.QueryRow(`SELECT title, content, tags FROM knowledge WHERE id = $1`, id).Scan(&title, &content, &tags)
	if err != nil {
		logger.Warn("pgstore", "embedding: failed to read item", "id", id, "err", err)
		return
	}

	text := title + "\n" + content + "\n" + string(tags)
	vec, err := s.embedder.Embed(text)
	if err != nil {
		logger.Warn("pgstore", "embedding: generation failed", "id", id, "err", err)
		return
	}
	if len(vec) == 0 {
		return
	}

	vecStr := vectorToStr(vec)
	if _, err := s.db.Exec(`UPDATE knowledge SET embedding = $1::vector WHERE id = $2`, vecStr, id); err != nil {
		logger.Warn("pgstore", "embedding: update failed", "id", id, "err", err)
	}
}

func (s *PgStore) getKnowledgeLayer(repoURL string) (model.KnowledgeLayer, error) {
	rows, err := s.db.Query(`
		SELECT id, type, title, content, tags, status, hit_count, useful_count, created_at
		FROM knowledge WHERE repo_url = $1 ORDER BY updated_at DESC`, repoURL)
	if err != nil {
		return model.KnowledgeLayer{}, fmt.Errorf("query knowledge: %w", err)
	}
	defer rows.Close()

	var items []model.KnowledgeItem
	for rows.Next() {
		var item model.KnowledgeItem
		var tags []byte
		if err := rows.Scan(&item.ID, &item.Type, &item.Title, &item.Content, &tags, &item.Status, &item.HitCount, &item.UsefulCount, &item.CreatedAt); err != nil {
			logger.Warn("pgstore", "failed to scan knowledge item", "repo", repoURL, "err", err)
			continue
		}
		item.Tags = parsePgArray(tags)
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return model.KnowledgeLayer{}, fmt.Errorf("iterate knowledge layer: %w", err)
	}
	return model.KnowledgeLayer{Items: items, UpdatedAt: time.Now()}, nil
}

// --- Scoped layers (global/domain stored as pseudo-repos) ---

func (s *PgStore) getScopedLayers(scopeKey, scope string) (*model.Layers, error) {
	row := s.db.QueryRow(`
		SELECT rules_content, patterns_json, specs_json
		FROM repos WHERE url = $1`, scopeKey)

	var rulesContent string
	var patternsJSON, specsJSON []byte
	err := row.Scan(&rulesContent, &patternsJSON, &specsJSON)
	if err != nil {
		return &model.Layers{}, nil
	}

	layers := &model.Layers{}
	layers.Rules.Content = rulesContent
	if err := json.Unmarshal(patternsJSON, &layers.Patterns.Items); err != nil {
		logger.Warn("pgstore", "failed to unmarshal patterns", "scope", scope, "err", err)
	}
	if err := json.Unmarshal(specsJSON, &layers.Specs.Items); err != nil {
		logger.Warn("pgstore", "failed to unmarshal specs", "scope", scope, "err", err)
	}

	kl, _ := s.getKnowledgeLayer(scopeKey)
	layers.Knowledge = kl

	return layers, nil
}

func (s *PgStore) saveScopedLayers(scopeKey, domain, scope string, layers *model.Layers) error {
	patternsJSON, err := json.Marshal(layers.Patterns.Items)
	if err != nil {
		return fmt.Errorf("marshal patterns: %w", err)
	}
	specsJSON, err := json.Marshal(layers.Specs.Items)
	if err != nil {
		return fmt.Errorf("marshal specs: %w", err)
	}

	_, err = s.db.Exec(`
		INSERT INTO repos (id, url, name, domain, rules_content, patterns_json, specs_json, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, NOW())
		ON CONFLICT (url) DO UPDATE SET
			rules_content = EXCLUDED.rules_content,
			patterns_json = EXCLUDED.patterns_json,
			specs_json = EXCLUDED.specs_json,
			updated_at = NOW()`,
		hashURL(scopeKey), scopeKey, scope, domain,
		layers.Rules.Content, string(patternsJSON), string(specsJSON),
	)
	if err != nil {
		return fmt.Errorf("save scoped layers: %w", err)
	}

	if len(layers.Knowledge.Items) > 0 {
		return s.saveKnowledgeItems(scopeKey, domain, scope, layers.Knowledge.Items)
	}
	return nil
}

// --- Scan helpers ---

func scanRepo(row *sql.Row) (*model.Repo, error) {
	var repo model.Repo
	var rulesUpdated, patternsUpdated, specsUpdated sql.NullTime
	var patternsJSON, specsJSON []byte

	err := row.Scan(
		&repo.ID, &repo.URL, &repo.Name, &repo.Domain,
		&repo.Layers.Rules.Content, &rulesUpdated,
		&patternsJSON, &patternsUpdated,
		&specsJSON, &specsUpdated,
		&repo.UpdatedAt, &repo.UpdatedBy,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, store.ErrNotFound
		}
		return nil, err
	}

	if rulesUpdated.Valid {
		repo.Layers.Rules.UpdatedAt = rulesUpdated.Time
	}
	if err := json.Unmarshal(patternsJSON, &repo.Layers.Patterns.Items); err != nil {
		return nil, fmt.Errorf("unmarshal patterns for %s: %w", repo.URL, err)
	}
	if patternsUpdated.Valid {
		repo.Layers.Patterns.UpdatedAt = patternsUpdated.Time
	}
	if err := json.Unmarshal(specsJSON, &repo.Layers.Specs.Items); err != nil {
		return nil, fmt.Errorf("unmarshal specs for %s: %w", repo.URL, err)
	}
	if specsUpdated.Valid {
		repo.Layers.Specs.UpdatedAt = specsUpdated.Time
	}

	return &repo, nil
}

func scanRepoRows(rows *sql.Rows) (*model.Repo, error) {
	var repo model.Repo
	var rulesUpdated, patternsUpdated, specsUpdated sql.NullTime
	var patternsJSON, specsJSON []byte

	err := rows.Scan(
		&repo.ID, &repo.URL, &repo.Name, &repo.Domain,
		&repo.Layers.Rules.Content, &rulesUpdated,
		&patternsJSON, &patternsUpdated,
		&specsJSON, &specsUpdated,
		&repo.UpdatedAt, &repo.UpdatedBy,
	)
	if err != nil {
		return nil, err
	}

	if rulesUpdated.Valid {
		repo.Layers.Rules.UpdatedAt = rulesUpdated.Time
	}
	if err := json.Unmarshal(patternsJSON, &repo.Layers.Patterns.Items); err != nil {
		return nil, fmt.Errorf("unmarshal patterns for %s: %w", repo.URL, err)
	}
	if patternsUpdated.Valid {
		repo.Layers.Patterns.UpdatedAt = patternsUpdated.Time
	}
	if err := json.Unmarshal(specsJSON, &repo.Layers.Specs.Items); err != nil {
		return nil, fmt.Errorf("unmarshal specs for %s: %w", repo.URL, err)
	}
	if specsUpdated.Valid {
		repo.Layers.Specs.UpdatedAt = specsUpdated.Time
	}

	return &repo, nil
}

// --- Utility ---

func hashURL(url string) string {
	h := sha256.Sum256([]byte(url))
	return fmt.Sprintf("%x", h[:8])
}

func nullTime(t time.Time) sql.NullTime {
	if t.IsZero() {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t, Valid: true}
}

func pgArray(tags []string) string {
	if len(tags) == 0 {
		return "{}"
	}
	result := "{"
	for i, t := range tags {
		if i > 0 {
			result += ","
		}
		escaped := strings.ReplaceAll(t, `\`, `\\`)
		escaped = strings.ReplaceAll(escaped, `"`, `\"`)
		result += `"` + escaped + `"`
	}
	return result + "}"
}

func parsePgArray(data []byte) []string {
	s := string(data)
	if s == "" || s == "{}" {
		return nil
	}
	s = s[1 : len(s)-1]
	if s == "" {
		return nil
	}
	var result []string
	for _, part := range splitPgArray(s) {
		part = trimQuotes(part)
		if part != "" {
			result = append(result, part)
		}
	}
	return result
}

func splitPgArray(s string) []string {
	var parts []string
	var current []byte
	inQuote := false
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && inQuote && i+1 < len(s):
			current = append(current, s[i], s[i+1])
			i++
		case s[i] == '"':
			inQuote = !inQuote
			current = append(current, s[i])
		case s[i] == ',' && !inQuote:
			parts = append(parts, string(current))
			current = current[:0]
		default:
			current = append(current, s[i])
		}
	}
	if len(current) > 0 {
		parts = append(parts, string(current))
	}
	return parts
}

func trimQuotes(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
		s = strings.ReplaceAll(s, `\\`, `\`)
		s = strings.ReplaceAll(s, `\"`, `"`)
	}
	return s
}
