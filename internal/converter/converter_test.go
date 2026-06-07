package converter

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// tm 在固定时区构造时间，保证 golden 文件稳定可复现。
// 用 UTC 即可——converter 按时间自身携带的时区格式化（本地化转换在 CLI 层）。
func tm(y int, mo time.Month, d, h, mi int) time.Time {
	return time.Date(y, mo, d, h, mi, 0, 0, time.UTC)
}

var genAt = tm(2026, 6, 7, 14, 0)

// --- fixtures ---

func issueThread() *model.Thread {
	return &model.Thread{
		Kind:      model.KindIssue,
		Owner:     "owner",
		Repo:      "repo",
		Number:    123,
		Title:     "登录页在 Safari 下样式错乱",
		State:     "open",
		Author:    model.User{Login: "octocat", URL: "https://github.com/octocat"},
		CreatedAt: tm(2026, 1, 15, 9, 30),
		Body:      "在 Safari 16 下，登录按钮被遮挡了，截图如下：\n\n![bug screenshot](https://user-images.githubusercontent.com/xxx/yyy.png)",
		URL:       "https://github.com/owner/repo/issues/123",
		Reactions: model.Reactions{ThumbsUp: 12, Hooray: 3},
		Comments: []model.Comment{
			{
				ID:        "c1",
				Author:    model.User{Login: "alice", URL: "https://github.com/alice"},
				CreatedAt: tm(2026, 1, 16, 10, 5),
				Body:      "我也复现了，应该是 `flex` 兼容性问题。",
				Reactions: model.Reactions{ThumbsUp: 2},
			},
			{
				ID:        "c2",
				Author:    model.User{Login: "bob", URL: "https://github.com/bob"},
				CreatedAt: tm(2026, 1, 17, 11, 20),
				Body:      "已提交修复 PR，等 review。",
			},
		},
	}
}

func prThread() *model.Thread {
	return &model.Thread{
		Kind:      model.KindPullRequest,
		Owner:     "owner",
		Repo:      "repo",
		Number:    456,
		Title:     "修复 Safari 登录样式问题",
		State:     "closed",
		Author:    model.User{Login: "bob", URL: "https://github.com/bob"},
		CreatedAt: tm(2026, 1, 17, 12, 0),
		Body:      "修复了 #123 中描述的 flex 兼容性问题。",
		URL:       "https://github.com/owner/repo/pull/456",
		Reviews: []model.Review{
			{
				Author:    model.User{Login: "alice", URL: "https://github.com/alice"},
				CreatedAt: tm(2026, 1, 17, 15, 30),
				Body:      "改动看起来不错，逻辑清晰。",
				State:     model.ReviewApproved,
			},
			{
				Author:    model.User{Login: "carol", URL: "https://github.com/carol"},
				CreatedAt: tm(2026, 1, 17, 16, 10),
				Body:      "建议补一个回归测试。",
				State:     model.ReviewCommented,
			},
		},
		Comments: []model.Comment{
			{
				ID:        "c1",
				Author:    model.User{Login: "bob", URL: "https://github.com/bob"},
				CreatedAt: tm(2026, 1, 17, 17, 0),
				Body:      "已补测试，感谢 review！",
			},
		},
	}
}

func discussionThread() *model.Thread {
	return &model.Thread{
		Kind:              model.KindDiscussion,
		Owner:             "owner",
		Repo:              "repo",
		Number:            789,
		Title:             "如何配置 GITHUB_TOKEN？",
		State:             "open",
		Author:            model.User{Login: "newbie", URL: "https://github.com/newbie"},
		CreatedAt:         tm(2026, 2, 1, 8, 0),
		Body:              "请问怎么设置 token 来提高限流？",
		URL:               "https://github.com/owner/repo/discussions/789",
		AnsweredCommentID: "ans",
		Comments: []model.Comment{
			{
				ID:        "ans",
				Author:    model.User{Login: "maintainer", URL: "https://github.com/maintainer"},
				CreatedAt: tm(2026, 2, 1, 9, 15),
				Body:      "设置环境变量 `export GITHUB_TOKEN=ghp_xxx` 即可。",
			},
			{
				ID:        "c2",
				Author:    model.User{Login: "other", URL: "https://github.com/other"},
				CreatedAt: tm(2026, 2, 1, 10, 0),
				Body:      "补充：也可以写进 `.zshrc`。",
			},
		},
	}
}

// TestConvertGolden 逐字节对照 spec §6 的输出示例（AC-9~17）。
func TestConvertGolden(t *testing.T) {
	tests := []struct {
		name   string
		thread *model.Thread
		opts   Options
		golden string
	}{
		{
			name:   "AC-9/13/16/17 Issue + reactions",
			thread: issueThread(),
			opts:   Options{Reactions: true, GeneratedAt: genAt},
			golden: "issue.golden.md",
		},
		{
			name:   "AC-14/15 Issue + link-users + 无 reactions",
			thread: issueThread(),
			opts:   Options{LinkUsers: true, GeneratedAt: genAt},
			golden: "issue_linkusers.golden.md",
		},
		{
			name:   "AC-11 PR + Reviews 单独成节",
			thread: prThread(),
			opts:   Options{GeneratedAt: genAt},
			golden: "pr.golden.md",
		},
		{
			name:   "AC-12 Discussion + 采纳答案高亮",
			thread: discussionThread(),
			opts:   Options{GeneratedAt: genAt},
			golden: "discussion.golden.md",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Convert(tt.thread, tt.opts)
			if err != nil {
				t.Fatalf("Convert() 意外错误: %v", err)
			}
			wantBytes, err := os.ReadFile(filepath.Join("testdata", tt.golden))
			if err != nil {
				t.Fatalf("读取 golden %s 失败: %v", tt.golden, err)
			}
			want := string(wantBytes)
			if got != want {
				t.Errorf("Convert() 输出与 golden %s 不一致。\n--- got ---\n%s\n--- want ---\n%s", tt.golden, got, want)
			}
		})
	}
}
