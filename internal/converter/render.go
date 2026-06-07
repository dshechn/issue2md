package converter

import (
	"fmt"
	"strings"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// renderFrontmatter 渲染顶部的 YAML frontmatter（spec §6 / FR-OUTPUT-3 / AC-17）。
// 字段顺序固定；Discussion 额外输出 is_answered。
func renderFrontmatter(t *model.Thread, opts Options) string {
	var b strings.Builder
	b.WriteString("---\n")
	fmt.Fprintf(&b, "source_url: %s\n", t.URL)
	fmt.Fprintf(&b, "type: %s\n", t.Kind)
	fmt.Fprintf(&b, "number: %d\n", t.Number)
	fmt.Fprintf(&b, "title: %s\n", yamlQuote(t.Title))
	fmt.Fprintf(&b, "state: %s\n", t.State)
	fmt.Fprintf(&b, "author: %s\n", t.Author.Login)
	fmt.Fprintf(&b, "created_at: %s\n", formatTime(t.CreatedAt))
	fmt.Fprintf(&b, "comments_count: %d\n", len(t.Comments))
	if t.Kind == model.KindDiscussion {
		fmt.Fprintf(&b, "is_answered: %t\n", t.AnsweredCommentID != "")
	}
	b.WriteString("generated_by: issue2md\n")
	fmt.Fprintf(&b, "generated_at: %s\n", formatTime(opts.GeneratedAt))
	b.WriteString("---\n")
	return b.String()
}

// yamlQuote 用双引号包裹字符串并转义内部的反斜杠与双引号，保证 frontmatter
// 中的 title 始终是合法 YAML（标题可能含 : # 等特殊字符）。
func yamlQuote(s string) string {
	s = strings.ReplaceAll(s, `\`, `\\`)
	s = strings.ReplaceAll(s, `"`, `\"`)
	return `"` + s + `"`
}

// renderHeader 渲染 H1 标题与元信息块（spec §6）：
//
//	# 标题
//
//	> **#N** · 类型 · 🟢 Open
//	> 作者 @login · 创建于 时间
func renderHeader(t *model.Thread, opts Options) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", t.Title)
	fmt.Fprintf(&b, "> **#%d** · %s · %s\n", t.Number, kindDisplay(t.Kind), stateDisplay(t.State))
	fmt.Fprintf(&b, "> 作者 %s · 创建于 %s\n", renderUser(t.Author, opts), formatTime(t.CreatedAt))
	return b.String()
}

// renderUser 渲染用户：默认 @login；LinkUsers 开启时渲染为指向主页的链接
// （spec AC-15）。
func renderUser(u model.User, opts Options) string {
	if opts.LinkUsers && u.URL != "" {
		return fmt.Sprintf("[@%s](%s)", u.Login, u.URL)
	}
	return "@" + u.Login
}

// reactionOrder 固定 reaction 的渲染顺序与 emoji（spec §6）。
var reactionOrder = []struct {
	emoji string
	count func(model.Reactions) int
}{
	{"👍", func(r model.Reactions) int { return r.ThumbsUp }},
	{"👎", func(r model.Reactions) int { return r.ThumbsDown }},
	{"😄", func(r model.Reactions) int { return r.Laugh }},
	{"🎉", func(r model.Reactions) int { return r.Hooray }},
	{"😕", func(r model.Reactions) int { return r.Confused }},
	{"❤️", func(r model.Reactions) int { return r.Heart }},
	{"🚀", func(r model.Reactions) int { return r.Rocket }},
	{"👀", func(r model.Reactions) int { return r.Eyes }},
}

// renderReactions 渲染一行 reaction 统计，只包含计数大于 0 的项，
// 用 " · " 连接（spec §6，例如「👍 12 · 🎉 3」）。调用方负责判断是否渲染。
func renderReactions(r model.Reactions) string {
	var parts []string
	for _, it := range reactionOrder {
		if n := it.count(r); n > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", it.emoji, n))
		}
	}
	return strings.Join(parts, " · ")
}

// renderComments 渲染评论节（spec §6）：
//
//	## 评论 (N)
//
//	### @作者 · 时间
//
//	正文
//
//	（可选 reactions）
//
// 评论之间以 "---" 分隔。
func renderComments(t *model.Thread, opts Options) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## 评论 (%d)\n", len(t.Comments))

	for i, c := range t.Comments {
		if i > 0 {
			b.WriteString("\n---\n")
		}
		fmt.Fprintf(&b, "\n### %s · %s\n", renderUser(c.Author, opts), formatTime(c.CreatedAt))
		if c.Body != "" {
			fmt.Fprintf(&b, "\n%s\n", c.Body)
		}
		if opts.Reactions && c.Reactions.Total() > 0 {
			fmt.Fprintf(&b, "\n%s\n", renderReactions(c.Reactions))
		}
	}
	return b.String()
}
