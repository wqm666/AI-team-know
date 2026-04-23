package pgstore

import (
	"fmt"
	"strings"

	"github.com/wqm666/AI-team-know/internal/logger"
	"github.com/wqm666/AI-team-know/internal/retriever"
)

func (s *PgStore) SetEmbedder(emb retriever.Embedder) {
	s.embedder = emb
}

func (s *PgStore) UpdateEmbeddings() error {
	if s.embedder == nil {
		return nil
	}

	rows, err := s.db.Query(`SELECT id, title, content, tags FROM knowledge WHERE embedding IS NULL`)
	if err != nil {
		return fmt.Errorf("query items without embedding: %w", err)
	}
	defer rows.Close()

	var count int
	for rows.Next() {
		var id, title, content string
		var tags []byte
		if err := rows.Scan(&id, &title, &content, &tags); err != nil {
			logger.Warn("pgstore", "embedding: failed to scan item", "err", err)
			continue
		}

		text := title + "\n" + content + "\n" + string(tags)
		vec, err := s.embedder.Embed(text)
		if err != nil {
			logger.Warn("pgstore", "embedding: generation failed", "id", id, "err", err)
			continue
		}
		if len(vec) == 0 {
			continue
		}

		vecStr := vectorToStr(vec)
		if _, err := s.db.Exec(`UPDATE knowledge SET embedding = $1::vector WHERE id = $2`, vecStr, id); err != nil {
			logger.Warn("pgstore", "embedding: update failed", "id", id, "err", err)
			continue
		}
		count++
	}

	if count > 0 {
		logger.Info("pgstore", "embeddings updated", "count", count)
	}
	return nil
}

func vectorToStr(vec []float64) string {
	parts := make([]string, len(vec))
	for i, v := range vec {
		parts[i] = fmt.Sprintf("%f", v)
	}
	return "[" + strings.Join(parts, ",") + "]"
}
