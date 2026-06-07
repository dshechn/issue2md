package github

import (
	"fmt"
	"strings"

	"github.com/shurcooL/githubv4"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// 本文件把 GraphQL 查询结构体翻译为领域模型 model.Thread。
// 全部为纯函数，无 I/O，便于单元测试（spec NFR-TEST-1）。

// uriString 安全地把 githubv4.URI 转为字符串。零值 URI（内部 *url.URL 为 nil，
// 如已删除用户或缺失字段）直接调用 String() 会 panic，此处返回空串。
func uriString(u githubv4.URI) string {
	if u.URL == nil {
		return ""
	}
	return u.String()
}

// idString 把 githubv4.ID（底层 interface{}，JSON 中为 string）转为普通字符串。
func idString(id githubv4.ID) string {
	if id == nil {
		return ""
	}
	if s, ok := id.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", id)
}

// convActor 把 GraphQL Actor 翻译为 model.User。
//
// 当用户已被删除时，GraphQL 的 author 为 null，对应零值 actor：Login 为空、
// URL 内部 *url.URL 为 nil（此时直接调用 URI.String() 会 panic）。此处做防护。
func convActor(a actor) model.User {
	return model.User{
		Login: string(a.Login),
		URL:   uriString(a.URL),
	}
}

// convReactions 把 reactionGroups 列表翻译为 model.Reactions。
func convReactions(groups []reactionGroup) model.Reactions {
	var r model.Reactions
	for _, g := range groups {
		n := int(g.Reactors.TotalCount)
		switch g.Content {
		case githubv4.ReactionContentThumbsUp:
			r.ThumbsUp = n
		case githubv4.ReactionContentThumbsDown:
			r.ThumbsDown = n
		case githubv4.ReactionContentLaugh:
			r.Laugh = n
		case githubv4.ReactionContentHooray:
			r.Hooray = n
		case githubv4.ReactionContentConfused:
			r.Confused = n
		case githubv4.ReactionContentHeart:
			r.Heart = n
		case githubv4.ReactionContentRocket:
			r.Rocket = n
		case githubv4.ReactionContentEyes:
			r.Eyes = n
		}
	}
	return r
}

// convComments 把评论节点列表翻译为 model.Comment 切片。
func convComments(nodes []commentNode) []model.Comment {
	if len(nodes) == 0 {
		return nil
	}
	comments := make([]model.Comment, 0, len(nodes))
	for _, n := range nodes {
		comments = append(comments, model.Comment{
			ID:        idString(n.ID),
			Author:    convActor(n.Author),
			CreatedAt: n.CreatedAt.Time,
			Body:      string(n.Body),
			Reactions: convReactions(n.ReactionGroups),
		})
	}
	return comments
}

// normalizeState 把 GraphQL 的状态（OPEN/CLOSED/MERGED）归一化为 spec 约定的小写。
// MERGED 视为 closed（spec 仅区分 open/closed）。
func normalizeState(s string) string {
	switch strings.ToUpper(s) {
	case "OPEN":
		return "open"
	default:
		// CLOSED / MERGED 等均视为 closed。
		return "closed"
	}
}

// convReviews 把 PR 的 Review 节点翻译为 model.Review 切片。
// 只保留有实质内容的总评：Body 为空的纯 APPROVED（无评语）也保留，
// 因为「批准」本身是讨论的一部分（spec FR-CONTENT-3）。
func convReviews(nodes []reviewNode) []model.Review {
	if len(nodes) == 0 {
		return nil
	}
	reviews := make([]model.Review, 0, len(nodes))
	for _, n := range nodes {
		reviews = append(reviews, model.Review{
			Author:    convActor(n.Author),
			CreatedAt: n.CreatedAt.Time,
			Body:      string(n.Body),
			State:     convReviewState(n.State),
		})
	}
	return reviews
}

// convReviewState 把 GraphQL 的 PullRequestReviewState 翻译为 model.ReviewState。
func convReviewState(s githubv4.PullRequestReviewState) model.ReviewState {
	switch s {
	case githubv4.PullRequestReviewStateApproved:
		return model.ReviewApproved
	case githubv4.PullRequestReviewStateChangesRequested:
		return model.ReviewChangesRequested
	default:
		// COMMENTED / PENDING / DISMISSED 等归为 commented。
		return model.ReviewCommented
	}
}

// issueToThread 把 issueQuery 翻译为 *model.Thread。
func issueToThread(q *issueQuery, ref model.Ref) *model.Thread {
	is := q.Repository.Issue
	return &model.Thread{
		Kind:      model.KindIssue,
		Owner:     ref.Owner,
		Repo:      ref.Repo,
		Number:    int(is.Number),
		Title:     string(is.Title),
		State:     normalizeState(string(is.State)),
		Author:    convActor(is.Author),
		CreatedAt: is.CreatedAt.Time,
		Body:      string(is.Body),
		URL:       uriString(is.URL),
		Reactions: convReactions(is.ReactionGroups),
		Comments:  convComments(is.Comments.Nodes),
	}
}

// pullRequestToThread 把 pullRequestQuery 翻译为 *model.Thread。
func pullRequestToThread(q *pullRequestQuery, ref model.Ref) *model.Thread {
	pr := q.Repository.PullRequest
	return &model.Thread{
		Kind:      model.KindPullRequest,
		Owner:     ref.Owner,
		Repo:      ref.Repo,
		Number:    int(pr.Number),
		Title:     string(pr.Title),
		State:     normalizeState(string(pr.State)),
		Author:    convActor(pr.Author),
		CreatedAt: pr.CreatedAt.Time,
		Body:      string(pr.Body),
		URL:       uriString(pr.URL),
		Reactions: convReactions(pr.ReactionGroups),
		Reviews:   convReviews(pr.Reviews.Nodes),
		Comments:  convComments(pr.Comments.Nodes),
	}
}

// discussionToThread 把 discussionQuery 翻译为 *model.Thread。
// Discussion 无 open/closed 概念，统一记为 "open"（spec 示例约定）。
func discussionToThread(q *discussionQuery, ref model.Ref) *model.Thread {
	d := q.Repository.Discussion
	return &model.Thread{
		Kind:              model.KindDiscussion,
		Owner:             ref.Owner,
		Repo:              ref.Repo,
		Number:            int(d.Number),
		Title:             string(d.Title),
		State:             "open",
		Author:            convActor(d.Author),
		CreatedAt:         d.CreatedAt.Time,
		Body:              string(d.Body),
		URL:               uriString(d.URL),
		Reactions:         convReactions(d.ReactionGroups),
		Comments:          convComments(d.Comments.Nodes),
		AnsweredCommentID: idString(d.Answer.ID),
	}
}
