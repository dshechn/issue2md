// Package model 定义在各包之间流转的领域模型。
//
// 它是依赖图的叶子包：不 import 任何其他 internal 包，也不 import 任何
// GitHub / HTTP / GraphQL 相关库。github 包负责把 API 响应翻译为这些类型，
// converter 包负责把这些类型渲染为 Markdown，两者都只依赖本包、互不依赖
// （见 specs/001-core-functionality/plan.md §3.1）。
package model

import "time"

// Kind 标识资源类型。
type Kind string

const (
	KindIssue       Kind = "issue"
	KindPullRequest Kind = "pull_request"
	KindDiscussion  Kind = "discussion"
)

// Ref 标识一个待抓取的资源，由 parser 产出、被 github.Fetcher 消费。
// 置于 model 包以保持 parser 与 github 互不依赖。
type Ref struct {
	Kind   Kind
	Owner  string
	Repo   string
	Number int
}

// Thread 统一表示一个 Issue / PR / Discussion，包含主楼与全部讨论内容。
type Thread struct {
	Kind      Kind
	Owner     string
	Repo      string
	Number    int
	Title     string
	State     string // "open" / "closed"
	Author    User
	CreatedAt time.Time
	Body      string
	URL       string

	// Reactions 是主楼的 reaction 统计，仅在 --reactions 开启时渲染。
	Reactions Reactions

	// Comments 是全部普通评论，按创建时间升序（spec FR-CONTENT-2）。
	Comments []Comment

	// Reviews 仅在 Kind 为 KindPullRequest 时有值：PR 的 Review 总评，
	// 单独成节渲染（spec FR-CONTENT-3）。其余类型为 nil。
	Reviews []Review

	// AnsweredCommentID 仅在 Kind 为 KindDiscussion 时可能有值：
	// 被采纳答案对应的评论 ID（spec FR-CONTENT-4）。空字符串表示未采纳。
	AnsweredCommentID string
}

// Comment 表示一条普通评论。
type Comment struct {
	ID        string
	Author    User
	CreatedAt time.Time
	Body      string
	Reactions Reactions
}

// Review 表示 PR 的一条 Review 总评（不含行内代码评论）。
type Review struct {
	Author    User
	CreatedAt time.Time
	Body      string
	State     ReviewState
}

// ReviewState 是一条 Review 的结论状态。
type ReviewState string

const (
	ReviewApproved         ReviewState = "approved"
	ReviewChangesRequested ReviewState = "changes_requested"
	ReviewCommented        ReviewState = "commented"
)

// User 表示一个 GitHub 用户。拆成结构体而非裸字符串，便于 --link-users
// 直接渲染主页链接（spec AC-15），无需在渲染层硬拼 URL。
type User struct {
	Login string // 例如 "octocat"
	URL   string // 例如 "https://github.com/octocat"
}

// Reactions 是 emoji reaction 的计数，仅在 --reactions 开启时渲染。
// 枚举 GitHub 全部 8 种 reaction；converter 只渲染计数大于 0 的项。
type Reactions struct {
	ThumbsUp   int // 👍
	ThumbsDown int // 👎
	Laugh      int // 😄
	Hooray     int // 🎉
	Confused   int // 😕
	Heart      int // ❤️
	Rocket     int // 🚀
	Eyes       int // 👀
}

// Total 返回所有 reaction 的总数，便于 converter 判断是否需要渲染 reaction 行。
func (r Reactions) Total() int {
	return r.ThumbsUp + r.ThumbsDown + r.Laugh + r.Hooray +
		r.Confused + r.Heart + r.Rocket + r.Eyes
}
