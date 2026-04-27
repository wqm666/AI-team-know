package retriever

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/team/team-know/internal/logger"
	"github.com/team/team-know/internal/model"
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
		limit = DefaultSearchLimit
	}

	// Use plainto_tsquery to safely handle user input (prevents SQL injection via tsquery operators)
	baseSql := `
		SELECT id, repo_url, domain, scope, type, title, content, tags, status,
		       ts_rank(to_tsvector('simple', title || ' ' || content), plainto_tsquery('simple', $1)) AS score
		FROM knowledge
		WHERE to_tsvector('simple', title || ' ' || content) @@ plainto_tsquery('simple', $1)
		  AND status = 'approved'
	`
	b := newSQLBuilder(baseSql, []any{query.Text}, 2)
	b.appendScopeFilter(query)
	b.appendOrderLimit("score DESC")
	b.addArg(limit)

	rows, err := r.db.Query(b.sql, b.args...)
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
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("fts iterate: %w", err)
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
	for _, part := range splitPgArrayElements(s) {
		part = trimPgQuotes(part)
		if part != "" {
			tags = append(tags, part)
		}
	}
	return tags
}

func splitPgArrayElements(s string) []string {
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

func trimPgQuotes(s string) string {
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		s = s[1 : len(s)-1]
		s = strings.ReplaceAll(s, `\\`, `\`)
		s = strings.ReplaceAll(s, `\"`, `"`)
	}
	return s
}
