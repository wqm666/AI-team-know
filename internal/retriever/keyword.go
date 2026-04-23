package retriever

import (
	"strings"

	"github.com/wqm666/AI-team-know/internal/logger"
	"github.com/wqm666/AI-team-know/internal/model"
	"github.com/wqm666/AI-team-know/internal/store"
)

// KeywordRetriever searches knowledge items by keyword matching.
// This is the V1 baseline retriever that always works.
type KeywordRetriever struct {
	store store.Store
}

// NewKeywordRetriever creates a keyword-based retriever.
func NewKeywordRetriever(s store.Store) *KeywordRetriever {
	return &KeywordRetriever{store: s}
}

func (r *KeywordRetriever) Name() string { return "keyword" }

func (r *KeywordRetriever) CanHandle(_ model.SearchQuery) bool { return true }

func (r *KeywordRetriever) Search(query model.SearchQuery) ([]model.SearchHit, error) {
	var hits []model.SearchHit

	// Collect candidates filtered by scope
	type candidate struct {
		item   model.KnowledgeItem
		source string
	}
	var candidates []candidate
	scope := query.Scope // "" means all scopes (backward compatible)

	// Repo-level knowledge
	if query.RepoURL != "" && (scope == "" || scope == "repo") {
		repo, err := r.store.GetRepo(query.RepoURL)
		if err == nil {
			for _, item := range repo.Layers.Knowledge.Items {
				candidates = append(candidates, candidate{item, "repo:" + repo.Name})
			}
		} else {
			logger.Debug("keyword", "repo not found for search", "repo", query.RepoURL, "err", err)
		}
	}

	// Domain-level knowledge
	if query.RepoURL != "" && (scope == "" || scope == "domain") {
		repo, err := r.store.GetRepo(query.RepoURL)
		if err == nil && repo.Domain != "" {
			domainLayers, err := r.store.GetDomain(repo.Domain)
			if err == nil {
				for _, item := range domainLayers.Knowledge.Items {
					candidates = append(candidates, candidate{item, "domain:" + repo.Domain})
				}
			}
		}
	}

	// Global knowledge
	if scope == "" || scope == "global" {
		globalLayers, err := r.store.GetGlobal()
		if err == nil {
			for _, item := range globalLayers.Knowledge.Items {
				candidates = append(candidates, candidate{item, "global"})
			}
		}
	}

	// Filter and score
	for _, c := range candidates {
		if query.Type != "" && c.item.Type != query.Type {
			continue
		}
		if len(query.Tags) > 0 && !hasAnyTag(c.item.Tags, query.Tags) {
			continue
		}
		score := keywordScore(query.Text, c.item)
		if score > 0 {
			hits = append(hits, model.SearchHit{
				Item:      c.item,
				Score:     score,
				Source:    c.source,
				Retriever: "keyword",
			})
		}
	}

	return hits, nil
}

// keywordScore computes a simple keyword match score in [0, 1].
func keywordScore(query string, item model.KnowledgeItem) float64 {
	if query == "" {
		return 0.5 // no query text means return all (with low score)
	}

	queryLower := strings.ToLower(query)
	words := strings.Fields(queryLower)
	if len(words) == 0 {
		return 0
	}

	searchText := strings.ToLower(
		item.Title + " " + item.Content + " " + strings.Join(item.Tags, " "),
	)
	titleLower := strings.ToLower(item.Title)

	var score float64
	for _, word := range words {
		if strings.Contains(searchText, word) {
			score += 1.0
		}
		// Title hit gets bonus weight
		if strings.Contains(titleLower, word) {
			score += 0.5
		}
	}

	// Normalize to [0, 1]
	maxScore := float64(len(words)) * 1.5
	normalized := score / maxScore
	if normalized > 1.0 {
		normalized = 1.0
	}
	return normalized
}

func hasAnyTag(itemTags, filterTags []string) bool {
	tagSet := make(map[string]bool, len(itemTags))
	for _, t := range itemTags {
		tagSet[strings.ToLower(t)] = true
	}
	for _, t := range filterTags {
		if tagSet[strings.ToLower(t)] {
			return true
		}
	}
	return false
}
