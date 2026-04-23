package service

import (
	"crypto/sha256"
	"fmt"

	"github.com/wqm666/AI-team-know/internal/model"
)

// contentKey generates a stable key from content when ID and name/title are empty.
func contentKey(content string) string {
	if len(content) > 200 {
		content = content[:200]
	}
	h := sha256.Sum256([]byte(content))
	return fmt.Sprintf("hash:%x", h[:8])
}

// mergeThreeLevels combines global + domain + repo layers.
// Rules: concatenate (global first, then domain, then repo).
// Patterns: merge by ID, repo overrides domain overrides global.
// Knowledge: merge all, deduplicate by ID.
// Specs: repo only, no inheritance.
func mergeThreeLevels(global, domain, repo *model.Layers) *model.Layers {
	result := &model.Layers{}

	// Rules: concatenate
	var parts []string
	if global != nil && global.Rules.Content != "" {
		parts = append(parts, "# Global Rules\n\n"+global.Rules.Content)
	}
	if domain != nil && domain.Rules.Content != "" {
		parts = append(parts, "# Domain Rules\n\n"+domain.Rules.Content)
	}
	if repo != nil && repo.Rules.Content != "" {
		parts = append(parts, "# Repo Rules\n\n"+repo.Rules.Content)
	}
	for i, p := range parts {
		if i > 0 {
			result.Rules.Content += "\n\n---\n\n"
		}
		result.Rules.Content += p
	}

	// Patterns: merge by ID, later overrides earlier
	patternMap := make(map[string]model.Pattern)
	if global != nil {
		for _, p := range global.Patterns.Items {
			patternMap[p.ID] = p
		}
	}
	if domain != nil {
		for _, p := range domain.Patterns.Items {
			patternMap[p.ID] = p
		}
	}
	if repo != nil {
		for _, p := range repo.Patterns.Items {
			patternMap[p.ID] = p
		}
	}
	for _, p := range patternMap {
		result.Patterns.Items = append(result.Patterns.Items, p)
	}

	// Knowledge: merge all, deduplicate by ID (keep repo > domain > global)
	knowledgeMap := make(map[string]model.KnowledgeItem)
	if global != nil {
		for _, k := range global.Knowledge.Items {
			knowledgeMap[k.ID] = k
		}
	}
	if domain != nil {
		for _, k := range domain.Knowledge.Items {
			knowledgeMap[k.ID] = k
		}
	}
	if repo != nil {
		for _, k := range repo.Knowledge.Items {
			knowledgeMap[k.ID] = k
		}
	}
	for _, k := range knowledgeMap {
		result.Knowledge.Items = append(result.Knowledge.Items, k)
	}

	// Specs: repo only
	if repo != nil {
		result.Specs = repo.Specs
	}

	return result
}

// mergeLayers performs incremental merge of src into dst.
// Rules: replace if src has content.
// Patterns/Knowledge/Specs: merge by ID, src overrides dst.
func mergeLayers(dst, src *model.Layers) {
	if src.Rules.Content != "" {
		dst.Rules.Content = src.Rules.Content
	}

	// Patterns: merge by ID > name > content hash
	dst.Patterns.Items = mergeByID(dst.Patterns.Items, src.Patterns.Items,
		func(p model.Pattern) string {
			if p.ID != "" {
				return p.ID
			}
			if p.Name != "" {
				return "name:" + p.Name
			}
			return contentKey(p.Description)
		})

	// Knowledge: merge by ID > title > content hash
	dst.Knowledge.Items = mergeByID(dst.Knowledge.Items, src.Knowledge.Items,
		func(k model.KnowledgeItem) string {
			if k.ID != "" {
				return k.ID
			}
			if k.Title != "" {
				return "title:" + k.Title
			}
			return contentKey(k.Content)
		})

	// Specs: merge by ID > title > content hash
	dst.Specs.Items = mergeByID(dst.Specs.Items, src.Specs.Items,
		func(s model.Spec) string {
			if s.ID != "" {
				return s.ID
			}
			if s.Title != "" {
				return "title:" + s.Title
			}
			return contentKey(s.Content)
		})
}

// mergeByID is a generic merge: items from src override those in dst with the same ID.
func mergeByID[T any](dst, src []T, getID func(T) string) []T {
	if len(src) == 0 {
		return dst
	}
	m := make(map[string]T)
	// First load dst
	for _, item := range dst {
		m[getID(item)] = item
	}
	// Then override with src
	for _, item := range src {
		m[getID(item)] = item
	}
	result := make([]T, 0, len(m))
	for _, item := range m {
		result = append(result, item)
	}
	return result
}
