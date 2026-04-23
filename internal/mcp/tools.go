package mcphandler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/wqm666/AI-team-know/internal/logger"
	"github.com/wqm666/AI-team-know/internal/model"
	"github.com/wqm666/AI-team-know/internal/service"
)

func handleInit(svc *service.Service) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repoURL, err := requireString(req.GetArguments(), "repo_url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		repoName := optString(req.GetArguments(), "repo_name")
		domain := optString(req.GetArguments(), "domain")

		if repoName == "" {
			repoName = extractRepoName(repoURL)
		}

		repo, exists, err := svc.InitRepo(repoURL, repoName, domain)
		if err != nil {
			logger.Warn("mcp", "init failed", "repo", repoURL, "err", err)
			return mcp.NewToolResultError(fmt.Sprintf("init failed: %v", err)), nil
		}

		result := map[string]any{
			"status":    "exists",
			"repo_name": repo.Name,
			"domain":    repo.Domain,
			"layers":    repo.Layers,
		}
		if !exists {
			result["status"] = "new"
			result["message"] = "Repo registered. Next steps:\n" +
				"1. Call know_pull to generate CLAUDE.md, .cursorrules, and .ai/rules.md\n" +
				"2. Analyze the codebase structure, conventions, and architecture\n" +
				"3. Call know_upload to save: rules (coding standards), patterns (code scaffolds with actual file content), knowledge (pitfalls/decisions/FAQs), specs (API/interface specs)\n" +
				"4. For patterns: read actual code files from the project and include them in the 'files' field as scaffolds"
			logger.Info("mcp", "repo initialized", "repo", repoURL, "name", repoName)
		}

		return mcp.NewToolResultText(marshalResult(result)), nil
	}
}

func handleUpdate(svc *service.Service) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repoURL, err := requireString(req.GetArguments(), "repo_url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}

		repo, err := svc.GetRepo(repoURL)
		if err != nil {
			logger.Warn("mcp", "update: repo not found", "repo", repoURL, "err", err)
			return mcp.NewToolResultError(fmt.Sprintf("repo not found: %v", err)), nil
		}

		result := map[string]any{
			"repo_name":       repo.Name,
			"domain":          repo.Domain,
			"layers":          repo.Layers,
			"last_updated_at": repo.UpdatedAt,
			"message": fmt.Sprintf(
				"Current materials retrieved. Please run 'git log --since=\"%s\" --oneline' "+
					"and 'git diff' to identify changes, then generate incremental updates "+
					"and call know_upload with update_mode='merge'.",
				repo.UpdatedAt.Format("2006-01-02T15:04:05Z"),
			),
		}

		return mcp.NewToolResultText(marshalResult(result)), nil
	}
}

func handleUpload(svc *service.Service) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repoURL, err := requireString(req.GetArguments(), "repo_url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		updateMode, err := requireString(req.GetArguments(), "update_mode")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		updatedBy := optString(req.GetArguments(), "updated_by")
		layersRaw := req.GetArguments()["layers"]

		layersJSON, err := json.Marshal(layersRaw)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("invalid layers: %v", err)), nil
		}
		var layers model.Layers
		if err := json.Unmarshal(layersJSON, &layers); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("parse layers: %v", err)), nil
		}

		if hasEncodingIssues(string(layersJSON)) {
			return mcp.NewToolResultError("Content contains garbled characters (encoding issue). Please ensure all text is valid UTF-8. Avoid copy-pasting from terminals with non-UTF-8 encoding."), nil
		}

		for _, p := range layers.Patterns.Items {
			if len(p.Files) == 0 {
				return mcp.NewToolResultError(fmt.Sprintf(
					"Pattern '%s' has no code files. Patterns MUST include actual code in the 'files' field. "+
						"Read a representative file from the project using read_file, then include it as: "+
						"\"files\": {\"filename.lua\": \"<file content>\"}",
					p.Name,
				)), nil
			}
		}

		repo, err := svc.SaveLayers(repoURL, layers, updateMode, updatedBy)
		if err != nil {
			logger.Warn("mcp", "upload failed", "repo", repoURL, "err", err)
			return mcp.NewToolResultError(fmt.Sprintf("upload failed: %v", err)), nil
		}

		var updated []string
		if layers.Rules.Content != "" {
			updated = append(updated, "rules")
		}
		if len(layers.Patterns.Items) > 0 {
			updated = append(updated, fmt.Sprintf("patterns(%d)", len(layers.Patterns.Items)))
		}
		if len(layers.Knowledge.Items) > 0 {
			updated = append(updated, fmt.Sprintf("knowledge(%d)", len(layers.Knowledge.Items)))
		}
		if len(layers.Specs.Items) > 0 {
			updated = append(updated, fmt.Sprintf("specs(%d)", len(layers.Specs.Items)))
		}

		logger.Info("mcp", "upload success", "repo", repoURL, "layers", strings.Join(updated, ","))

		result := map[string]any{
			"success":        true,
			"repo_url":       repo.URL,
			"updated_layers": updated,
			"updated_at":     repo.UpdatedAt,
		}

		return mcp.NewToolResultText(marshalResult(result)), nil
	}
}

