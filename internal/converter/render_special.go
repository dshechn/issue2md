package converter

import (
	"fmt"
	"strings"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// renderReviews 渲染 PR 的 Reviews 节（spec §6.2 / FR-CONTENT-3）。
// 非 PR 或无 Review 时返回空串（调用方据此决定是否输出该节）。
//
//	## Reviews
//
//	### @作者 · 时间 · ✅ Approved
//
//	正文
func renderReviews(t *model.Thread, opts Options) string {
	if t.Kind != model.KindPullRequest || len(t.Reviews) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteString("## Reviews\n")
	for _, r := range t.Reviews {
		fmt.Fprintf(&b, "\n### %s · %s · %s\n", renderUser(r.Author, opts), formatTime(r.CreatedAt), reviewStateDisplay(r.State))
		if r.Body != "" {
			fmt.Fprintf(&b, "\n%s\n", r.Body)
		}
	}
	return b.String()
}

// reviewStateDisplay 返回 Review 状态的图标 + 文字（spec §6.2 说明）。
func reviewStateDisplay(s model.ReviewState) string {
	switch s {
	case model.ReviewApproved:
		return "✅ Approved"
	case model.ReviewChangesRequested:
		return "🔄 Changes requested"
	default:
		return "💬 Commented"
	}
}

// renderAnswer 渲染 Discussion 的采纳答案高亮块（spec §6.3 / FR-CONTENT-4）。
// 用 GFM Alert (> [!IMPORTANT]) 置顶；该答案在评论节中仍按时间原位保留
// （此处只负责顶部高亮的那一份）。无采纳答案时返回空串。
//
//	> [!IMPORTANT]
//	> ### ✅ 已采纳答案 — @作者 · 时间
//	>
//	> 正文
func renderAnswer(t *model.Thread, opts Options) string {
	if t.Kind != model.KindDiscussion || t.AnsweredCommentID == "" {
		return ""
	}
	answer := findComment(t.Comments, t.AnsweredCommentID)
	if answer == nil {
		return ""
	}

	var b strings.Builder
	b.WriteString("> [!IMPORTANT]\n")
	fmt.Fprintf(&b, "> ### ✅ 已采纳答案 — %s · %s\n", renderUser(answer.Author, opts), formatTime(answer.CreatedAt))
	b.WriteString(">\n")
	for _, line := range strings.Split(answer.Body, "\n") {
		if line == "" {
			b.WriteString(">\n")
			continue
		}
		fmt.Fprintf(&b, "> %s\n", line)
	}
	return b.String()
}

// findComment 按 ID 查找评论，未找到返回 nil。
func findComment(comments []model.Comment, id string) *model.Comment {
	for i := range comments {
		if comments[i].ID == id {
			return &comments[i]
		}
	}
	return nil
}
