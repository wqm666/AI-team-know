package retriever

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/wqm666/AI-team-know/internal/logger"
	"github.com/wqm666/AI-team-know/internal/model"
)

type FTSRetriever struct {
	db *sql.DB
}

func NewFTSRetriever(db *sql.DB) *FTSRetriever {
	return &FTSRetriever{db: db}
}

func (r *FTSRetriever) Name() string { return "fts" }

func (r *FTSRetriever) CanHandle(q model.SearchQuery) bool {
	return r.db != nil && q.Text != ""
}

func (r *FTSRetriever) Search(query model.SearchQuery) ([]model.SearchHit, error) {
	if len(strings.Fields(query.Text)) == 0 {
		return nil, nil
	}

	limit := query.Limit
	if limit <= 0 {
		limit = 10
	}

	// Use plainto_tsquery to safely handle user input (prevents SQL injection via tsquery operators)
	sqlStr := `
		SELECT id, repo_url, domain, scope, type, title, content, tags, status,
		       ts_rank(to_tsvector('simple', title || ' ' || content), plainto_tsquery('simple', $1)) AS score
		FROM knowledge
		WHERE to_tsvector('simple', title || ' ' || content) @@ plainto_tsquery('simple', $1)
	`
	args := []any{query.Text}
	argIdx := 2

	if query.Type != "" {
		sqlStr += ` AND type = $` + itoa(argIdx)
		args = append(args, query.Type)
		argIdx++
	}

	switch query.Scope {
	case "repo":
		sqlStr += ` AND repo_url = $` + itoa(argIdx) + ` AND scope = 'repo'`
		args = append(args, query.RepoURL)
		argIdx++
	case "domain":
		sqlStr += ` AND scope = 'domain'`
		if query.RepoURL != "" {
			sqlStr += ` AND domain = (SELECT domain FROM repos WHERE url = $` + itoa(argIdx) + `)`
			args = append(args, query.RepoURL)
			argIdx++
		}
	case "global":
		sqlStr += ` AND scope = 'global'`
	default:
		if query.RepoURL != "" {
			sqlStr += ` AND (repo_url = $` + itoa(argIdx) + ` OR scope = 'domain' OR scope = 'global')`
			args = append(args, query.RepoURL)
			argIdx++
		}
	}

	sqlStr += ` ORDER BY score DESC LIMIT $` + itoa(argIdx)
	args = append(args, limit)

	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		logger.Warn("fts", "query failed", "err", err, "query", query.Text)
		return nil, fmt.Errorf("fts query: %w", err)
	}
	defer rows.Close()

	var hits []model.SearchHit
	for rows.Next() {
		var item model.KnowledgeItem
		var repoURL, domain, scope string
		var score float64
		var tags []byte

		if err := rows.Scan(&item.ID, &repoURL, &domain, &scope, &item.Type,
			&item.Title, &item.Content, &tags, &item.Status, &score); err != nil {
			logger.Warn("fts", "failed to scan row", "err", err)
			continue
		}
		item.Tags = parsePgTags(tags)

		source := "global"
		if scope == "repo" {
			source = "repo:" + repoURL
		} else if scope == "domain" {
			source = "domain:" + domain
		}

		hits = append(hits, model.SearchHit{
			Item:      item,
			Score:     normalizeRank(score),
			Source:    source,
			Retriever: "fts",
		})
	}

	logger.Debug("fts", "search complete", "query", query.Text, "hits", len(hits))
	return hits, nil
}

func normalizeRank(rank float64) float64 {
	if rank > 1 {
		return 1
	}
	if rank < 0 {
		return 0
	}
	return rank
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}

func parsePgTags(data []byte) []string {
	s := string(data)
	if s == "" || s == "{}" {
		return nil
	}
	s = s[1 : len(s)-1]
	if s == "" {
		return nil
	}
	var tags []string
	for _, t := range strings.Split(s, ",") {
		t = strings.Trim(t, `" `)
		if t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}
