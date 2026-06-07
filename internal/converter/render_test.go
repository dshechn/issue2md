package converter

import (
	"strings"
	"testing"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

func TestRenderReactions(t *testing.T) {
	tests := []struct {
		name string
		r    model.Reactions
		want string
	}{
		{"全零", model.Reactions{}, ""},
		{"单项", model.Reactions{ThumbsUp: 12}, "👍 12"},
		{"两项按序", model.Reactions{ThumbsUp: 12, Hooray: 3}, "👍 12 · 🎉 3"},
		{
			"全部八项按固定序",
			model.Reactions{ThumbsUp: 1, ThumbsDown: 2, Laugh: 3, Hooray: 4, Confused: 5, Heart: 6, Rocket: 7, Eyes: 8},
			"👍 1 · 👎 2 · 😄 3 · 🎉 4 · 😕 5 · ❤️ 6 · 🚀 7 · 👀 8",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := renderReactions(tt.r); got != tt.want {
				t.Errorf("renderReactions() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestYamlQuote(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{`简单标题`, `"简单标题"`},
		{`含:冒号#井号`, `"含:冒号#井号"`},
		{`含"双引号"`, `"含\"双引号\""`},
		{`含\反斜杠`, `"含\\反斜杠"`},
	}
	for _, tt := range tests {
		if got := yamlQuote(tt.in); got != tt.want {
			t.Errorf("yamlQuote(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestReviewStateDisplay(t *testing.T) {
	tests := []struct {
		s    model.ReviewState
		want string
	}{
		{model.ReviewApproved, "✅ Approved"},
		{model.ReviewChangesRequested, "🔄 Changes requested"},
		{model.ReviewCommented, "💬 Commented"},
	}
	for _, tt := range tests {
		if got := reviewStateDisplay(tt.s); got != tt.want {
			t.Errorf("reviewStateDisplay(%v) = %q, want %q", tt.s, got, tt.want)
		}
	}
}

// renderReviews 仅对 PR 且有 Review 时输出；其余返回空串。
func TestRenderReviews_Empty(t *testing.T) {
	issue := &model.Thread{Kind: model.KindIssue, Reviews: nil}
	if got := renderReviews(issue, Options{}); got != "" {
		t.Errorf("非 PR 应返回空串，得到 %q", got)
	}
	prNoReview := &model.Thread{Kind: model.KindPullRequest}
	if got := renderReviews(prNoReview, Options{}); got != "" {
		t.Errorf("PR 无 Review 应返回空串，得到 %q", got)
	}
}

// renderAnswer：非 Discussion、无采纳、或 ID 找不到时均返回空串。
func TestRenderAnswer_Empty(t *testing.T) {
	cases := []*model.Thread{
		{Kind: model.KindIssue, AnsweredCommentID: "x"},
		{Kind: model.KindDiscussion, AnsweredCommentID: ""},
		{Kind: model.KindDiscussion, AnsweredCommentID: "missing", Comments: []model.Comment{{ID: "other"}}},
	}
	for i, c := range cases {
		if got := renderAnswer(c, Options{}); got != "" {
			t.Errorf("case %d 应返回空串，得到 %q", i, got)
		}
	}
}

// 无评论时仍输出 "## 评论 (0)" 标题。
func TestRenderComments_Empty(t *testing.T) {
	thread := &model.Thread{Kind: model.KindIssue}
	got := renderComments(thread, Options{})
	if !strings.HasPrefix(got, "## 评论 (0)") {
		t.Errorf("空评论应输出 '## 评论 (0)'，得到 %q", got)
	}
}

// Convert 不应在 Body 为空时输出多余空行（健壮性）。
func TestConvert_EmptyBody(t *testing.T) {
	thread := &model.Thread{
		Kind: model.KindIssue, Number: 1, Title: "无正文", State: "open",
		Author: model.User{Login: "u"}, URL: "https://github.com/o/r/issues/1",
	}
	out, err := Convert(thread, Options{GeneratedAt: genAt})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "\n\n\n\n") {
		t.Errorf("输出含多余连续空行:\n%s", out)
	}
}
