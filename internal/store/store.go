package store

import (
	"errors"

	"github.com/wqm666/AI-team-know/internal/model"
)

var ErrNotFound = errors.New("not found")

// Store defines the data persistence interface.
// Implementations: filestore (V1), sqlitestore (V2), pgstore (V3).
type Store interface {
	// Repo CRUD
	GetRepo(repoURL string) (*model.Repo, error)
	ListRepos(domain string) ([]*model.Repo, error)
	SaveRepo(repo *model.Repo) error
	DeleteRepo(repoURL string) error
	DeleteKnowledgeItem(repoURL, itemID string) error
	IncrementHitCount(ids []string)
	IncrementUsefulCount(id string)

	// Global layers (shared across all repos)
	GetGlobal() (*model.Layers, error)
	SaveGlobal(layers *model.Layers) error

	// Domain layers (shared within a business domain)
	GetDomain(domain string) (*model.Layers, error)
	SaveDomain(domain string, layers *model.Layers) error
	ListDomains() ([]string, error)
}
