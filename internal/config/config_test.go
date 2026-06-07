package config

import "testing"

func TestLoad(t *testing.T) {
	tests := []struct {
		name  string
		flags Flags
		env   map[string]string
		want  Config
	}{
		{
			name:  "无 token，默认 flags（匿名，AC-22）",
			flags: Flags{},
			env:   map[string]string{},
			want:  Config{Token: "", Output: "", Reactions: false, LinkUsers: false},
		},
		{
			name:  "有 token",
			flags: Flags{},
			env:   map[string]string{"GITHUB_TOKEN": "ghp_xxx"},
			want:  Config{Token: "ghp_xxx"},
		},
		{
			name:  "全 flag 开启 + 输出文件",
			flags: Flags{Output: "out.md", Reactions: true, LinkUsers: true},
			env:   map[string]string{"GITHUB_TOKEN": "t"},
			want:  Config{Token: "t", Output: "out.md", Reactions: true, LinkUsers: true},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			getenv := func(k string) string { return tt.env[k] }
			got, err := Load(tt.flags, getenv)
			if err != nil {
				t.Fatalf("Load() 意外错误: %v", err)
			}
			if got != tt.want {
				t.Errorf("Load() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestConfigHasToken(t *testing.T) {
	if (Config{Token: "x"}).HasToken() != true {
		t.Error("有 token 时 HasToken 应为 true")
	}
	if (Config{}).HasToken() != false {
		t.Error("无 token 时 HasToken 应为 false")
	}
}
