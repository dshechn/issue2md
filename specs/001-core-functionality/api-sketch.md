# API Sketch 001: 包结构与接口草图

> 本文件是 [`spec.md`](./spec.md) 的工程化伴随文档，描述包划分与核心包对外接口签名，
> 作为后续 TDD 开发的参考。**签名为草图，实现时可微调，但包边界与依赖方向不可破坏。**

---

## 1. 包结构 (Package Layout)

```
cmd/
  issue2md/          # CLI 入口 (main)：仅做 flag 解析 → 调 internal/cli
  issue2mdweb/       # Web 入口 (main)：本期不实现，留空骨架
internal/
  model/             # 领域模型 (Thread/Comment/Review...)，无第三方依赖
  parser/            # URL 解析与类型识别
  github/            # GitHub GraphQL 交互，产出 model
  converter/         # model → Markdown
  cli/               # CLI 编排：串起 parser → github → converter → output
  config/            # 配置 (token / flags) 的读取与封装
web/
  templates/         # Web 模板 (future)
  static/            # 静态资源 (future)
```

### 1.1 依赖方向 (Dependency Direction)

> 依据宪法「包内聚」与 spec NFR-ARCH-1（数据获取与转换解耦）。

```
            cmd/issue2md
                 │
                 ▼
              cli  ──────────────┐
             /  │  \             │
            ▼   ▼   ▼            ▼
       parser github converter  config
            \    │      /
             ▼   ▼     ▼
              model          (model 不依赖任何其他 internal 包)
```

**关键约束**：
- `model` 是**叶子包**，不 import 任何其他 internal 包，也不 import 任何 GitHub/HTTP 相关库。
- `parser`、`github`、`converter` 三者**互不依赖**，只共同依赖 `model`。`Ref` 定义在 `model` 中（见 §2），使依赖图保持单向、干净。
- `converter` **只依赖 `model`**，绝不 import `github`。这保证转换逻辑可被纯数据 fixture 测试（spec NFR-TEST-1），且未来 Web 可直接复用。
- `github` 负责把 API 响应翻译成 `model`；翻译细节不外泄。
- `cli` 是唯一的「编排者」，把各包串起来；不含业务逻辑。

---

## 2. `internal/model` — 领域模型

API 无关的纯数据结构。三种资源类型统一为 `Thread`。

```go
package model

import "time"

// Kind 资源类型。
type Kind string

const (
	KindIssue      Kind = "issue"
	KindPullRequest Kind = "pull_request"
	KindDiscussion Kind = "discussion"
)

// Thread 是一个 Issue/PR/Discussion 的统一领域模型。
type Thread struct {
	Kind      Kind
	Owner     string
	Repo      string
	Number    int
	Title     string
	State     string    // "open" / "closed"
	Author    string
	CreatedAt time.Time
	Body      string
	URL       string

	Reactions Reactions  // 主楼 reactions
	Comments  []Comment

	// PR 特有：Review 总评（不含行内评论）。非 PR 时为 nil。
	Reviews []Review

	// Discussion 特有：被采纳答案的评论 ID；空表示未采纳。
	AnsweredCommentID string
}

// Comment 普通评论。
type Comment struct {
	ID        string
	Author    string
	CreatedAt time.Time
	Body      string
	Reactions Reactions
}

// Review PR 的 Review 总评。
type Review struct {
	Author    string
	CreatedAt time.Time
	Body      string
	State     ReviewState
}

// ReviewState Review 的结论状态。
type ReviewState string

const (
	ReviewApproved         ReviewState = "approved"
	ReviewChangesRequested ReviewState = "changes_requested"
	ReviewCommented        ReviewState = "commented"
)

// Reactions emoji 统计（仅 --reactions 时使用）。
type Reactions struct {
	ThumbsUp int
	Hooray   int
	Heart    int
	Rocket   int
	// ... 其余按需补充
}

// Ref 标识一个待抓取的资源，由 parser 产出、被 github.Fetcher 消费。
// 放在 model 中以保持 parser 与 github 互不依赖（见 §1.1）。
type Ref struct {
	Kind   Kind
	Owner  string
	Repo   string
	Number int
}
```

---

## 3. `internal/github` — 数据获取

对外暴露一个 **Fetcher 接口**（解耦边界，spec NFR-ARCH-1）与一个基于 GraphQL 的实现。

