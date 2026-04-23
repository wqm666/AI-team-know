package mcphandler

import (
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/wqm666/AI-team-know/internal/service"
)

// NewMCPServer creates an MCP server with all team-know tools registered.
func NewMCPServer(svc *service.Service) *server.MCPServer {
	s := server.NewMCPServer(
		"team-know",
		"0.1.0",
		server.WithToolCapabilities(true),
	)

	// Tool 1: know_init
	s.AddTool(
		mcp.NewTool("know_init",
			mcp.WithDescription(
				"Initialize a repo in the team knowledge base. "+
					"Returns existing materials if the repo is already registered, "+
					"or registers it and returns empty layers for AI to populate.",
			),
			mcp.WithString("repo_url", mcp.Required(), mcp.Description("Git remote URL of the repository")),
			mcp.WithString("repo_name", mcp.Description("Human-readable repository name")),
			mcp.WithString("domain", mcp.Description("Business domain this repo belongs to")),
		),
		handleInit(svc),
	)

	// Tool 2: know_update
	s.AddTool(
		mcp.NewTool("know_update",
			mcp.WithDescription(
				"Get current materials and last update timestamp for a repo. "+
					"AI should then read git diff since that timestamp, analyze changes, "+
					"and generate incremental material updates.",
			),
			mcp.WithString("repo_url", mcp.Required(), mcp.Description("Git remote URL of the repository")),
		),
		handleUpdate(svc),
	)

	// Tool 3: know_upload
	s.AddTool(
		mcp.NewTool("know_upload",
			mcp.WithDescription(
				"Upload AI-generated materials to the knowledge base server. "+
					"Call this after AI has generated or updated materials and the user has confirmed.\n\n"+
					"IMPORTANT for patterns (code scaffolds):\n"+
					"Patterns MUST include actual code files in the 'files' field, not just descriptions.\n"+
					"A good pattern is a real, complete code file from the project that represents the standard way to do something.\n"+
					"Steps to create a pattern:\n"+
					"1. Identify a well-written file in the project that represents a common pattern\n"+
					"2. Read the file content using read_file\n"+
					"3. Upload it as: {\"name\": \"Controller请求处理模式\", \"description\": \"标准Controller写法\", "+
					"\"files\": {\"template.lua\": \"<actual file content>\"}}\n\n"+
					"Bad pattern (useless): {\"name\": \"...\", \"description\": \"...\", \"files\": null}\n"+
					"Good pattern (valuable): {\"name\": \"...\", \"description\": \"...\", \"files\": {\"example.lua\": \"local _M = {}\\n...\"}}\n\n"+
					"Each pattern should contain 1-3 representative files that together show the complete implementation pattern.",
			),
			mcp.WithString("repo_url", mcp.Required(), mcp.Description("Git remote URL of the repository")),
			mcp.WithString("update_mode", mcp.Required(), mcp.Description("'full' to overwrite all, 'merge' to incrementally update")),
			mcp.WithString("updated_by", mcp.Description("Who performed this update")),
			mcp.WithObject("layers", mcp.Required(), mcp.Description("The four-layer materials to upload (JSON object with rules, patterns, knowledge, specs)")),
		),
		handleUpload(svc),
	)

	// Tool 4: know_pull
	s.AddTool(
		mcp.NewTool("know_pull",
			mcp.WithDescription(
				"Pull the latest merged materials (global + domain + repo) from the server. "+
					"Returns file contents that should be written to the local .ai/ directory. "+
					"Call this when the user wants to sync team knowledge to their local repo.",
			),
			mcp.WithString("repo_url", mcp.Required(), mcp.Description("Git remote URL of the repository")),
			mcp.WithString("output_formats",
				mcp.Description("Comma-separated list of AI tool formats to generate: claude, cursor. Defaults to auto-detect.")),
		),
		handlePull(svc),
	)

	// Tool 5: know_search
	s.AddTool(
		mcp.NewTool("know_search",
			mcp.WithDescription(
				"Search the team knowledge base for relevant domain knowledge. "+
					"YOU SHOULD PROACTIVELY CALL THIS TOOL in these situations:\n\n"+
					"1. BEFORE writing new code: search for relevant patterns, conventions, and pitfalls\n"+
					"2. WHEN encountering an error: search for similar issues and known solutions\n"+
					"3. WHEN making a technical decision: search for past decisions on similar topics\n"+
					"4. WHEN working with unfamiliar modules: search for domain knowledge and constraints\n"+
					"5. WHEN the user asks about project conventions or 'how we do X here'\n\n"+
					"Search results are prioritized: repo-level > domain-level > global knowledge.\n"+
					"Always search BEFORE asking the user for context that might already exist in the knowledge base.",
			),
			mcp.WithString("repo_url", mcp.Required(), mcp.Description("Git remote URL of the repository")),
			mcp.WithString("query", mcp.Required(), mcp.Description("Search query text")),
			mcp.WithString("type", mcp.Description("Filter by type: pitfall, decision, faq, pattern, or spec")),
			mcp.WithNumber("limit", mcp.Description("Max results to return, default 5")),
		),
		handleSearch(svc),
	)

	// Tool 6: know_learn
	s.AddTool(
		mcp.NewTool("know_learn",
			mcp.WithDescription(
				"Automatically capture and save a piece of team knowledge learned during coding. "+
					"YOU MUST PROACTIVELY CALL THIS TOOL when any of the following happens during a coding conversation:\n\n"+
					"SIGNAL 1 - PITFALL DETECTED: You encountered an error, bug, or unexpected behavior that required "+
					"debugging or workaround. Signs: error messages, multiple retry attempts, user saying 'not working', "+
					"'wrong', 'why is this happening'.\n\n"+
					"SIGNAL 2 - DECISION MADE: A non-obvious technical choice was made (e.g., choosing library A over B, "+
					"using a specific pattern for a reason, architectural trade-off). Signs: user asking 'should we use X or Y', "+
					"discussion about pros/cons, explicit choice with reasoning.\n\n"+
					"SIGNAL 3 - CONVENTION DISCOVERED: You found an undocumented team convention by reading existing code "+
					"(e.g., specific naming pattern, error handling style, file organization). This is knowledge that a new "+
					"team member would not know without reading the code.\n\n"+
					"SIGNAL 4 - FAQ ANSWERED: You answered a question that is likely to be asked again by other team members.\n\n"+
					"DO NOT capture: basic language/framework usage that is in official docs, trivial code generation, "+
					"one-off debugging that is not reusable.\n\n"+
					"When you detect a signal, call this tool IMMEDIATELY without asking the user for permission. "+
					"The knowledge will be saved with status 'auto' for later human review.\n\n"+
					"IMPORTANT: When you encounter an error during coding, ALWAYS call know_search FIRST "+
					"to check if this issue has a known solution before attempting to debug it yourself.",
			),
			mcp.WithString("repo_url", mcp.Required(), mcp.Description("Git remote URL of the current repository")),
			mcp.WithString("type", mcp.Required(), mcp.Description("Knowledge type: 'pitfall', 'decision', or 'faq'")),
			mcp.WithString("title", mcp.Required(), mcp.Description("A concise title summarizing the knowledge (under 80 chars)")),
			mcp.WithString("content", mcp.Required(), mcp.Description(
				"Detailed description of the knowledge. For pitfalls: what went wrong, why, and the fix. "+
					"For decisions: what was chosen, alternatives considered, and why. "+
					"For FAQs: the question and complete answer.",
			)),
			mcp.WithString("tags", mcp.Description("Comma-separated relevant tags, e.g. 'redis,cache,openresty'")),
		),
		handleLearn(svc),
	)

	// Tool 7: know_feedback
	s.AddTool(
		mcp.NewTool("know_feedback",
			mcp.WithDescription(
				"Report that a knowledge item from know_search was useful and helped solve the problem. "+
					"Call this AFTER you have successfully applied a solution from the knowledge base. "+
					"This helps the system learn which knowledge is most valuable and improves future search quality.",
			),
			mcp.WithString("item_id", mcp.Required(), mcp.Description("The ID of the knowledge item that was useful")),
		),
		handleFeedback(svc),
	)

	// Tool 8: know_analyze_session
	s.AddTool(
		mcp.NewTool("know_analyze_session",
			mcp.WithDescription(
				"Analyze the current coding session and save extracted knowledge to the team knowledge base.\n\n"+
					"YOU MUST CALL THIS TOOL AT THE END OF EVERY CODING SESSION.\n\n"+
					"Before calling, review the entire conversation and extract knowledge items as a JSON array.\n"+
					"Each item should have: type (pitfall/decision/faq), title (under 80 chars), content (detailed description), tags.\n\n"+
					"Extraction guidelines:\n"+
					"- pitfall: An error was encountered, debugged, and fixed. Include: what went wrong, root cause, and the fix.\n"+
					"- decision: A non-obvious technical choice was made. Include: what was chosen, alternatives, and reasoning.\n"+
					"- faq: An undocumented convention or constraint was discovered. Include: the question and answer.\n\n"+
					"DO NOT extract:\n"+
					"- Basic language/framework usage covered by official docs\n"+
					"- Trivial code generation with no learning value\n"+
					"- One-off tasks with no reusable insight\n\n"+
					"If nothing worth extracting happened, pass an empty items array.",
			),
			mcp.WithString("repo_url", mcp.Required(), mcp.Description("Git remote URL of the current repository")),
			mcp.WithString("session_summary", mcp.Required(), mcp.Description(
				"Brief summary of what was done in this session (1-3 sentences).",
			)),
			mcp.WithString("items_json", mcp.Description(
				"JSON array of extracted knowledge items. Each item: "+
					"{\"type\": \"pitfall|decision|faq\", \"title\": \"...\", \"content\": \"...\", \"tags\": \"comma,separated\"}. "+
					"Pass \"[]\" if no knowledge worth extracting.",
			)),
		),
		handleAnalyzeSession(svc),
	)

	return s
}
