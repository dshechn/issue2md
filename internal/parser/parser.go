// Package parser 负责把 GitHub 的 Issue / PR / Discussion URL 解析为 model.Ref，
// 并据 URL 结构自动识别资源类型（spec FR-URL）。它只依赖 model 包。
package parser

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// segmentKinds 把 URL 路径中的类型段映射到 model.Kind。
var segmentKinds = map[string]model.Kind{
	"issues":      model.KindIssue,
	"pull":        model.KindPullRequest,
	"discussions": model.KindDiscussion,
}

// Parse 解析一个 GitHub URL，识别其类型并产出 model.Ref。
//
// 规则（spec FR-URL-1/2/3）：
//   - 路径形如 /<owner>/<repo>/<type>/<number>，type 段决定类型：
//     issues→Issue，pull→PR，discussions→Discussion；
//   - 忽略 URL 中的 #锚点 与 ?查询参数（由 url.Parse 自动剥离）；
//   - 非 github.com 域名、缺少编号的列表页、无法匹配的路径均返回 error。
func Parse(rawURL string) (model.Ref, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return model.Ref{}, fmt.Errorf("解析 URL %q 失败: %w", rawURL, err)
	}

	if u.Host != "github.com" {
		return model.Ref{}, fmt.Errorf("不支持的域名 %q：仅支持 github.com", u.Host)
	}

	// 切分路径，丢弃空段（可吸收首/尾斜杠，如 AC「尾部斜杠」）。
	var segs []string
	for _, s := range strings.Split(u.Path, "/") {
		if s != "" {
			segs = append(segs, s)
		}
	}

	// 期望恰为 4 段：owner / repo / type / number。
	if len(segs) != 4 {
		return model.Ref{}, fmt.Errorf("无法识别的 GitHub 资源路径 %q：期望形如 /owner/repo/{issues|pull|discussions}/number", u.Path)
	}

	owner, repo, typeSeg, numberSeg := segs[0], segs[1], segs[2], segs[3]

	kind, ok := segmentKinds[typeSeg]
	if !ok {
		return model.Ref{}, fmt.Errorf("未知的资源类型段 %q：仅支持 issues / pull / discussions", typeSeg)
	}

	number, err := strconv.Atoi(numberSeg)
	if err != nil {
		return model.Ref{}, fmt.Errorf("非法的资源编号 %q: %w", numberSeg, err)
	}
	if number <= 0 {
		return model.Ref{}, fmt.Errorf("非法的资源编号 %q：必须为正整数", numberSeg)
	}

	return model.Ref{
		Kind:   kind,
		Owner:  owner,
		Repo:   repo,
		Number: number,
	}, nil
}
