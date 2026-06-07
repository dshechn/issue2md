// Package config 负责把命令行 flags 与环境变量组装成运行配置 Config。
// 不使用全局变量，所有输入显式传入（宪法 3.2）。
package config

// Flags 是从命令行解析出的原始选项（spec FR-CLI-3）。
type Flags struct {
	Output    string // -o：输出文件路径；空表示 stdout
	Reactions bool   // --reactions
	LinkUsers bool   // --link-users
}

// Config 是工具运行所需的完整配置。
type Config struct {
	Token     string // 来自 GITHUB_TOKEN 环境变量，可为空（匿名请求，spec FR-AUTH-2）
	Output    string
	Reactions bool
	LinkUsers bool
}

// HasToken 报告是否配置了 token。
func (c Config) HasToken() bool { return c.Token != "" }

// Load 把 flags 与环境变量组装为 Config。
//
// getenv 用于读取环境变量（通常传入 os.Getenv）；以参数注入而非直接调用
// os.Getenv，使 Load 可在测试中复现、不依赖进程全局环境（宪法 3.2）。
func Load(flags Flags, getenv func(string) string) (Config, error) {
	return Config{
		Token:     getenv("GITHUB_TOKEN"),
		Output:    flags.Output,
		Reactions: flags.Reactions,
		LinkUsers: flags.LinkUsers,
	}, nil
}
