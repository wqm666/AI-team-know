package config

// Config is the top-level application configuration.
type Config struct {
	Server     ServerConfig     `json:"server" yaml:"server"`
	Store      StoreConfig      `json:"store" yaml:"store"`
	Retrievers []RetrieverConfig `json:"retrievers" yaml:"retrievers"`
}

// ServerConfig defines HTTP server settings.
type ServerConfig struct {
	Addr string `json:"addr" yaml:"addr"` // e.g. ":8080"
}

// StoreConfig defines storage backend settings.
type StoreConfig struct {
	Type string `json:"type" yaml:"type"` // file | sqlite | postgres
	Path string `json:"path" yaml:"path"` // file mode: data directory
	DSN  string `json:"dsn" yaml:"dsn"`   // db mode: connection string
}

// RetrieverConfig defines a single retriever.
type RetrieverConfig struct {
	Type     string         `json:"type" yaml:"type"` // keyword | fts | vector | external
	Enabled  bool           `json:"enabled" yaml:"enabled"`
	Embedder EmbedderConfig `json:"embedder" yaml:"embedder"`
	Endpoint string         `json:"endpoint" yaml:"endpoint"` // external retriever
	APIKey   string         `json:"api_key" yaml:"api_key"`   // external retriever
}

// EmbedderConfig defines the embedding model for vector retrieval.
type EmbedderConfig struct {
	Type     string `json:"type" yaml:"type"`         // openai | local
	Model    string `json:"model" yaml:"model"`       // e.g. text-embedding-3-small
	Endpoint string `json:"endpoint" yaml:"endpoint"` // local mode endpoint
	APIKey   string `json:"api_key" yaml:"api_key"`   // openai mode
}

// DefaultConfig returns a minimal working configuration for V1.
func DefaultConfig() Config {
	return Config{
		Server: ServerConfig{
			Addr: ":8080",
		},
		Store: StoreConfig{
			Type: "file",
			Path: "./data",
		},
		Retrievers: []RetrieverConfig{
			{
				Type:    "keyword",
				Enabled: true,
			},
		},
	}
}
