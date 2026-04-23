package model

import "time"

// Repo represents a code repository registered in the knowledge base.
type Repo struct {
	ID        string    `json:"id"`     // hash of repo URL
	URL       string    `json:"url"`    // git remote URL
	Name      string    `json:"name"`   // human-readable name
	Domain    string    `json:"domain"` // business domain, optional
	Layers    Layers    `json:"layers"` // four-layer materials
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by"`
}

// Layers holds the four-layer material system.
type Layers struct {
	Rules     RulesLayer     `json:"rules"`
	Patterns  PatternsLayer  `json:"patterns"`
	Knowledge KnowledgeLayer `json:"knowledge"`
	Specs     SpecsLayer     `json:"specs"`
}

// RulesLayer — coding standards and conventions (static, injected into prompt).
type RulesLayer struct {
	Content   string    `json:"content"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PatternsLayer — code templates / scaffolds for AI to copy from.
type PatternsLayer struct {
	Items     []Pattern `json:"items"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Pattern — a single code scaffold.
type Pattern struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Files       map[string]string `json:"files"` // filename -> content
}

// KnowledgeLayer — domain knowledge: pitfalls, decisions, FAQs.
type KnowledgeLayer struct {
	Items     []KnowledgeItem `json:"items"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// KnowledgeItem — a single knowledge entry.
type KnowledgeItem struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"` // pitfall | decision | faq
	Title       string    `json:"title"`
	Content     string    `json:"content"`
	Tags        []string  `json:"tags"`
	Status      string    `json:"status"`       // auto | pending | approved
	HitCount    int       `json:"hit_count"`    // times returned in search results
	UsefulCount int       `json:"useful_count"` // times marked as useful by AI
	CreatedAt   time.Time `json:"created_at"`
}

// SpecsLayer — historical task specifications.
type SpecsLayer struct {
	Items     []Spec    `json:"items"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Spec — a single task specification.
type Spec struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Status    string    `json:"status"` // active | archived
	CreatedAt time.Time `json:"created_at"`
}
