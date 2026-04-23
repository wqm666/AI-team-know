package model

// SearchQuery defines a search request against the knowledge base.
type SearchQuery struct {
	RepoURL string   `json:"repo_url"`
	Text    string   `json:"text"`
	Type    string   `json:"type,omitempty"`  // pitfall | decision | faq
	Tags    []string `json:"tags,omitempty"`
	Scope   string   `json:"scope,omitempty"` // repo | domain | global
	Limit   int      `json:"limit,omitempty"`
}

// SearchResult holds merged and ranked search results.
type SearchResult struct {
	Items []SearchHit `json:"items"`
}

// SearchHit — a single matched knowledge item with scoring metadata.
type SearchHit struct {
	Item      KnowledgeItem `json:"item"`
	Score     float64       `json:"score"`     // 0~1
	Source    string        `json:"source"`    // global | domain:<name> | repo:<name>
	Retriever string        `json:"retriever"` // keyword | fts | vector | external
}
