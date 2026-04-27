package mcpstats

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const (
	defaultTopN      = 20
	maxHourlyBuckets = 168 // 7 days
	maxRecentErrors  = 50
)

type CallRecord struct {
	Tool     string    `json:"tool"`
	RepoURL  string    `json:"repo_url,omitempty"`
	Success  bool      `json:"success"`
	Error    string    `json:"error,omitempty"`
	Duration float64   `json:"duration_ms"`
	CalledAt time.Time `json:"called_at"`

	// search-specific
	Query       string `json:"query,omitempty"`
	ResultCount int    `json:"result_count,omitempty"`

	// learn-specific
	KnowledgeType string `json:"knowledge_type,omitempty"`
	Deduplicated  bool   `json:"deduplicated,omitempty"`
}

type ToolStats struct {
	TotalCalls   int     `json:"total_calls"`
	SuccessCount int     `json:"success_count"`
	ErrorCount   int     `json:"error_count"`
	AvgMs        float64 `json:"avg_ms"`
	P50Ms        float64 `json:"p50_ms"`
	P95Ms        float64 `json:"p95_ms"`
	MaxMs        float64 `json:"max_ms"`
}

type SearchStats struct {
	TotalSearches  int          `json:"total_searches"`
	EmptyResults   int          `json:"empty_results"`
	EmptyRate      float64      `json:"empty_rate"`
	AvgResultCount float64      `json:"avg_result_count"`
	TopQueries     []QueryCount `json:"top_queries"`
	EmptyQueries   []QueryCount `json:"empty_queries"`
}

type QueryCount struct {
	Query string `json:"query"`
	Count int    `json:"count"`
}

type LearnStats struct {
	TotalLearned int            `json:"total_learned"`
	Deduplicated int            `json:"deduplicated"`
	DedupeRate   float64        `json:"dedupe_rate"`
	ByType       map[string]int `json:"by_type"`
}

type RepoActivity struct {
	RepoURL    string         `json:"repo_url"`
	TotalCalls int            `json:"total_calls"`
	ByTool     map[string]int `json:"by_tool"`
	LastActive time.Time      `json:"last_active"`
}

type HourlyBucket struct {
	Hour  string `json:"hour"`
	Count int    `json:"count"`
}

type Summary struct {
	Since        time.Time             `json:"since"`
	TotalCalls   int                   `json:"total_calls"`
	ByTool       map[string]*ToolStats `json:"by_tool"`
	Search       *SearchStats          `json:"search"`
	Learn        *LearnStats           `json:"learn"`
	TopRepos     []RepoActivity        `json:"top_repos"`
	HourlyCalls  []HourlyBucket        `json:"hourly_calls"`
	RecentErrors []CallRecord          `json:"recent_errors"`
}

type Collector struct {
	mu      sync.RWMutex
	records []CallRecord
	maxSize int
}

func NewCollector(maxRecords int) *Collector {
	if maxRecords <= 0 {
		maxRecords = 100000
	}
	return &Collector{
		records: make([]CallRecord, 0, 1024),
		maxSize: maxRecords,
	}
}

func (c *Collector) Record(r CallRecord) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.records) >= c.maxSize {
		copy(c.records, c.records[len(c.records)/4:])
		c.records = c.records[:len(c.records)*3/4]
	}
	c.records = append(c.records, r)
}

func (c *Collector) Wrap(toolName string, handler server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		start := time.Now()
		result, err := handler(ctx, req)
		duration := time.Since(start).Seconds() * 1000

		rec := CallRecord{
			Tool:     toolName,
			RepoURL:  optArg(req, "repo_url"),
			Duration: duration,
			CalledAt: start,
		}

		if err != nil {
			rec.Success = false
			rec.Error = err.Error()
		} else if result != nil && result.IsError {
			rec.Success = false
			if len(result.Content) > 0 {
				if tc, ok := result.Content[0].(mcp.TextContent); ok {
					rec.Error = tc.Text
				}
			}
		} else {
			rec.Success = true
		}

		switch toolName {
		case "know_search":
			rec.Query = optArg(req, "query")
			if rec.Success && result != nil && len(result.Content) > 0 {
				if tc, ok := result.Content[0].(mcp.TextContent); ok {
					if tc.Text == "No matching knowledge found. If you solve this problem yourself, remember to call know_learn to save the solution for future team members." {
						rec.ResultCount = 0
					} else {
						rec.ResultCount = estimateResultCount(tc.Text)
					}
				}
			}
		case "know_learn":
			rec.KnowledgeType = optArg(req, "type")
			if rec.Success && result != nil && len(result.Content) > 0 {
				if tc, ok := result.Content[0].(mcp.TextContent); ok {
					if contains(tc.Text, "\"saved\":  false") || contains(tc.Text, "\"saved\": false") {
						rec.Deduplicated = true
					}
				}
			}
		}

		c.Record(rec)
		return result, err
	}
}

