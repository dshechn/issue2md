package parser

import (
	"testing"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// TestParse 对齐 spec §7.1 的验收标准 AC-1~8。
func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		want    model.Ref
		wantErr bool
	}{
		{
			name: "AC-1 Issue",
			url:  "https://github.com/o/r/issues/123",
			want: model.Ref{Kind: model.KindIssue, Owner: "o", Repo: "r", Number: 123},
		},
		{
			name: "AC-2 Pull Request",
			url:  "https://github.com/o/r/pull/456",
			want: model.Ref{Kind: model.KindPullRequest, Owner: "o", Repo: "r", Number: 456},
		},
		{
			name: "AC-3 Discussion",
			url:  "https://github.com/o/r/discussions/789",
			want: model.Ref{Kind: model.KindDiscussion, Owner: "o", Repo: "r", Number: 789},
		},
		{
			name: "AC-4 忽略锚点",
			url:  "https://github.com/o/r/issues/123#issuecomment-1",
			want: model.Ref{Kind: model.KindIssue, Owner: "o", Repo: "r", Number: 123},
		},
		{
			name: "AC-5 忽略查询参数",
			url:  "https://github.com/o/r/pull/456?diff=split",
			want: model.Ref{Kind: model.KindPullRequest, Owner: "o", Repo: "r", Number: 456},
		},
		{
			name:    "AC-6 缺少编号(列表页)",
			url:     "https://github.com/o/r/issues",
			wantErr: true,
		},
		{
			name:    "AC-7 非 github.com 域名",
			url:     "https://gitlab.com/o/r/issues/1",
			wantErr: true,
		},
		{
			name:    "AC-8 非法 URL",
			url:     "not-a-url",
			wantErr: true,
		},
		// 以下为对边界的额外加固（仍属 FR-URL-3 的"无法匹配"范畴）。
		{
			name:    "编号非数字",
			url:     "https://github.com/o/r/issues/abc",
			wantErr: true,
		},
		{
			name:    "未知子路径类型",
			url:     "https://github.com/o/r/wiki/123",
			wantErr: true,
		},
		{
			name:    "缺少 owner/repo",
			url:     "https://github.com/issues/123",
			wantErr: true,
		},
		{
			name:    "空字符串",
			url:     "",
			wantErr: true,
		},
		{
			name: "http 协议也接受",
			url:  "http://github.com/o/r/issues/123",
			want: model.Ref{Kind: model.KindIssue, Owner: "o", Repo: "r", Number: 123},
		},
		{
			name: "尾部斜杠",
			url:  "https://github.com/o/r/issues/123/",
			want: model.Ref{Kind: model.KindIssue, Owner: "o", Repo: "r", Number: 123},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.url)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Parse(%q) 期望 error，实际 nil（got=%+v）", tt.url, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse(%q) 意外 error: %v", tt.url, err)
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %+v, want %+v", tt.url, got, tt.want)
			}
		})
	}
}
