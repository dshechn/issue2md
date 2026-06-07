// Package cli 是命令行的编排层：解析 flags，串起 parser → github → converter，
// 并把结果写到 stdout 或文件。它是唯一的编排者，自身不含转换/抓取的业务逻辑
// （见 specs/001-core-functionality/plan.md §3.1、§5.4）。
package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"golang.org/x/oauth2"

	"git.n.xiaomi.com/dshechn/issue2md/internal/config"
	"git.n.xiaomi.com/dshechn/issue2md/internal/converter"
	"git.n.xiaomi.com/dshechn/issue2md/internal/github"
	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
	"git.n.xiaomi.com/dshechn/issue2md/internal/parser"
)

const usage = `issue2md —— 将 GitHub Issue / PR / Discussion 转换为 Markdown

用法:
  issue2md [选项] <github-url>

选项:
  -o, --output <file>   输出到文件（默认输出到 stdout）
  --reactions           附带 reaction 统计
  --link-users          将 @用户名 渲染为指向 GitHub 主页的链接

环境变量:
  GITHUB_TOKEN          提供后可提高 API 限流额度（匿名为 60 次/小时）
`

// Run 是 CLI 的编排入口。它解析 args、构造真实的 github.Fetcher，
// 然后委托给 run 执行核心流程。返回进程退出码（0 成功，非 0 失败）。
//
// 返回退出码而非直接 os.Exit，使本函数可被端到端测试（spec AC-18/19）。
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	flags, url, err := parseArgs(args, stderr)
	if err != nil {
		// 解析错误（含 -h）已在 parseArgs 内写好提示。
		if err == flag.ErrHelp {
			return 0
		}
		fmt.Fprintln(stderr, "错误:", err)
		return 2
	}

	cfg, err := config.Load(flags, os.Getenv)
	if err != nil {
		fmt.Fprintln(stderr, "错误:", err)
		return 1
	}

	fetcher := github.NewClient(httpClient(ctx, cfg.Token))

	if err := run(ctx, cfg, url, fetcher, stdout, time.Now()); err != nil {
		fmt.Fprintln(stderr, "错误:", err)
		return 1
	}
	return 0
}

// run 执行核心流程：解析 URL → 抓取 → 转换 → 输出。
// fetcher 经参数注入，便于测试用替身替换（宪法 2.3：接口替换而非 mock 框架）。
// now 为生成时间，经参数注入以便测试复现。
func run(ctx context.Context, cfg config.Config, url string, fetcher github.Fetcher, stdout io.Writer, now time.Time) error {
	ref, err := parser.Parse(url)
	if err != nil {
		return fmt.Errorf("解析 URL 失败: %w", err)
	}

	thread, err := fetcher.Fetch(ctx, ref)
	if err != nil {
		return fmt.Errorf("抓取 %s 失败: %w", url, err)
	}

	// 本地化展示时间（spec FR-OUTPUT-4：本地时区）。转换层按时间自身时区
	// 格式化，故在此把抓取到的 UTC 时间统一转为本地时区。
	localizeTimes(thread)

	md, err := converter.Convert(thread, converter.Options{
		Reactions:   cfg.Reactions,
		LinkUsers:   cfg.LinkUsers,
		GeneratedAt: now,
	})
	if err != nil {
		return fmt.Errorf("转换为 Markdown 失败: %w", err)
	}

	return writeOutput(cfg.Output, md, stdout)
}

// parseArgs 解析命令行参数，返回 Flags、位置参数 URL。
func parseArgs(args []string, stderr io.Writer) (config.Flags, string, error) {
	fs := flag.NewFlagSet("issue2md", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { fmt.Fprint(stderr, usage) }

	var flags config.Flags
	fs.StringVar(&flags.Output, "o", "", "输出文件路径（默认 stdout）")
	fs.StringVar(&flags.Output, "output", "", "输出文件路径（默认 stdout）")
	fs.BoolVar(&flags.Reactions, "reactions", false, "附带 reaction 统计")
	fs.BoolVar(&flags.LinkUsers, "link-users", false, "用户名渲染为主页链接")

	if err := fs.Parse(args); err != nil {
		return config.Flags{}, "", err
	}

	rest := fs.Args()
	if len(rest) != 1 {
		fs.Usage()
		return config.Flags{}, "", fmt.Errorf("需要恰好一个 GitHub URL 参数，实际收到 %d 个", len(rest))
	}
	return flags, rest[0], nil
}

// httpClient 构造发往 GitHub 的 HTTP client。
// 有 token 时用 oauth2 携带 Bearer token；否则用默认 client（匿名，spec FR-AUTH-2）。
func httpClient(ctx context.Context, token string) *http.Client {
	if token == "" {
		return http.DefaultClient
	}
	return oauth2.NewClient(ctx, oauth2.StaticTokenSource(&oauth2.Token{AccessToken: token}))
}

// writeOutput 把 Markdown 写到文件（指定 -o）或 stdout。
func writeOutput(outPath, md string, stdout io.Writer) error {
	if outPath == "" {
		if _, err := io.WriteString(stdout, md); err != nil {
			return fmt.Errorf("写入 stdout 失败: %w", err)
		}
		return nil
	}
	if err := os.WriteFile(outPath, []byte(md), 0o644); err != nil {
		return fmt.Errorf("写入文件 %s 失败: %w", outPath, err)
	}
	return nil
}

// localizeTimes 把 Thread 内所有展示时间转换为本地时区（spec FR-OUTPUT-4）。
func localizeTimes(t *model.Thread) {
	t.CreatedAt = t.CreatedAt.Local()
	for i := range t.Comments {
		t.Comments[i].CreatedAt = t.Comments[i].CreatedAt.Local()
	}
	for i := range t.Reviews {
		t.Reviews[i].CreatedAt = t.Reviews[i].CreatedAt.Local()
	}
}
