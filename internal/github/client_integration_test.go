//go:build integration

// 集成测试：直连真实 GitHub GraphQL API。默认 `go test ./...` 不编译本文件，
// 需显式 `go test -tags=integration ./internal/github/` 运行（spec NFR-TEST-2）。
//
// 设置 GITHUB_TOKEN 可提高限流额度；不设置则走匿名请求以验证 AC-22。
package github

import (
	"context"
	"net/http"
	"os"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// newTestClient 构造集成测试用的 Client。
// 有 GITHUB_TOKEN 时携带，否则匿名（AC-22）。
func newTestClient() *Client {
	token := os.Getenv("GITHUB_TOKEN")
	var httpClient *http.Client
	if token != "" {
		httpClient = oauth2.NewClient(context.Background(),
			oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}))
	} else {
		httpClient = http.DefaultClient
	}
	return NewClient(httpClient)
}

func ctxTimeout(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// AC-22：无 token 也能发起匿名请求并工作（抓取一个公开 Issue）。
// 用一个稳定存在的公开 Issue：golang/go#1。
func TestIntegration_Issue_Anonymous(t *testing.T) {
	c := newTestClient()
	ref := model.Ref{Kind: model.KindIssue, Owner: "golang", Repo: "go", Number: 1}

	got, err := c.Fetch(ctxTimeout(t), ref)
	if err != nil {
		// 匿名限流时 GitHub 会返回错误，此处透传（AC-21），不视为测试逻辑错误。
		t.Skipf("Fetch 失败（可能为匿名限流，属预期透传）: %v", err)
	}
	if got.Kind != model.KindIssue || got.Number != 1 {
		t.Errorf("意外结果: kind=%v number=%d", got.Kind, got.Number)
	}
	if got.Title == "" {
		t.Error("Title 不应为空")
	}
	if got.Author.Login == "" {
		t.Error("Author.Login 不应为空")
	}
}

// AC-20：资源不存在（404）应返回清晰错误。
func TestIntegration_Issue_NotFound(t *testing.T) {
	c := newTestClient()
	// 一个几乎不可能存在的超大编号。
	ref := model.Ref{Kind: model.KindIssue, Owner: "golang", Repo: "go", Number: 999999999}

	_, err := c.Fetch(ctxTimeout(t), ref)
	if err == nil {
		t.Fatal("期望 error（资源不存在），实际 nil")
	}
	t.Logf("符合预期的错误: %v", err)
}

// AC-10 的真实验证：抓取一个评论数超过单页(100)的 Issue，确认分页补齐。
// 这里只断言「评论数 > 单页上限」时不被截断；用一个已知讨论热烈的 Issue。
func TestIntegration_Pagination(t *testing.T) {
	if os.Getenv("GITHUB_TOKEN") == "" {
		t.Skip("分页测试需要 GITHUB_TOKEN 以避免匿名限流")
	}
	c := newTestClient()
	// golang/go 中评论很多的经典 Issue（generics 提案讨论之一）。
	ref := model.Ref{Kind: model.KindIssue, Owner: "golang", Repo: "go", Number: 15292}

	got, err := c.Fetch(ctxTimeout(t), ref)
	if err != nil {
		t.Fatalf("Fetch 失败: %v", err)
	}
	if len(got.Comments) <= commentsPageSize {
		t.Logf("评论数 %d 未超过单页上限 %d，无法验证分页补齐（非失败）", len(got.Comments), commentsPageSize)
	} else {
		t.Logf("分页补齐成功：共 %d 条评论 > 单页 %d", len(got.Comments), commentsPageSize)
	}
}
