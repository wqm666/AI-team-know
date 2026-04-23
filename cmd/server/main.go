package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/mark3labs/mcp-go/server"
	"github.com/wqm666/AI-team-know/internal/api"
	"github.com/wqm666/AI-team-know/internal/config"
	"github.com/wqm666/AI-team-know/internal/logger"
	mcphandler "github.com/wqm666/AI-team-know/internal/mcp"
	"github.com/wqm666/AI-team-know/internal/retriever"
	"github.com/wqm666/AI-team-know/internal/retriever/embedder"
	"github.com/wqm666/AI-team-know/internal/service"
	"github.com/wqm666/AI-team-know/internal/store"
	"github.com/wqm666/AI-team-know/internal/store/filestore"
	"github.com/wqm666/AI-team-know/internal/store/pgstore"
)

func main() {
	cfg := loadConfig()

	var st store.Store
	var pgDB *sql.DB
	var emb retriever.Embedder

	switch cfg.Store.Type {
	case "postgres", "pg":
		pg, err := pgstore.New(cfg.Store.DSN)
		if err != nil {
			logger.Fatalf("main", "Failed to initialize PgStore: %v", err)
		}
		st = pg
		pgDB = pg.DB()

		emb = buildEmbedder(cfg)
		if emb != nil {
			pg.SetEmbedder(emb)
			logger.Info("main", "embedder enabled, auto-generating embeddings on save")
			go func() {
				if err := pg.UpdateEmbeddings(); err != nil {
					logger.Warn("main", "backfill embeddings error", "err", err)
				}
			}()
		}

	default:
		fs, err := filestore.New(cfg.Store.Path)
		if err != nil {
			logger.Fatalf("main", "Failed to initialize FileStore: %v", err)
		}
		st = fs
		logger.Info("main", "store initialized", "type", "file", "path", cfg.Store.Path)
	}

	var retrievers []retriever.Retriever
	for _, rc := range cfg.Retrievers {
		if !rc.Enabled {
			continue
		}
		switch rc.Type {
		case "keyword":
			retrievers = append(retrievers, retriever.NewKeywordRetriever(st))
			logger.Info("main", "retriever enabled", "type", "keyword")
		case "fts":
			if pgDB != nil {
				retrievers = append(retrievers, retriever.NewFTSRetriever(pgDB))
				logger.Info("main", "retriever enabled", "type", "fts")
			} else {
				logger.Warn("main", "FTS retriever requires PostgreSQL store, skipping")
			}
		case "vector":
			if pgDB != nil && emb != nil {
				retrievers = append(retrievers, retriever.NewVectorRetriever(pgDB, emb))
				logger.Info("main", "retriever enabled", "type", "vector")
			} else {
				logger.Warn("main", "vector retriever requires PostgreSQL + embedder, skipping")
			}
		default:
			logger.Warn("main", "unknown retriever type, skipping", "type", rc.Type)
		}
	}

	orch := retriever.NewOrchestrator(retrievers, &retriever.DefaultMerger{})
	formatter := &service.DefaultFormatter{}
	svc := service.New(st, orch, formatter)

	mcpServer := mcphandler.NewMCPServer(svc)
	httpMCP := server.NewStreamableHTTPServer(mcpServer)

	apiRouter := api.NewRouter(svc)

	mux := http.NewServeMux()
	mux.Handle("/mcp", httpMCP)
	mux.Handle("/api/", apiRouter)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			fmt.Fprintf(w, "team-know knowledge base server v0.1.0")
			return
		}
		http.NotFound(w, r)
	})

	addr := cfg.Server.Addr
	logger.Info("main", "server starting",
		"addr", addr,
		"mcp", "http://localhost"+addr+"/mcp",
		"api", "http://localhost"+addr+"/api/",
	)
	if err := http.ListenAndServe(addr, cors(mux)); err != nil {
		logger.Fatalf("main", "server error: %v", err)
	}
}

func buildEmbedder(cfg config.Config) retriever.Embedder {
	for _, rc := range cfg.Retrievers {
		if rc.Type == "vector" && rc.Enabled {
			switch rc.Embedder.Type {
			case "huggingface", "hf":
				model := rc.Embedder.Model
				if model == "" {
					model = "BAAI/bge-m3"
				}
				logger.Info("main", "embedder configured", "type", "huggingface", "model", model)
				return embedder.NewHuggingFace(model, rc.Embedder.APIKey)
			case "openai":
				model := rc.Embedder.Model
				if model == "" {
					model = "text-embedding-3-small"
				}
				endpoint := rc.Embedder.Endpoint
				if endpoint == "" {
					endpoint = "https://api.openai.com"
				}
				logger.Info("main", "embedder configured", "type", "openai", "model", model, "endpoint", endpoint)
				return embedder.NewOpenAI(endpoint, rc.Embedder.APIKey, model)
			}
		}
	}
	return nil
}

func cors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Mcp-Session-Id")
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func loadConfig() config.Config {
	cfg := config.DefaultConfig()
	data, err := os.ReadFile("config.json")
	if err != nil {
		logger.Info("main", "no config.json found, using defaults")
		return cfg
	}

	// Expand environment variables in config
	data = []byte(os.ExpandEnv(string(data)))

	if err := json.Unmarshal(data, &cfg); err != nil {
		logger.Fatalf("main", "failed to parse config.json: %v", err)
	}
	logger.Info("main", "config loaded from config.json")
	return cfg
}
