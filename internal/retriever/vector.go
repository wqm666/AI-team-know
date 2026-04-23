package retriever

import (
	"database/sql"
	"fmt"
	"strings"

	"github.com/wqm666/AI-team-know/internal/logger"
	"github.com/wqm666/AI-team-know/internal/model"
)

type VectorRetriever struct {
	db       *sql.DB
	embedder Embedder
}

func NewVectorRetriever(db *sql.DB, emb Embedder) *VectorRetriever {
	return &VectorRetriever{db: db, embedder: emb}
}

func (r *VectorRetriever) Name() string { return "vector" }

func (r *VectorRetriever) CanHandle(q model.SearchQuery) bool {
	return r.db != nil && r.embedder != nil && q.Text != ""
}

func (r *VectorRetriever) Search(query model.SearchQuery) ([]model.SearchHit, error) {
	queryVec, err := r.embedder.Embed(query.Text)
	if err != nil {
		logger.Warn("vector", "embed query failed", "err", err, "query", query.Text)
		return nil, fmt.Errorf("embed query: %w", err)
	}
	if len(queryVec) == 0 {
		return nil, nil
	}

	limit := query.Limit
	if limit <= 0 {
		limit = 10
	}

	vecLiteral := vectorToString(queryVec)

	sqlStr := `
		SELECT id, repo_url, domain, scope, type, title, content, tags, status,
		       1 - (embedding <=> $1::vector) AS score
		FROM knowledge
		WHERE embedding IS NOT NULL
	`
	args := []any{vecLiteral}
	argIdx := 2

	if query.Type != "" {
		sqlStr += ` AND type = $` + fmt.Sprintf("%d", argIdx)
		args = append(args, query.Type)
		argIdx++
	}

	switch query.Scope {
	case "repo":
		sqlStr += ` AND repo_url = $` + fmt.Sprintf("%d", argIdx) + ` AND scope = 'repo'`
		args = append(args, query.RepoURL)
		argIdx++
	case "domain":
		sqlStr += ` AND scope = 'domain'`
		if query.RepoURL != "" {
			sqlStr += ` AND domain = (SELECT domain FROM repos WHERE url = $` + fmt.Sprintf("%d", argIdx) + `)`
			args = append(args, query.RepoURL)
			argIdx++
		}
	case "global":
		sqlStr += ` AND scope = 'global'`
	default:
		if query.RepoURL != "" {
			sqlStr += ` AND (repo_url = $` + fmt.Sprintf("%d", argIdx) + ` OR scope = 'domain' OR scope = 'global')`
			args = append(args, query.RepoURL)
			argIdx++
		}
	}

	sqlStr += ` ORDER BY embedding <=> $1::vector ASC LIMIT $` + fmt.Sprintf("%d", argIdx)
	args = append(args, limit)

	rows, err := r.db.Query(sqlStr, args...)
	if err != nil {
		logger.Warn("vector", "query failed", "err", err)
		return nil, fmt.Errorf("vector query: %w", err)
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
			logger.Warn("vector", "failed to scan row", "err", err)
			continue
		}
		item.Tags = parsePgTags(tags)

		if score < 0.3 {
			continue
		}

		source := "global"
		if scope == "repo" {
			source = "repo:" + repoURL
		} else if scope == "domain" {
			source = "domain:" + domain
		}

		hits = append(hits, model.SearchHit{
			Item:      item,
			Score:     score,
			Source:    source,
			Retriever: "vector",
		})
	}

	logger.Debug("vector", "search complete", "query", query.Text, "hits", len(hits))
	return hits, nil
}

func vectorToString(vec []float64) string {
	parts := make([]string, len(vec))
	for i, v := range vec {
		parts[i] = fmt.Sprintf("%f", v)
	}
	return "[" + strings.Join(parts, ",") + "]"
}
