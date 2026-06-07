// Command issue2mdweb 是 issue2md 的 Web 服务入口。
//
// 本期（spec 001）不实现，仅作为占位骨架，以保证 `make web` 可编译、
// 包结构完整。Web 形态列入未来用户故事 US-W1：将复用 internal/ 下的
// parser/github/converter，使用标准库 net/http（宪法 1.2）。
package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "issue2mdweb: Web 服务尚未实现（见 specs/001-core-functionality/spec.md §2.2 US-W1）")
	os.Exit(1)
}