func handlePull(svc *service.Service) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repoURL, err := requireString(req.GetArguments(), "repo_url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		formatsStr := optString(req.GetArguments(), "output_formats")

		var formats []string
		if formatsStr != "" {
			formats = strings.Split(formatsStr, ",")
			for i := range formats {
				formats[i] = strings.TrimSpace(formats[i])
			}
		} else {
			formats = []string{"claude", "cursor"}
		}

		layers, err := svc.GetMergedLayers(repoURL)
		if err != nil {
			logger.Warn("mcp", "pull failed", "repo", repoURL, "err", err)
			return mcp.NewToolResultError(fmt.Sprintf("pull failed: %v", err)), nil
		}

		files := svc.FormatOutput(layers, formats)

		result := map[string]any{
			"files": files,
			"message": "Materials retrieved. Please write each file to the local repository. " +
				"Also remove any old files that are no longer needed: .ai/patterns.md, .ai/knowledge.md, .ai/specs.md, .ai/patterns/, .ai/knowledge/, .ai/specs/ directories.",
		}

		return mcp.NewToolResultText(marshalResult(result)), nil
	}
}

func handleSearch(svc *service.Service) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repoURL, err := requireString(req.GetArguments(), "repo_url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		query, err := requireString(req.GetArguments(), "query")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		kType := optString(req.GetArguments(), "type")
		limitRaw, _ := req.GetArguments()["limit"].(float64)
		limit := int(limitRaw)

		searchResult, err := svc.Search(repoURL, query, kType, limit)
		if err != nil {
			logger.Warn("mcp", "search failed", "repo", repoURL, "query", query, "err", err)
			return mcp.NewToolResultError(fmt.Sprintf("search failed: %v", err)), nil
		}

		if len(searchResult.Items) == 0 {
			return mcp.NewToolResultText("No matching knowledge found. If you solve this problem yourself, remember to call know_learn to save the solution for future team members."), nil
		}

		type enrichedHit struct {
			model.SearchHit
			Action string `json:"action"`
		}
		var enriched []enrichedHit
		for _, hit := range searchResult.Items {
			action := ""
			switch hit.Item.Type {
			case "pitfall":
				action = "This is a known pitfall. Apply the fix described in the content. After applying, call know_feedback with this item's ID if it helped."
			case "decision":
				action = "This is a past technical decision. Follow this approach unless there is a strong reason to deviate."
			case "faq":
				action = "This answers a common question. Use this information directly in your response."
			case "pattern":
				action = "This is a code scaffold (样板间). Copy the code files as your starting skeleton, then modify only the business-specific parts. Do NOT write from scratch."
			case "spec":
				action = "This is an interface/API specification. Follow the conventions described here when implementing related features."
			}
			enriched = append(enriched, enrichedHit{SearchHit: hit, Action: action})
		}

		return mcp.NewToolResultText(marshalResult(enriched)), nil
	}
}

