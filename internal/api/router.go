package api

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/wqm666/AI-team-know/internal/logger"
	"github.com/wqm666/AI-team-know/internal/model"
	"github.com/wqm666/AI-team-know/internal/service"
)

const maxBodySize = 10 * 1024 * 1024 // 10MB

func NewRouter(svc *service.Service) http.Handler {
	mux := http.NewServeMux()

	// Repos
	mux.HandleFunc("GET /api/repos", listRepos(svc))
	mux.HandleFunc("GET /api/repos/{repo_url}", getRepo(svc))
	mux.HandleFunc("DELETE /api/repos/{repo_url}", deleteRepo(svc))
	mux.HandleFunc("PUT /api/repos/{repo_url}/layers", updateRepoLayers(svc))
	mux.HandleFunc("DELETE /api/repos/{repo_url}/knowledge/{item_id}", deleteKnowledgeItem(svc))

	// Global
	mux.HandleFunc("GET /api/global", getGlobal(svc))
	mux.HandleFunc("PUT /api/global", saveGlobal(svc))

	// Domains
	mux.HandleFunc("GET /api/domains", listDomains(svc))
	mux.HandleFunc("GET /api/domains/{domain}", getDomain(svc))
	mux.HandleFunc("PUT /api/domains/{domain}", saveDomain(svc))

	// Health
	mux.HandleFunc("GET /api/health", health())

	return withRequestLog(mux)
}

func withRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		elapsed := time.Since(start)

		if r.URL.Path == "/api/health" {
			return
		}

		logger.Info("api", "request",
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"duration", elapsed.String(),
			"ip", r.RemoteAddr,
		)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func readBody(r *http.Request) ([]byte, error) {
	return io.ReadAll(io.LimitReader(r.Body, maxBodySize))
}

func listRepos(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domain := r.URL.Query().Get("domain")
		repos, err := svc.ListRepos(domain)
		if err != nil {
			logger.Warn("api", "list repos failed", "err", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, repos)
	}
}

func getRepo(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		repoURL := r.PathValue("repo_url")
		if repoURL == "" {
			writeError(w, http.StatusBadRequest, "repo_url is required")
			return
		}
		repo, err := svc.GetRepo(repoURL)
		if err != nil {
			writeError(w, http.StatusNotFound, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, repo)
	}
}

func deleteRepo(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		repoURL := r.PathValue("repo_url")
		if repoURL == "" {
			writeError(w, http.StatusBadRequest, "repo_url is required")
			return
		}
		if err := svc.DeleteRepo(repoURL); err != nil {
			logger.Warn("api", "delete repo failed", "url", repoURL, "err", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	}
}

func updateRepoLayers(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		repoURL := r.PathValue("repo_url")
		if repoURL == "" {
			writeError(w, http.StatusBadRequest, "repo_url is required")
			return
		}

		body, err := readBody(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "read body: "+err.Error())
			return
		}

		var req struct {
			Layers model.Layers `json:"layers"`
			Mode   string       `json:"mode"`
		}
		if err := json.Unmarshal(body, &req); err != nil {
			writeError(w, http.StatusBadRequest, "parse body: "+err.Error())
			return
		}
		if req.Mode == "" {
			req.Mode = "merge"
		}

		repo, err := svc.SaveLayers(repoURL, req.Layers, req.Mode, "web")
		if err != nil {
			logger.Warn("api", "update layers failed", "url", repoURL, "err", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, repo)
	}
}

func deleteKnowledgeItem(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		repoURL := r.PathValue("repo_url")
		itemID := r.PathValue("item_id")
		if repoURL == "" || itemID == "" {
			writeError(w, http.StatusBadRequest, "repo_url and item_id are required")
			return
		}
		if err := svc.DeleteKnowledgeItem(repoURL, itemID); err != nil {
			logger.Warn("api", "delete knowledge item failed", "repo", repoURL, "id", itemID, "err", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "deleted"})
	}
}

func getGlobal(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		layers, err := svc.GetGlobal()
		if err != nil {
			if os.IsNotExist(err) {
				writeJSON(w, http.StatusOK, model.Layers{})
				return
			}
			logger.Warn("api", "get global failed", "err", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, layers)
	}
}

func saveGlobal(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := readBody(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "read body: "+err.Error())
			return
		}
		var layers model.Layers
		if err := json.Unmarshal(body, &layers); err != nil {
			writeError(w, http.StatusBadRequest, "parse body: "+err.Error())
			return
		}
		if err := svc.SaveGlobal(&layers); err != nil {
			logger.Warn("api", "save global failed", "err", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
	}
}

func listDomains(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domains, err := svc.ListDomains()
		if err != nil {
			logger.Warn("api", "list domains failed", "err", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, domains)
	}
}

func getDomain(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domain := r.PathValue("domain")
		layers, err := svc.GetDomain(domain)
		if err != nil {
			if os.IsNotExist(err) {
				writeJSON(w, http.StatusOK, model.Layers{})
				return
			}
			logger.Warn("api", "get domain failed", "domain", domain, "err", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, layers)
	}
}

func saveDomain(svc *service.Service) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domain := r.PathValue("domain")
		body, err := readBody(r)
		if err != nil {
			writeError(w, http.StatusBadRequest, "read body: "+err.Error())
			return
		}
		var layers model.Layers
		if err := json.Unmarshal(body, &layers); err != nil {
			writeError(w, http.StatusBadRequest, "parse body: "+err.Error())
			return
		}
		if err := svc.SaveDomain(domain, &layers); err != nil {
			logger.Warn("api", "save domain failed", "domain", domain, "err", err)
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeJSON(w, http.StatusOK, map[string]string{"status": "saved"})
	}
}

func health() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		logger.Warn("api", "failed to encode response", "err", err)
	}
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
