package retriever

import (
	"sort"

	"github.com/wqm666/AI-team-know/internal/model"
)

// DefaultMerger deduplicates by knowledge item ID, keeps the highest score,
// then sorts by source priority (repo > domain > global) and score.
type DefaultMerger struct{}

func (m *DefaultMerger) Merge(hits []model.SearchHit, query model.SearchQuery) []model.SearchHit {
	// 1. Deduplicate by item ID, keep highest score
	deduped := make(map[string]model.SearchHit)
	for _, hit := range hits {
		existing, exists := deduped[hit.Item.ID]
		if !exists || hit.Score > existing.Score {
			deduped[hit.Item.ID] = hit
		}
	}

	// 2. Collect into slice
	result := make([]model.SearchHit, 0, len(deduped))
	for _, hit := range deduped {
		result = append(result, hit)
	}

	// 3. Sort: source priority desc, then score desc
	sort.Slice(result, func(i, j int) bool {
		pi := sourcePriority(result[i].Source)
		pj := sourcePriority(result[j].Source)
		if pi != pj {
			return pi > pj
		}
		return result[i].Score > result[j].Score
	})

	// 4. Limit
	limit := query.Limit
	if limit <= 0 {
		limit = 5
	}
	if len(result) > limit {
		result = result[:limit]
	}

	return result
}

// sourcePriority returns a numeric priority for sorting: repo(3) > domain(2) > global(1).
func sourcePriority(source string) int {
	if len(source) >= 5 && source[:5] == "repo:" {
		return 3
	}
	if len(source) >= 7 && source[:7] == "domain:" {
		return 2
	}
	return 1 // global
}
