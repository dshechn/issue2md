// Package github 负责通过 GitHub GraphQL v4 API 抓取 Issue / PR / Discussion，
// 并把响应翻译为 model.Thread。它是唯一接触 githubv4 的包；GraphQL 细节不外泄
// （见 specs/001-core-functionality/plan.md §3.1、§5.1）。
package github

import (
	"context"
	"fmt"
	"net/http"

	"github.com/shurcooL/githubv4"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// Fetcher 是「数据获取」的抽象边界（spec NFR-ARCH-1）。
// cli 依赖此接口；converter 不依赖它。测试可注入实现了该接口的替身。
type Fetcher interface {
	Fetch(ctx context.Context, ref model.Ref) (*model.Thread, error)
}

// Client 是基于 GitHub GraphQL v4（githubv4）的 Fetcher 实现。
type Client struct {
	gql *githubv4.Client // 内部细节，不外泄
}

// 编译期断言：*Client 必须满足 Fetcher 接口。
var _ Fetcher = (*Client)(nil)

// NewClient 构造一个 Client。
//
// httpClient 应已携带（或未携带）认证 token：
//   - 在 cli 层用 golang.org/x/oauth2 包装一个带 Bearer token 的 client（spec FR-AUTH-2）；
//   - token 为空时传入 http.DefaultClient，发起匿名请求（限流 60/h）。
//
// 依赖通过参数显式注入（宪法 3.2）。
func NewClient(httpClient *http.Client) *Client {
	return &Client{gql: githubv4.NewClient(httpClient)}
}

// Fetch 根据 ref.Kind 选择对应的 GraphQL query，抓取资源并翻译为 *model.Thread。
// 内部处理评论分页，确保抓取全部评论（spec FR-FETCH-2）。
// 错误用 fmt.Errorf("...: %w") 包装（宪法 3.1）；GraphQL/限流错误透传（FR-AUTH-3）。
func (c *Client) Fetch(ctx context.Context, ref model.Ref) (*model.Thread, error) {
	switch ref.Kind {
	case model.KindIssue:
		return c.fetchIssue(ctx, ref)
	case model.KindPullRequest:
		return c.fetchPullRequest(ctx, ref)
	case model.KindDiscussion:
		return c.fetchDiscussion(ctx, ref)
	default:
		return nil, fmt.Errorf("不支持的资源类型: %q", ref.Kind)
	}
}

// cursorParam 把分页游标转为查询变量值：首页传 nil（GraphQL null），
// 后续页传 *githubv4.String。
func cursorParam(cursor string) *githubv4.String {
	if cursor == "" {
		return nil
	}
	s := githubv4.String(cursor)
	return &s
}

func (c *Client) fetchIssue(ctx context.Context, ref model.Ref) (*model.Thread, error) {
	var first issueQuery
	if err := c.gql.Query(ctx, &first, baseVariables(ref.Owner, ref.Repo, ref.Number, nil)); err != nil {
		return nil, fmt.Errorf("查询 issue %s/%s#%d 失败: %w", ref.Owner, ref.Repo, ref.Number, err)
	}
	thread := issueToThread(&first, ref)

	page := first.Repository.Issue.Comments.PageInfo
	for bool(page.HasNextPage) {
		var next issueQuery
		vars := baseVariables(ref.Owner, ref.Repo, ref.Number, cursorParam(string(page.EndCursor)))
		if err := c.gql.Query(ctx, &next, vars); err != nil {
			return nil, fmt.Errorf("分页查询 issue %s/%s#%d 评论失败: %w", ref.Owner, ref.Repo, ref.Number, err)
		}
		thread.Comments = append(thread.Comments, convComments(next.Repository.Issue.Comments.Nodes)...)
		page = next.Repository.Issue.Comments.PageInfo
	}
	return thread, nil
}

func (c *Client) fetchPullRequest(ctx context.Context, ref model.Ref) (*model.Thread, error) {
	var first pullRequestQuery
	if err := c.gql.Query(ctx, &first, baseVariables(ref.Owner, ref.Repo, ref.Number, nil)); err != nil {
		return nil, fmt.Errorf("查询 pull request %s/%s#%d 失败: %w", ref.Owner, ref.Repo, ref.Number, err)
	}
	thread := pullRequestToThread(&first, ref)

	page := first.Repository.PullRequest.Comments.PageInfo
	for bool(page.HasNextPage) {
		var next pullRequestQuery
		vars := baseVariables(ref.Owner, ref.Repo, ref.Number, cursorParam(string(page.EndCursor)))
		if err := c.gql.Query(ctx, &next, vars); err != nil {
			return nil, fmt.Errorf("分页查询 pull request %s/%s#%d 评论失败: %w", ref.Owner, ref.Repo, ref.Number, err)
		}
		thread.Comments = append(thread.Comments, convComments(next.Repository.PullRequest.Comments.Nodes)...)
		page = next.Repository.PullRequest.Comments.PageInfo
	}
	return thread, nil
}

func (c *Client) fetchDiscussion(ctx context.Context, ref model.Ref) (*model.Thread, error) {
	var first discussionQuery
	if err := c.gql.Query(ctx, &first, baseVariables(ref.Owner, ref.Repo, ref.Number, nil)); err != nil {
		return nil, fmt.Errorf("查询 discussion %s/%s#%d 失败: %w", ref.Owner, ref.Repo, ref.Number, err)
	}
	thread := discussionToThread(&first, ref)

	page := first.Repository.Discussion.Comments.PageInfo
	for bool(page.HasNextPage) {
		var next discussionQuery
		vars := baseVariables(ref.Owner, ref.Repo, ref.Number, cursorParam(string(page.EndCursor)))
		if err := c.gql.Query(ctx, &next, vars); err != nil {
			return nil, fmt.Errorf("分页查询 discussion %s/%s#%d 评论失败: %w", ref.Owner, ref.Repo, ref.Number, err)
		}
		thread.Comments = append(thread.Comments, convComments(next.Repository.Discussion.Comments.Nodes)...)
		page = next.Repository.Discussion.Comments.PageInfo
	}
	return thread, nil
}
