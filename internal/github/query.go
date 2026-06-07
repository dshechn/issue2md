package github

import "github.com/shurcooL/githubv4"

// 本文件定义三种资源类型的 GraphQL 查询结构体，以及它们共享的片段。
//
// githubv4 的约定：结构体字段映射 GraphQL 字段（首字母大写→小写），
// 带参数的字段用 `graphql:"name(arg:$var)"` tag 指定。
// 评论统一以 first:100 + after:$commentsCursor 分页，由 Client.Fetch 循环翻页。

const commentsPageSize = 100

// actor 对应 GraphQL 的 Actor（author 字段）。可能为 null（如已删除用户）。
type actor struct {
	Login githubv4.String
	URL   githubv4.URI
}

// pageInfo 是连接分页的游标信息。
type pageInfo struct {
	EndCursor   githubv4.String
	HasNextPage githubv4.Boolean
}

// reactionGroup 是一种 reaction 的分组统计。
type reactionGroup struct {
	Content  githubv4.ReactionContent
	Reactors struct{ TotalCount githubv4.Int }
}

// commentNode 是一条普通评论（IssueComment / DiscussionComment 字段一致部分）。
type commentNode struct {
	ID             githubv4.ID
	Body           githubv4.String
	CreatedAt      githubv4.DateTime
	Author         actor
	ReactionGroups []reactionGroup
}

// commentConnection 是评论连接，含分页信息。
type commentConnection struct {
	Nodes    []commentNode
	PageInfo pageInfo
}

// --- Issue ---

type issueQuery struct {
	Repository struct {
		Issue struct {
			Number         githubv4.Int
			Title          githubv4.String
			Body           githubv4.String
			State          githubv4.String // OPEN / CLOSED
			CreatedAt      githubv4.DateTime
			URL            githubv4.URI
			Author         actor
			ReactionGroups []reactionGroup
			Comments       commentConnection `graphql:"comments(first:$commentsFirst,after:$commentsCursor)"`
		} `graphql:"issue(number:$number)"`
	} `graphql:"repository(owner:$owner,name:$name)"`
}

// --- Pull Request ---

// reviewNode 是 PR 的一条 Review 总评。
type reviewNode struct {
	Body      githubv4.String
	State     githubv4.PullRequestReviewState
	CreatedAt githubv4.DateTime
	Author    actor
}

type pullRequestQuery struct {
	Repository struct {
		PullRequest struct {
			Number         githubv4.Int
			Title          githubv4.String
			Body           githubv4.String
			State          githubv4.String // OPEN / CLOSED / MERGED
			CreatedAt      githubv4.DateTime
			URL            githubv4.URI
			Author         actor
			ReactionGroups []reactionGroup
			// Review 总评。spec FR-CONTENT-3：只取总评，不取行内评论；
			// 通常总评数有限，单页 first:100 足够（不分页）。
			Reviews struct {
				Nodes []reviewNode
			} `graphql:"reviews(first:100)"`
			Comments commentConnection `graphql:"comments(first:$commentsFirst,after:$commentsCursor)"`
		} `graphql:"pullRequest(number:$number)"`
	} `graphql:"repository(owner:$owner,name:$name)"`
}

// --- Discussion ---

type discussionQuery struct {
	Repository struct {
		Discussion struct {
			Number         githubv4.Int
			Title          githubv4.String
			Body           githubv4.String
			CreatedAt      githubv4.DateTime
			URL            githubv4.URI
			Author         actor
			ReactionGroups []reactionGroup
			// 被采纳答案；未采纳时为 null（Answer.ID 为空）。spec FR-CONTENT-4。
			Answer struct {
				ID githubv4.ID
			}
			Comments commentConnection `graphql:"comments(first:$commentsFirst,after:$commentsCursor)"`
		} `graphql:"discussion(number:$number)"`
	} `graphql:"repository(owner:$owner,name:$name)"`
}

// baseVariables 构造三种 query 共用的查询变量。cursor 为评论分页游标，
// 首页传入空字符串对应的 (*githubv4.String)(nil)（即 GraphQL 的 null）。
func baseVariables(owner, name string, number int, cursor *githubv4.String) map[string]interface{} {
	return map[string]interface{}{
		"owner":          githubv4.String(owner),
		"name":           githubv4.String(name),
		"number":         githubv4.Int(number),
		"commentsFirst":  githubv4.Int(commentsPageSize),
		"commentsCursor": cursor,
	}
}