func handleLearn(svc *service.Service) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := req.GetArguments()
		repoURL, err := requireString(args, "repo_url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		kType, err := requireString(args, "type")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		title, err := requireString(args, "title")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		content, err := requireString(args, "content")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		tagsStr := optString(args, "tags")

		tags := parseTags(tagsStr)

		if hasEncodingIssues(title) || hasEncodingIssues(content) {
			return mcp.NewToolResultError("Content contains garbled characters (encoding issue). Please ensure all text is valid UTF-8."), nil
		}

		switch kType {
		case "pitfall", "decision", "faq", "pattern", "spec":
		default:
			return mcp.NewToolResultError(fmt.Sprintf("invalid type '%s', must be pitfall, decision, faq, pattern, or spec", kType)), nil
		}

		if isDuplicate(svc, repoURL, title, kType) {
			result := map[string]any{
				"saved":   false,
				"message": "Similar knowledge already exists. Skipped to avoid duplication.",
			}
			return mcp.NewToolResultText(marshalResult(result)), nil
		}

		item := model.KnowledgeItem{
			ID:      "auto-" + uuid.New().String()[:8],
			Type:    kType,
			Title:   title,
			Content: content,
			Tags:    tags,
			Status:  "auto",
		}

		layers := model.Layers{
			Knowledge: model.KnowledgeLayer{
				Items: []model.KnowledgeItem{item},
			},
		}

		_, err = svc.SaveLayers(repoURL, layers, "merge", "ai-auto")
		if err != nil {
			logger.Warn("mcp", "learn save failed", "repo", repoURL, "title", title, "err", err)
			return mcp.NewToolResultError(fmt.Sprintf("save failed: %v", err)), nil
		}

		logger.Info("mcp", "knowledge learned", "repo", repoURL, "type", kType, "title", title)

		result := map[string]any{
			"saved":   true,
			"id":      item.ID,
			"type":    item.Type,
			"title":   item.Title,
			"status":  "auto",
			"message": "Knowledge captured. It will be available to all team members and marked for human review.",
		}

		return mcp.NewToolResultText(marshalResult(result)), nil
	}
}

func handleFeedback(svc *service.Service) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		itemID, err := requireString(req.GetArguments(), "item_id")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		svc.MarkKnowledgeUseful(itemID)
		logger.Debug("mcp", "feedback recorded", "id", itemID)
		return mcp.NewToolResultText(`{"recorded": true, "message": "Feedback recorded. Thank you for helping improve the knowledge base."}`), nil
	}
}

