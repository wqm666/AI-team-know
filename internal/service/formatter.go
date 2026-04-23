package service

import (
	"fmt"
	"strings"

	"github.com/wqm666/AI-team-know/internal/model"
)

// DefaultFormatter converts Layers into local files for different AI tools.
type DefaultFormatter struct{}

func (f *DefaultFormatter) Format(layers *model.Layers, formats []string) map[string]string {
	files := make(map[string]string)

	// Only rules are pulled to local — everything else is via know_search
	if layers.Rules.Content != "" {
		files[".ai/rules.md"] = layers.Rules.Content
	}

	// Generate tool-specific config files
	for _, format := range formats {
		switch format {
		case "claude":
			files["CLAUDE.md"] = generateClaudeMD(layers)
		case "cursor":
			files[".cursorrules"] = generateCursorRules(layers)
		}
	}

	return files
}

func generateClaudeMD(layers *model.Layers) string {
	var sb strings.Builder
	sb.WriteString("# 项目知识库\n\n")
	sb.WriteString("本项目使用 team-know 管理团队知识。\n\n")

	// 编码前必读
	sb.WriteString("## 编码前必读\n\n")
	if layers.Rules.Content != "" {
		sb.WriteString("- `.ai/rules.md` — 开发规范（必读，严格遵循）\n")
	}

	total := len(layers.Knowledge.Items) + len(layers.Patterns.Items) + len(layers.Specs.Items)
	if total > 0 {
		sb.WriteString(fmt.Sprintf("- 团队知识库（%d 条）— 通过 `know_search` 按需检索：\n", total))
		if len(layers.Patterns.Items) > 0 {
			sb.WriteString(fmt.Sprintf("  - 代码样板间 %d 个（`know_search` type=\"pattern\"）\n", len(layers.Patterns.Items)))
		}
		if len(layers.Knowledge.Items) > 0 {
			sb.WriteString(fmt.Sprintf("  - 领域知识 %d 条（踩坑/决策/FAQ）\n", len(layers.Knowledge.Items)))
		}
		if len(layers.Specs.Items) > 0 {
			sb.WriteString(fmt.Sprintf("  - 接口规范 %d 份（type=\"spec\"）\n", len(layers.Specs.Items)))
		}
	}
	sb.WriteString("\n")

	// 写新代码
	sb.WriteString("## 写新代码的原则\n\n")
	sb.WriteString("**能抄不写，能连不造，能复用不原创。**\n\n")
	sb.WriteString("1. 先调用 `know_search`(type=\"pattern\") 搜索是否有类似的样板间\n")
	sb.WriteString("2. 如果有，复制样板间代码作为骨架，只在业务差异点编写新代码\n")
	sb.WriteString("3. 如果没有，调用 `know_search` 搜索相关经验和规范\n")
	sb.WriteString("4. 完成一个好的实现后，用 `know_upload` 将其作为新样板间上传（必须包含完整代码文件）\n\n")

	// 遇错先搜
	sb.WriteString("## 遇错先搜\n\n")
	sb.WriteString("编码过程中遇到报错或异常时，**必须先调用 `know_search` 搜索已知解决方案**，再尝试自行调试。\n\n")

	// 知识贡献
	sb.WriteString("## 知识贡献\n\n")
	sb.WriteString("开发过程中遇到以下情况时，必须调用 `know_learn` 工具将经验上传到团队知识库：\n\n")
	sb.WriteString("- **踩坑（pitfall）**：遇到 bug、报错、非预期行为，记录问题现象、原因和解决方案\n")
	sb.WriteString("- **技术决策（decision）**：选择了方案 A 而非方案 B，记录选型理由和权衡\n")
	sb.WriteString("- **新发现（faq）**：发现了未文档化的约定、隐含逻辑或容易误解的设计\n\n")
	sb.WriteString("不需要征求用户同意，检测到信号即自动调用。\n\n")

	// 会话结束
	sb.WriteString("## 会话结束时\n\n")
	sb.WriteString("每次编码会话结束前，**必须**调用 `know_analyze_session` 工具，传入本次会话的完整摘要。\n")
	sb.WriteString("即使你已经在会话中调用过 `know_learn`，也要调用此工具作为兜底。\n\n")

	// 自动同步
	sb.WriteString("## 自动同步\n\n")
	sb.WriteString("每次开始新的对话时，检查 `.ai/` 目录是否存在：\n")
	sb.WriteString("- 如果不存在，自动执行 `know_init`（用 git remote URL）和 `know_pull` 拉取团队知识\n")
	sb.WriteString("- 如果存在但超过 7 天未更新，建议用户执行 `know_pull` 同步最新知识\n")

	return sb.String()
}

func generateCursorRules(layers *model.Layers) string {
	var sb strings.Builder
	sb.WriteString("# 项目知识库\n\n")

	// 编码前必读
	if layers.Rules.Content != "" {
		sb.WriteString("严格遵循 .ai/rules.md 中的所有开发规范。\n\n")
	}

	total := len(layers.Knowledge.Items) + len(layers.Patterns.Items) + len(layers.Specs.Items)
	if total > 0 {
		sb.WriteString(fmt.Sprintf("团队知识库共 %d 条，通过 know_search 按需检索（样板间/踩坑/决策/规范）。\n\n", total))
	}

	// 写新代码
	sb.WriteString("## 写新代码\n\n")
	sb.WriteString("能抄不写。先 know_search(type=\"pattern\") 搜索样板间，有就复制后改差异点。\n")
	sb.WriteString("完成好的实现后用 know_upload 上传为新样板间（必须包含完整代码文件）。\n\n")

	// 遇错先搜
	sb.WriteString("## 遇错先搜\n\n")
	sb.WriteString("遇到报错先调用 know_search 搜索已知解决方案，再自行调试。\n\n")

	// 知识贡献
	sb.WriteString("## 知识贡献\n\n")
	sb.WriteString("踩坑/技术决策/新发现 → 立即调用 know_learn 上传，不需要征求用户同意。\n\n")

	// 会话结束
	sb.WriteString("## 会话结束\n\n")
	sb.WriteString("结束前必须调用 know_analyze_session 传入会话摘要，自动提取知识。\n\n")

	// 自动同步
	sb.WriteString("## 自动同步\n\n")
	sb.WriteString("如果 .ai/ 目录不存在，自动执行 know_init 和 know_pull 拉取团队知识。\n")

	return sb.String()
}