func (c *Collector) Summary(since time.Time) *Summary {
	c.mu.RLock()
	var filtered []CallRecord
	for _, r := range c.records {
		if !r.CalledAt.Before(since) {
			filtered = append(filtered, r)
		}
	}
	c.mu.RUnlock()

	s := &Summary{
		Since:      since,
		TotalCalls: len(filtered),
		ByTool:     make(map[string]*ToolStats),
		Search:     &SearchStats{},
		Learn:      &LearnStats{ByType: make(map[string]int)},
	}

	toolDurations := make(map[string][]float64)
	queryHits := make(map[string]int)
	emptyQueries := make(map[string]int)
	repoMap := make(map[string]*RepoActivity)
	hourMap := make(map[string]int)
	var errors []CallRecord

	for _, r := range filtered {
		// per-tool
		ts, ok := s.ByTool[r.Tool]
		if !ok {
			ts = &ToolStats{}
			s.ByTool[r.Tool] = ts
		}
		ts.TotalCalls++
		if r.Success {
			ts.SuccessCount++
		} else {
			ts.ErrorCount++
			errors = append(errors, r)
		}
		toolDurations[r.Tool] = append(toolDurations[r.Tool], r.Duration)

		// per-repo
		if r.RepoURL != "" {
			ra, ok := repoMap[r.RepoURL]
			if !ok {
				ra = &RepoActivity{RepoURL: r.RepoURL, ByTool: make(map[string]int)}
				repoMap[r.RepoURL] = ra
			}
			ra.TotalCalls++
			ra.ByTool[r.Tool]++
			if r.CalledAt.After(ra.LastActive) {
				ra.LastActive = r.CalledAt
			}
		}

		// hourly
		hourKey := r.CalledAt.Format("2006-01-02T15")
		hourMap[hourKey]++

		// search
		if r.Tool == "know_search" {
			s.Search.TotalSearches++
			if r.Query != "" {
				queryHits[r.Query]++
			}
			if r.ResultCount == 0 && r.Success {
				s.Search.EmptyResults++
				if r.Query != "" {
					emptyQueries[r.Query]++
				}
			}
		}

		// learn
		if r.Tool == "know_learn" && r.Success {
			if r.Deduplicated {
				s.Learn.Deduplicated++
			} else {
				s.Learn.TotalLearned++
			}
			if r.KnowledgeType != "" {
				s.Learn.ByType[r.KnowledgeType]++
			}
		}
	}

	// compute percentiles
	for tool, ts := range s.ByTool {
		durations := toolDurations[tool]
		if len(durations) == 0 {
			continue
		}
		sort.Float64s(durations)
		var sum float64
		for _, d := range durations {
			sum += d
		}
		ts.AvgMs = sum / float64(len(durations))
		ts.P50Ms = percentile(durations, 50)
		ts.P95Ms = percentile(durations, 95)
		ts.MaxMs = durations[len(durations)-1]
	}

	// search stats
	if s.Search.TotalSearches > 0 {
		s.Search.EmptyRate = float64(s.Search.EmptyResults) / float64(s.Search.TotalSearches)
		var totalResults int
		for _, r := range filtered {
			if r.Tool == "know_search" && r.Success {
				totalResults += r.ResultCount
			}
		}
		s.Search.AvgResultCount = float64(totalResults) / float64(s.Search.TotalSearches)
	}
	s.Search.TopQueries = topN(queryHits, defaultTopN)
	s.Search.EmptyQueries = topN(emptyQueries, defaultTopN)

	// learn stats
	total := s.Learn.TotalLearned + s.Learn.Deduplicated
	if total > 0 {
		s.Learn.DedupeRate = float64(s.Learn.Deduplicated) / float64(total)
	}

	// top repos
	var repos []RepoActivity
	for _, ra := range repoMap {
		repos = append(repos, *ra)
	}
	sort.Slice(repos, func(i, j int) bool { return repos[i].TotalCalls > repos[j].TotalCalls })
	if len(repos) > defaultTopN {
		repos = repos[:defaultTopN]
	}
	s.TopRepos = repos

	// hourly
	var hours []HourlyBucket
	for h, cnt := range hourMap {
		hours = append(hours, HourlyBucket{Hour: h, Count: cnt})
	}
	sort.Slice(hours, func(i, j int) bool { return hours[i].Hour < hours[j].Hour })
	if len(hours) > maxHourlyBuckets {
		hours = hours[len(hours)-maxHourlyBuckets:]
	}
	s.HourlyCalls = hours

	// recent errors (last 50)
	if len(errors) > maxRecentErrors {
		errors = errors[len(errors)-maxRecentErrors:]
	}
	s.RecentErrors = errors

	return s
}

// --- helpers ---

func optArg(req mcp.CallToolRequest, key string) string {
	s, _ := req.GetArguments()[key].(string)
	return s
}

func percentile(sorted []float64, p int) float64 {
	if len(sorted) == 0 {
		return 0
	}
	idx := len(sorted) * p / 100
	if idx >= len(sorted) {
		idx = len(sorted) - 1
	}
	return sorted[idx]
}

func topN(m map[string]int, n int) []QueryCount {
	var items []QueryCount
	for k, v := range m {
		items = append(items, QueryCount{Query: k, Count: v})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Count > items[j].Count })
	if len(items) > n {
		items = items[:n]
	}
	return items
}

func estimateResultCount(text string) int {
	count := 0
	for i := 0; i < len(text)-1; i++ {
		if text[i] == '{' && (i == 0 || text[i-1] == ',' || text[i-1] == '[') {
			count++
		}
	}
	if count == 0 && len(text) > 2 {
		count = 1
	}
	return count
}

func contains(s, sub string) bool {
	return len(s) >= len(sub) && searchSubstring(s, sub)
}

func searchSubstring(s, sub string) bool {
	for i := 0; i <= len(s)-len(sub); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