```go
package github

import (
	"context"
	"net/http"

	"issue2md/internal/model"
)

// Fetcher 是数据获取的抽象边界。
// converter 不依赖它；cli 依赖它；测试可用 fixture 实现替换（但默认走真实 API）。
type Fetcher interface {
	Fetch(ctx context.Context, ref model.Ref) (*model.Thread, error)
}

// Client 是基于 GitHub GraphQL v4 的 Fetcher 实现。
type Client struct {
	httpClient *http.Client
	token      string // 可为空（匿名请求）
}

// NewClient 构造一个 Client。token 为空时发起匿名请求 (spec FR-AUTH-2)。
// 依赖通过参数显式注入 (宪法 3.2)。
func NewClient(httpClient *http.Client, token string) *Client

// Fetch 抓取单个资源，内部处理评论分页 (spec FR-FETCH-2)。
// 错误用 fmt.Errorf("...: %w") 包装 (宪法 3.1)；限流错误透传 (spec FR-AUTH-3)。
func (c *Client) Fetch(ctx context.Context, ref model.Ref) (*model.Thread, error)
```

> 实现备注：
> - 单条 GraphQL query 拉取 主楼 + 评论首页 + reactions + 作者；评论超页时翻页补齐。
> - PR 额外查询 `reviews`（仅总评，过滤掉行内 `comments`）。
> - Discussion 额外查询 `answer` 字段以填充 `AnsweredCommentID`。

---

## 4. `internal/converter` — 转换为 Markdown

纯函数式：输入 `model.Thread` + 选项，输出 Markdown 字符串。**只依赖 `model`**。

```go
package converter

import "issue2md/internal/model"

// Options 控制可选输出 (spec FR-CLI-3)。
type Options struct {
	Reactions bool // --reactions
	LinkUsers bool // --link-users
}

// Convert 将一个 Thread 转换为完整的 GFM 文档（含 YAML frontmatter）。
// 纯函数，无 I/O、无网络；可用 testdata fixture 做表格驱动测试 (spec NFR-TEST-1)。
func Convert(t *model.Thread, opts Options) (string, error)
```

> 实现备注（拆分为内部 helper，非对外 API）：
> - `renderFrontmatter` → spec §6.1 的 YAML 头。
> - `renderHeader` → H1 + 元信息 blockquote。
> - `renderReviews` → 仅 PR，`## Reviews` 节 (spec FR-CONTENT-3)。
> - `renderComments` → `## 评论 (N)` 节。
> - `renderAnswer` → Discussion 采纳答案高亮 (`> [!IMPORTANT]`)，顶部 + 时间线原位双呈现 (spec §6.3)。
> - `renderReactions` / `renderUser` → 受 Options 控制。

---

## 5. `internal/parser` — URL 解析（参考）

```go
package parser

import "issue2md/internal/model"

// Parse 解析 GitHub URL，识别类型并产出 Ref (spec FR-URL-1/2/3)。
// 忽略锚点与查询参数；非法 URL / 非 github.com / 缺编号 → 返回 error。
func Parse(rawURL string) (model.Ref, error)
```

> 注：`Ref` 定义在 `model` 包，使 `parser` 与 `github` 互不依赖（见 §1.1）。

---

## 6. `internal/config` 与 `internal/cli`（参考）

```go
// package config
// Config 封装运行所需配置，显式注入，无全局变量 (宪法 3.2)。
type Config struct {
	Token   string // 来自 GITHUB_TOKEN
	Output  string // -o
	Reactions bool
	LinkUsers bool
}

func Load(/* flags */) (Config, error) // 读 env + flags

// package cli
// Run 是 CLI 的编排入口：parser → github → converter → 写出。
func Run(ctx context.Context, args []string) error
```

---

## 7. 开发顺序建议 (TDD)

依宪法第二条，按「易测 → 难测」推进，每步先写失败测试：

1. **`parser`** (AC-1~8)：纯逻辑、零依赖，最适合开胃。
2. **`model`**：随 2、3 步自然成形。
3. **`converter`** (AC-9~17)：喂 testdata fixture，表格驱动，无网络。
4. **`github`** (AC-20~22)：真实 GraphQL，少量可跳过的集成测试 (NFR-TEST-2)。
5. **`config` + `cli`** (AC-18~19)：编排串联，端到端冒烟。
6. `cmd/issue2md`：极薄 main。