func handleAnalyzeSession(svc *service.Service) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		repoURL, err := requireString(req.GetArguments(), "repo_url")
		if err != nil {
			return mcp.NewToolResultError(err.Error()), nil
		}
		itemsJSON := optString(req.GetArguments(), "items_json")

		if hasEncodingIssues(itemsJSON) {
			return mcp.NewToolResultError("Content contains garbled characters (encoding issue). Please ensure all text is valid UTF-8."), nil
		}

		if itemsJSON == "" || itemsJSON == "[]" {
			return mcp.NewToolResultText(`{"analyzed": true, "extracted": 0, "message": "No knowledge to extract from this session."}`), nil
		}

		var rawItems []struct {
			Type    string `json:"type"`
			Title   string `json:"title"`
			Content string `json:"content"`
			Tags    string `json:"tags"`
		}
		if err := json.Unmarshal([]byte(itemsJSON), &rawItems); err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("invalid items_json: %v", err)), nil
		}

		if len(rawItems) == 0 {
			return mcp.NewToolResultText(`{"analyzed": true, "extracted": 0, "message": "No knowledge items provided."}`), nil
		}

		var items []model.KnowledgeItem
		for _, raw := range rawItems {
			switch raw.Type {
			case "pitfall", "decision", "faq":
			default:
				continue
			}
			if raw.Title == "" || raw.Content == "" {
				continue
			}

			items = append(items, model.KnowledgeItem{
				ID:      "auto-" + uuid.New().String()[:8],
				Type:    raw.Type,
				Title:   raw.Title,
				Content: raw.Content,
				Tags:    parseTags(raw.Tags),
				Status:  "auto",
			})
		}

		if len(items) == 0 {
			return mcp.NewToolResultText(`{"analyzed": true, "extracted": 0, "message": "No valid knowledge items after filtering."}`), nil
		}

		// Deduplicate
		var deduped []model.KnowledgeItem
		for _, item := range items {
			if !isDuplicate(svc, repoURL, item.Title, item.Type) {
				deduped = append(deduped, item)
			}
		}
		items = deduped

		if len(items) == 0 {
			return mcp.NewToolResultText(`{"analyzed": true, "extracted": 0, "message": "All extracted items already exist in the knowledge base."}`), nil
		}

		layers := model.Layers{
			Knowledge: model.KnowledgeLayer{Items: items},
		}
		_, err = svc.SaveLayers(repoURL, layers, "merge", "ai-session-analyze")
		if err != nil {
			logger.Warn("mcp", "analyze session save failed", "repo", repoURL, "err", err)
			return mcp.NewToolResultError(fmt.Sprintf("save failed: %v", err)), nil
		}

		var titles []string
		for _, item := range items {
			titles = append(titles, fmt.Sprintf("[%s] %s", item.Type, item.Title))
		}

		logger.Info("mcp", "session analyzed", "repo", repoURL, "extracted", len(items))

		result := map[string]any{
			"analyzed":  true,
			"extracted": len(items),
			"items":     titles,
			"message":   fmt.Sprintf("Saved %d knowledge items from session analysis.", len(items)),
		}
		return mcp.NewToolResultText(marshalResult(result)), nil
	}
}

// --- Helpers ---

func requireString(args map[string]any, key string) (string, error) {
	v, ok := args[key]
	if !ok {
		return "", fmt.Errorf("missing required parameter: %s", key)
	}
	s, ok := v.(string)
	if !ok {
		return "", fmt.Errorf("parameter %s must be a string", key)
	}
	return s, nil
}

func optString(args map[string]any, key string) string {
	s, _ := args[key].(string)
	return s
}

func marshalResult(v any) string {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		logger.Warn("mcp", "json marshal failed", "err", err)
		return "{}"
	}
	return string(data)
}

// isDuplicate checks if similar knowledge already exists.
func isDuplicate(svc *service.Service, repoURL, title, kType string) bool {
	existing, _ := svc.Search(repoURL, title, kType, 3)
	if existing == nil {
		return false
	}
	newTitle := strings.ToLower(title)
	for _, ex := range existing.Items {
		exTitle := strings.ToLower(ex.Item.Title)
		if exTitle == newTitle ||
			(len(newTitle) > 15 && strings.Contains(exTitle, newTitle)) ||
			(len(exTitle) > 15 && strings.Contains(newTitle, exTitle)) {
			return true
		}
	}
	return false
}

func parseTags(tagsStr string) []string {
	if tagsStr == "" {
		return nil
	}
	var tags []string
	for _, t := range strings.Split(tagsStr, ",") {
		t = strings.TrimSpace(t)
		if t != "" {
			tags = append(tags, t)
		}
	}
	return tags
}

var timeNow = func() time.Time { return time.Now() }

func hasEncodingIssues(text string) bool {
	if !utf8.ValidString(text) {
		return true
	}
	garbledPatterns := []string{"锟斤拷", "锟�", "\ufffd\ufffd"}
	for _, p := range garbledPatterns {
		if strings.Contains(text, p) {
			return true
		}
	}
	return false
}

func extractRepoName(url string) string {
	if idx := strings.LastIndex(url, "/"); idx >= 0 {
		name := url[idx+1:]
		name = strings.TrimSuffix(name, ".git")
		return name
	}
	if idx := strings.LastIndex(url, ":"); idx >= 0 {
		name := url[idx+1:]
		name = strings.TrimSuffix(name, ".git")
		if slashIdx := strings.LastIndex(name, "/"); slashIdx >= 0 {
			name = name[slashIdx+1:]
		}
		return name
	}
	return url
}
