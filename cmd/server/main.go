package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/server"
	"github.com/team/team-know/internal/api"
	"github.com/team/team-know/internal/config"
	"github.com/team/team-know/internal/logger"
	mcphandler "github.com/team/team-know/internal/mcp"
	"github.com/team/team-know/internal/mcpstats"
	"github.com/team/team-know/internal/retriever"
	"github.com/team/team-know/internal/retriever/embedder"
	"github.com/team/team-know/internal/service"
	"github.com/team/team-know/internal/store"
	"github.com/team/team-know/internal/store/filestore"
	"github.com/team/team-know/internal/store/pgstore"
)

func main() {
	cfg := loadConfig()

	var st store.Store
	var pgDB *sql.DB
	var emb retriever.Embedder

	switch cfg.Store.Type {
	case "postgres", "pg":
		pg, err := pgstore.New(cfg.Store.DSN, pgstore.Options{
			EmbeddingDimensions: embeddingDimensions(cfg),
			MaxOpenConns:        cfg.Store.MaxOpenConns,
			MaxIdleConns:        cfg.Store.MaxIdleConns,
		})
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
				const embeddingBackfillTimeout = 10 * time.Minute
				ctx, cancel := context.WithTimeout(context.Background(), embeddingBackfillTimeout)
				defer cancel()
				done := make(chan error, 1)
				go func() { done <- pg.UpdateEmbeddings() }()
				select {
				case err := <-done:
					if err != nil {
						logger.Warn("main", "backfill embeddings error", "err", err)
					} else {
						logger.Info("main", "backfill embeddings complete")
					}
				case <-ctx.Done():
					logger.Warn("main", "backfill embeddings timed out after 10 minutes")
				}
			}()
		}

	case "file", "":
		fs, err := filestore.New(cfg.Store.Path)
		if err != nil {
			logger.Fatalf("main", "Failed to initialize FileStore: %v", err)
		}
		st = fs
		logger.Info("main", "store initialized", "type", "file", "path", cfg.Store.Path)

	default:
		logger.Fatalf("main", "unknown store type: %s (supported: file, postgres)", cfg.Store.Type)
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

	stats := mcpstats.NewCollector(100000)

	mcpServer := mcphandler.NewMCPServer(svc, stats)
	httpMCP := server.NewStreamableHTTPServer(mcpServer)

	apiRouter := api.NewRouter(svc, stats)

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
		"mcp", addr+"/mcp",
		"api", addr+"/api/",
	)
	var handler http.Handler = mux
	handler = cors(handler, cfg.Server.CORSOrigins)
	if cfg.Server.APIKey != "" {
		handler = apiKeyAuth(handler, cfg.Server.APIKey)
	}
	if cfg.Server.RateLimit > 0 {
		handler = rateLimit(handler, cfg.Server.RateLimit)
	}
	if err := http.ListenAndServe(addr, handler); err != nil {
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

func embeddingDimensions(cfg config.Config) int {
	for _, rc := range cfg.Retrievers {
		if rc.Type == "vector" && rc.Enabled && rc.Embedder.Dimensions > 0 {
			return rc.Embedder.Dimensions
		}
	}
	return 0
}

func cors(next http.Handler, allowedOrigins []string) http.Handler {
	allowed := make(map[string]bool, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowed[o] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && allowed[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Vary", "Origin")
		}
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Mcp-Session-Id")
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

	if err := json.Unmarshal(data, &cfg); err != nil {
		logger.Fatalf("main", "failed to parse config.json: %v", err)
	}

	// Expand env vars only in fields that commonly reference secrets.
	cfg.Store.DSN = os.ExpandEnv(cfg.Store.DSN)
	cfg.Server.APIKey = os.ExpandEnv(cfg.Server.APIKey)
	for i := range cfg.Retrievers {
		cfg.Retrievers[i].APIKey = os.ExpandEnv(cfg.Retrievers[i].APIKey)
		cfg.Retrievers[i].Embedder.APIKey = os.ExpandEnv(cfg.Retrievers[i].Embedder.APIKey)
		cfg.Retrievers[i].Embedder.Endpoint = os.ExpandEnv(cfg.Retrievers[i].Embedder.Endpoint)
	}

	logger.Info("main", "config loaded from config.json")
	return cfg
}

func apiKeyAuth(next http.Handler, key string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			next.ServeHTTP(w, r)
			return
		}
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(auth, "Bearer ") || strings.TrimPrefix(auth, "Bearer ") != key {
			http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

const burstMultiplier = 10

func rateLimit(next http.Handler, perSecond int) http.Handler {
	type visitor struct {
		tokens   int
		lastSeen time.Time
	}
	var (
		mu       sync.Mutex
		visitors = make(map[string]*visitor)
	)

	ticker := time.NewTicker(time.Minute)
	go func() {
		for range ticker.C {
			mu.Lock()
			for ip, v := range visitors {
				if time.Since(v.lastSeen) > 3*time.Minute {
					delete(visitors, ip)
				}
			}
			mu.Unlock()
		}
	}()

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if i := strings.LastIndex(ip, ":"); i != -1 {
			ip = ip[:i]
		}

		mu.Lock()
		v, ok := visitors[ip]
		if !ok {
			v = &visitor{tokens: perSecond}
			visitors[ip] = v
		}
		elapsed := time.Since(v.lastSeen).Seconds()
		v.lastSeen = time.Now()
		v.tokens += int(elapsed * float64(perSecond))
		if v.tokens > perSecond*burstMultiplier {
			v.tokens = perSecond * 10
		}
		if v.tokens <= 0 {
			mu.Unlock()
			http.Error(w, `{"error":"rate limit exceeded"}`, http.StatusTooManyRequests)
			return
		}
		v.tokens--
		mu.Unlock()

		next.ServeHTTP(w, r)
	})
}
