package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"git.n.xiaomi.com/dshechn/issue2md/internal/config"
	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// fakeFetcher 是实现了 github.Fetcher 接口的测试替身（接口替换，非 mock 框架，
// 遵循宪法 2.3）。
type fakeFetcher struct {
	thread *model.Thread
	err    error
}

func (f fakeFetcher) Fetch(_ context.Context, _ model.Ref) (*model.Thread, error) {
	return f.thread, f.err
}

func sampleThread() *model.Thread {
	return &model.Thread{
		Kind:      model.KindIssue,
		Owner:     "o",
		Repo:      "r",
		Number:    1,
		Title:     "示例",
		State:     "open",
		Author:    model.User{Login: "u", URL: "https://github.com/u"},
		CreatedAt: time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC),
		Body:      "正文",
		URL:       "https://github.com/o/r/issues/1",
	}
}

var fixedNow = time.Date(2026, 6, 7, 14, 0, 0, 0, time.UTC)

// AC-18：无 -o 时结果写入 stdout。
func TestRun_Stdout(t *testing.T) {
	var stdout strings.Builder
	cfg := config.Config{} // Output 为空 → stdout
	fetcher := fakeFetcher{thread: sampleThread()}

	err := run(context.Background(), cfg, "https://github.com/o/r/issues/1", fetcher, &stdout, fixedNow)
	if err != nil {
		t.Fatalf("run() 意外错误: %v", err)
	}
	out := stdout.String()
	if !strings.Contains(out, "# 示例") {
		t.Errorf("stdout 应含标题，实际:\n%s", out)
	}
	if !strings.Contains(out, "type: issue") {
		t.Errorf("stdout 应含 frontmatter，实际:\n%s", out)
	}
}

// AC-19：指定 -o 时写入文件，且 stdout 无内容。
func TestRun_OutputFile(t *testing.T) {
	dir := t.TempDir()
	outPath := filepath.Join(dir, "out.md")

	var stdout strings.Builder
	cfg := config.Config{Output: outPath}
	fetcher := fakeFetcher{thread: sampleThread()}

	err := run(context.Background(), cfg, "https://github.com/o/r/issues/1", fetcher, &stdout, fixedNow)
	if err != nil {
		t.Fatalf("run() 意外错误: %v", err)
	}

	if stdout.Len() != 0 {
		t.Errorf("写文件模式下 stdout 应为空，实际: %q", stdout.String())
	}

	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("读取输出文件失败: %v", err)
	}
	if !strings.Contains(string(data), "# 示例") {
		t.Errorf("输出文件应含标题，实际:\n%s", data)
	}
}

// URL 非法时 run 返回错误（错误链应可被 errors 检视）。
func TestRun_InvalidURL(t *testing.T) {
	var stdout strings.Builder
	err := run(context.Background(), config.Config{}, "not-a-url", fakeFetcher{thread: sampleThread()}, &stdout, fixedNow)
	if err == nil {
		t.Fatal("非法 URL 应返回错误")
	}
	if !strings.Contains(err.Error(), "解析 URL") {
		t.Errorf("错误信息应指明解析阶段，实际: %v", err)
	}
}

// 抓取失败时 run 透传错误（FR-AUTH-3 的错误链）。
func TestRun_FetchError(t *testing.T) {
	var stdout strings.Builder
	sentinel := errors.New("rate limit exceeded")
	err := run(context.Background(), config.Config{}, "https://github.com/o/r/issues/1",
		fakeFetcher{err: sentinel}, &stdout, fixedNow)
	if err == nil {
		t.Fatal("抓取失败应返回错误")
	}
	if !errors.Is(err, sentinel) {
		t.Errorf("错误应包装原始 fetch 错误（%%w），实际: %v", err)
	}
}

// parseArgs：缺少 URL、多余参数应报错；正常解析 flags。
func TestParseArgs(t *testing.T) {
	var stderr strings.Builder

	t.Run("正常", func(t *testing.T) {
		flags, url, err := parseArgs([]string{"--reactions", "-o", "x.md", "https://github.com/o/r/issues/1"}, &stderr)
		if err != nil {
			t.Fatalf("意外错误: %v", err)
		}
		if url != "https://github.com/o/r/issues/1" {
			t.Errorf("url = %q", url)
		}
		if !flags.Reactions || flags.Output != "x.md" {
			t.Errorf("flags = %+v", flags)
		}
	})

	t.Run("缺少 URL", func(t *testing.T) {
		_, _, err := parseArgs([]string{"--reactions"}, &stderr)
		if err == nil {
			t.Error("缺少 URL 应报错")
		}
	})

	t.Run("多余参数", func(t *testing.T) {
		_, _, err := parseArgs([]string{"url1", "url2"}, &stderr)
		if err == nil {
			t.Error("多余参数应报错")
		}
	})
}
