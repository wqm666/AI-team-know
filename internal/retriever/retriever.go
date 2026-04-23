package retriever

import "github.com/wqm666/AI-team-know/internal/model"

// Retriever defines a search strategy against the knowledge base.
// Multiple retrievers can coexist and run in parallel.
// Implementations: keyword (V1), fts (V2), vector (V3), external.
type Retriever interface {
	// Name returns the retriever identifier for logging and debugging.
	Name() string

	// CanHandle returns true if this retriever can process the given query.
	CanHandle(query model.SearchQuery) bool

	// Search executes the retrieval and returns scored hits.
	Search(query model.SearchQuery) ([]model.SearchHit, error)
}

// Embedder converts text into vector embeddings for semantic search.
// Used by VectorRetriever in V3. NoopEmbedder is used in V1/V2.
type Embedder interface {
	Embed(text string) ([]float64, error)
}

// ResultMerger merges hits from multiple retrievers into a single ranked list.
type ResultMerger interface {
	Merge(hits []model.SearchHit, query model.SearchQuery) []model.SearchHit
}

// Formatter converts Layers into local files for different AI tools.
type Formatter interface {
	Format(layers *model.Layers, formats []string) map[string]string
}
