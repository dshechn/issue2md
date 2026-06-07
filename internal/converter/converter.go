// Package converter 把领域模型 model.Thread 渲染为 GitHub Flavored Markdown
// 文档（含 YAML frontmatter）。它是纯函数式的，只依赖 model，不涉及任何 I/O
// 或网络（见 specs/001-core-functionality/plan.md §3.1、§5.2）。
package converter

import (
	"strings"
	"time"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// timeLayout 是 spec FR-OUTPUT-4 规定的时间格式：精确到分。
const timeLayout = "2006-01-02 15:04"

// Options 控制可选输出（spec FR-CLI-3）。
type Options struct {
	// Reactions 为 true 时在主楼与各评论下方渲染 reaction 统计行（--reactions）。
	Reactions bool
	// LinkUsers 为 true 时把 @用户名 渲染为指向其 GitHub 主页的链接（--link-users）。
	LinkUsers bool
	// GeneratedAt 是写入 frontmatter 的生成时间。由调用方显式注入（而非内部
	// time.Now()），以保证 Convert 是纯函数、可复现测试（宪法 3.2）。
	GeneratedAt time.Time
}

// Convert 把一个 Thread 渲染为完整的 GFM 文档。
//
// 结构（spec §4 / §6）：frontmatter → H1 标题 → 元信息块 → 主楼正文 →
// （可选）主楼 reactions →（Discussion）采纳答案高亮 →（PR）Reviews 节 →
// 评论节。纯函数：无 I/O、无网络、无全局状态。
func Convert(t *model.Thread, opts Options) (string, error) {
	var b strings.Builder

	b.WriteString(renderFrontmatter(t, opts))
	b.WriteString("\n")
	b.WriteString(renderHeader(t, opts))

	if t.Body != "" {
		b.WriteString("\n")
		b.WriteString(t.Body)
		b.WriteString("\n")
	}

	if opts.Reactions && t.Reactions.Total() > 0 {
		b.WriteString("\n")
		b.WriteString(renderReactions(t.Reactions))
		b.WriteString("\n")
	}

	// Discussion 采纳答案高亮（spec §6.3，置于主楼之后、评论之前）。
	if answer := renderAnswer(t, opts); answer != "" {
		b.WriteString("\n")
		b.WriteString(answer)
	}

	// PR 的 Reviews 单独成节（spec §6.2 / FR-CONTENT-3）。
	if reviews := renderReviews(t, opts); reviews != "" {
		b.WriteString("\n---\n\n")
		b.WriteString(reviews)
	}

	b.WriteString("\n---\n\n")
	b.WriteString(renderComments(t, opts))

	return b.String(), nil
}

// kindDisplay 返回类型在元信息块中的显示名。
func kindDisplay(k model.Kind) string {
	switch k {
	case model.KindIssue:
		return "Issue"
	case model.KindPullRequest:
		return "Pull Request"
	case model.KindDiscussion:
		return "Discussion"
	default:
		return string(k)
	}
}

// stateDisplay 返回状态的图标 + 文字（spec §6：🟢 Open / 🔴 Closed）。
func stateDisplay(state string) string {
	if strings.EqualFold(state, "open") {
		return "🟢 Open"
	}
	return "🔴 Closed"
}

// formatTime 按 spec 规定格式渲染时间。时间按其自身携带的时区格式化
// （fixture/真实数据决定时区；CLI 层会先转为本地时区，FR-OUTPUT-4）。
func formatTime(tm time.Time) string {
	return tm.Format(timeLayout)
}
