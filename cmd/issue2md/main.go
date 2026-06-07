// Command issue2md 将 GitHub Issue / PR / Discussion 转换为 Markdown。
//
// 本入口极薄：仅把进程参数转交给 cli.Run，并以其返回值作为退出码。
// 所有逻辑都在 internal/cli 中（便于测试与未来 Web 复用）。
package main

import (
	"context"
	"os"

	"git.n.xiaomi.com/dshechn/issue2md/internal/cli"
)

func main() {
	os.Exit(cli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}
