package github

import (
	"net/url"
	"testing"
	"time"

	"github.com/shurcooL/githubv4"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// uri 构造一个 githubv4.URI（测试辅助）。
func uri(t *testing.T, s string) githubv4.URI {
	t.Helper()
	u, err := url.Parse(s)
	if err != nil {
		t.Fatalf("构造 URI %q 失败: %v", s, err)
	}
	return githubv4.URI{URL: u}
}

// dt 构造一个 githubv4.DateTime（测试辅助）。
func dt(t time.Time) githubv4.DateTime { return githubv4.DateTime{Time: t} }

var fixedTime = time.Date(2026, 1, 15, 9, 30, 0, 0, time.UTC)

func TestConvReactions(t *testing.T) {
	tests := []struct {
		name   string
		groups []reactionGroup
		want   model.Reactions
	}{
		{name: "空", groups: nil, want: model.Reactions{}},
		{
			name: "ThumbsUp 与 Hooray",
			groups: []reactionGroup{
				grp(githubv4.ReactionContentThumbsUp, 12),
				grp(githubv4.ReactionContentHooray, 3),
			},
			want: model.Reactions{ThumbsUp: 12, Hooray: 3},
		},
		{
			name: "八种齐全",
			groups: []reactionGroup{
				grp(githubv4.ReactionContentThumbsUp, 1),
				grp(githubv4.ReactionContentThumbsDown, 2),
				grp(githubv4.ReactionContentLaugh, 3),
				grp(githubv4.ReactionContentHooray, 4),
				grp(githubv4.ReactionContentConfused, 5),
				grp(githubv4.ReactionContentHeart, 6),
				grp(githubv4.ReactionContentRocket, 7),
				grp(githubv4.ReactionContentEyes, 8),
			},
			want: model.Reactions{
				ThumbsUp: 1, ThumbsDown: 2, Laugh: 3, Hooray: 4,
				Confused: 5, Heart: 6, Rocket: 7, Eyes: 8,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := convReactions(tt.groups); got != tt.want {
				t.Errorf("convReactions() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// grp 构造一个 reactionGroup（测试辅助）。
func grp(c githubv4.ReactionContent, n int) reactionGroup {
	var g reactionGroup
	g.Content = c
	g.Reactors.TotalCount = githubv4.Int(n)
	return g
}

func TestConvActor(t *testing.T) {
	t.Run("正常用户", func(t *testing.T) {
		got := convActor(actor{Login: "octocat", URL: uri(t, "https://github.com/octocat")})
		want := model.User{Login: "octocat", URL: "https://github.com/octocat"}
		if got != want {
			t.Errorf("convActor() = %+v, want %+v", got, want)
		}
	})
	// 已删除用户：author 为 null → 零值 actor，URL 内部 *url.URL 为 nil。
	// 此用例驱动 convActor 的 nil 防护（否则 URI.String() panic）。
	t.Run("已删除用户(零值)不 panic", func(t *testing.T) {
		got := convActor(actor{})
		want := model.User{Login: "", URL: ""}
		if got != want {
			t.Errorf("convActor(zero) = %+v, want %+v", got, want)
		}
	})
}

func TestNormalizeState(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"OPEN", "open"},
		{"CLOSED", "closed"},
		{"MERGED", "closed"},
		{"open", "open"},
	}
	for _, tt := range tests {
		if got := normalizeState(tt.in); got != tt.want {
			t.Errorf("normalizeState(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

func TestIssueToThread(t *testing.T) {
	var q issueQuery
	is := &q.Repository.Issue
	is.Number = 123
	is.Title = "登录页样式错乱"
	is.Body = "正文"
	is.State = "OPEN"
	is.CreatedAt = dt(fixedTime)
	is.URL = uri(t, "https://github.com/o/r/issues/123")
	is.Author = actor{Login: "octocat", URL: uri(t, "https://github.com/octocat")}
	is.ReactionGroups = []reactionGroup{grp(githubv4.ReactionContentThumbsUp, 12)}
	is.Comments.Nodes = []commentNode{
		{
			ID:        "c1",
			Body:      "评论一",
			CreatedAt: dt(fixedTime.Add(time.Hour)),
			Author:    actor{Login: "alice", URL: uri(t, "https://github.com/alice")},
		},
	}

	ref := model.Ref{Kind: model.KindIssue, Owner: "o", Repo: "r", Number: 123}
	got := issueToThread(&q, ref)

	if got.Kind != model.KindIssue {
		t.Errorf("Kind = %v, want issue", got.Kind)
	}
	if got.Title != "登录页样式错乱" || got.State != "open" || got.Number != 123 {
		t.Errorf("基本字段错误: %+v", got)
	}
	if got.Owner != "o" || got.Repo != "r" {
		t.Errorf("Owner/Repo 错误: %+v", got)
	}
	if got.Author.Login != "octocat" || got.Author.URL != "https://github.com/octocat" {
		t.Errorf("Author 错误: %+v", got.Author)
	}
	if got.Reactions.ThumbsUp != 12 {
		t.Errorf("Reactions 错误: %+v", got.Reactions)
	}
	if len(got.Comments) != 1 || got.Comments[0].Author.Login != "alice" || got.Comments[0].ID != "c1" {
		t.Errorf("Comments 错误: %+v", got.Comments)
	}
	if !got.CreatedAt.Equal(fixedTime) {
		t.Errorf("CreatedAt = %v, want %v", got.CreatedAt, fixedTime)
	}
}

func TestPullRequestToThread(t *testing.T) {
	var q pullRequestQuery
	pr := &q.Repository.PullRequest
	pr.Number = 456
	pr.Title = "修复样式"
	pr.State = "MERGED"
	pr.CreatedAt = dt(fixedTime)
	pr.URL = uri(t, "https://github.com/o/r/pull/456")
	pr.Author = actor{Login: "bob", URL: uri(t, "https://github.com/bob")}
	pr.Reviews.Nodes = []reviewNode{
		{Body: "LGTM", State: githubv4.PullRequestReviewStateApproved, CreatedAt: dt(fixedTime), Author: actor{Login: "alice", URL: uri(t, "https://github.com/alice")}},
		{Body: "改一下", State: githubv4.PullRequestReviewStateChangesRequested, CreatedAt: dt(fixedTime), Author: actor{Login: "carol", URL: uri(t, "https://github.com/carol")}},
	}

	ref := model.Ref{Kind: model.KindPullRequest, Owner: "o", Repo: "r", Number: 456}
	got := pullRequestToThread(&q, ref)

	if got.Kind != model.KindPullRequest {
		t.Errorf("Kind = %v, want pull_request", got.Kind)
	}
	if got.State != "closed" { // MERGED → closed
		t.Errorf("State = %q, want closed", got.State)
	}
	if len(got.Reviews) != 2 {
		t.Fatalf("Reviews 数量 = %d, want 2", len(got.Reviews))
	}
	if got.Reviews[0].State != model.ReviewApproved {
		t.Errorf("Reviews[0].State = %v, want approved", got.Reviews[0].State)
	}
	if got.Reviews[1].State != model.ReviewChangesRequested {
		t.Errorf("Reviews[1].State = %v, want changes_requested", got.Reviews[1].State)
	}
}

func TestDiscussionToThread(t *testing.T) {
	var q discussionQuery
	d := &q.Repository.Discussion
	d.Number = 789
	d.Title = "如何配置 token"
	d.CreatedAt = dt(fixedTime)
	d.URL = uri(t, "https://github.com/o/r/discussions/789")
	d.Author = actor{Login: "newbie", URL: uri(t, "https://github.com/newbie")}
	d.Answer.ID = "answer-comment-id"
	d.Comments.Nodes = []commentNode{
		{ID: "answer-comment-id", Body: "设置环境变量", CreatedAt: dt(fixedTime), Author: actor{Login: "maintainer", URL: uri(t, "https://github.com/maintainer")}},
	}

	ref := model.Ref{Kind: model.KindDiscussion, Owner: "o", Repo: "r", Number: 789}
	got := discussionToThread(&q, ref)

	if got.Kind != model.KindDiscussion {
		t.Errorf("Kind = %v, want discussion", got.Kind)
	}
	if got.State != "open" {
		t.Errorf("State = %q, want open (discussion 无 open/closed)", got.State)
	}
	if got.AnsweredCommentID != "answer-comment-id" {
		t.Errorf("AnsweredCommentID = %q, want answer-comment-id", got.AnsweredCommentID)
	}
	if len(got.Comments) != 1 || got.Comments[0].ID != "answer-comment-id" {
		t.Errorf("Comments 错误: %+v", got.Comments)
	}
}

// 空 Answer（未采纳）时 AnsweredCommentID 应为空。
func TestDiscussionNoAnswer(t *testing.T) {
	var q discussionQuery
	q.Repository.Discussion.Number = 1
	q.Repository.Discussion.CreatedAt = dt(fixedTime)
	ref := model.Ref{Kind: model.KindDiscussion, Owner: "o", Repo: "r", Number: 1}
	got := discussionToThread(&q, ref)
	if got.AnsweredCommentID != "" {
		t.Errorf("未采纳时 AnsweredCommentID = %q, want 空", got.AnsweredCommentID)
	}
}
