# Plan 001: 核心功能技术实现方案

- **状态**: Approved
- **角色**: 首席架构师
- **日期**: 2026-06-07
- **依据**: [`spec.md`](./spec.md) · [`api-sketch.md`](./api-sketch.md) · [`constitution.md`](../../constitution.md)
- **模块路径**: `git.n.xiaomi.com/dshechn/issue2md`

> 模板说明：`.claude/templates/plan-template.md` 不存在，故采用本自定义结构：
> 技术上下文 → 合宪性审查 → 项目结构 → 数据结构 → 接口设计 → 关键决策 → 风险 → 实施路线。

---

## 1. 技术上下文 (Technical Context)

| 维度 | 选型 | 备注 |
|---|---|---|
| 语言 | Go `1.25` | 见 `go.mod` |
| Web 框架 | 标准库 `net/http` | 不引入 Gin/Echo（宪法 1.2）。本期仅骨架，不实现 |
| GitHub API | GraphQL v4 | 一次请求拉取 主楼+评论+reactions（spec FR-FETCH-1） |
| GraphQL 客户端 | **`shurcooL/githubv4`** | ⚠️ 见 §6.1 决策：`google/go-github` 不支持 GraphQL |
| Markdown 输出 | **纯标准库**（`strings.Builder` / `text/template`） | 不引入第三方（宪法 1.2 / 1.3） |
| 数据存储 | **无** | 全部经 API 实时获取，初期无数据库 |
| 测试 | 标准库 `testing` + testdata fixtures | 表格驱动（宪法 2.2） |

### 1.1 依赖清单（拟）

```
git.n.xiaomi.com/dshechn/issue2md
├── github.com/shurcooL/githubv4         // GraphQL 查询构建与执行
├── golang.org/x/oauth2                  // 携带 GITHUB_TOKEN 的 http.Client（githubv4 推荐搭配）
└── （其余全部标准库）
```

> 除以上两个直接依赖外，**不引入任何第三方库**。`oauth2` 仅用于构造带 Bearer token 的 `*http.Client`；
> 若希望连 `oauth2` 也省去，可手写一个注入 `Authorization` 头的 `http.RoundTripper`（见 §6.2 备选）。

---

## 2. “合宪性”审查 (Constitutional Review)

逐条对照 `constitution.md`，确认本方案合规。

### 第一条 · 简单性原则

| 条款 | 审查结论 |
|---|---|
| **1.1 YAGNI** | ✅ 仅实现 spec §3 所列功能；Web、私有仓库、diff、图片下载等均列入 spec §8 Out of Scope，本期不写。 |
| **1.2 标准库优先** | ✅ Web 用 `net/http`；Markdown 渲染用 `strings.Builder`/`text/template`，零第三方。⚠️ 唯二例外是 `githubv4` 与 `oauth2`——GraphQL 协议与签名复杂，自行实现反而违背简单性；见 §6.1 论证。 |
| **1.3 反过度工程** | ✅ 领域模型为朴素 `struct`；仅在「数据获取」这一真正需要替换实现的边界设 `Fetcher` 接口，转换层是纯函数，不做无谓抽象。 |

### 第二条 · 测试先行铁律（不可协商）

| 条款 | 审查结论 |
|---|---|
| **2.1 TDD 循环** | ✅ §8 实施路线明确「每个包先写失败测试」，按 Red-Green-Refactor 推进。 |
| **2.2 表格驱动** | ✅ `parser`（AC-1~8）、`converter`（AC-9~17）均为表格驱动测试。 |
| **2.3 拒绝 Mocks** | ✅ 核心策略 = **切纯逻辑 + 喂真实数据**而非 mock：`converter` 输入是真实 GraphQL 响应转换出的 `model.Thread`（来自 testdata fixture 快照）；`github` 网络层用真实 API 的集成测试，可经 build tag / 环境变量在 CI 跳过（spec NFR-TEST-2）。`Fetcher` 接口的存在是为了解耦与未来 Web 复用，**不是**为了塞 mock。 |

### 第三条 · 明确性原则

| 条款 | 审查结论 |
|---|---|
| **3.1 错误处理** | ✅ 所有跨边界错误用 `fmt.Errorf("...: %w", err)` 包装；CLI 顶层统一输出 stderr + 非零退出码（spec NFR-ERR）；限流错误透传（FR-AUTH-3）。 |
| **3.2 无全局变量** | ✅ `Config`、`*http.Client`、`token`、`Options` 全部经构造函数/参数显式注入；`converter.Convert` 为纯函数，无包级可变状态。 |

### 治理

✅ 本方案未与宪法冲突；唯一“例外”（引入 `githubv4`/`oauth2`）已在 §6.1 论证其符合宪法精神（整体复杂度最低）。

---

## 3. 项目结构细化 (Package Responsibilities & Dependencies)

```
cmd/
  issue2md/          main：解析 flags → 组装 Config → 调 cli.Run；极薄，无业务逻辑
  issue2mdweb/       main：本期仅占位骨架（spec US-W1，不实现）
internal/
  model/             领域模型 + Ref。叶子包，零 internal 依赖、零网络依赖
  parser/            URL → model.Ref；纯逻辑（FR-URL-*）
  github/            model.Ref → *model.Thread；封装 githubv4，实现 Fetcher
  converter/         *model.Thread + Options → Markdown string；纯函数，只依赖 model
  config/            读取 GITHUB_TOKEN（env）+ flags，封装为 Config
  cli/               编排：parser → github → converter → 写出 stdout/文件
web/
  templates/ static/ 占位（future）
```

### 3.1 依赖方向（单向，无环）

```
        cmd/issue2md
             │
             ▼
            cli ─────────────┐
          ╱ │ │ ╲            │
         ▼  ▼ ▼  ▼           ▼
   parser  │ │  converter  config
        ╲  │ │   ╱
         ▼ ▼ ▼  ▼
          model            (model 不依赖任何其他 internal 包)
          ▲
          │
       github  (github 依赖 model + githubv4；不被 parser/converter 依赖)
```

**强约束**（CI 可用 `go list -deps` 校验）：
- `model` 不 import 任何其他 `internal/*`，不 import `githubv4`。
- `converter` **只** import `model`，**绝不** import `github`。→ 保证纯逻辑可 fixture 测试 + Web 复用。
- `parser` 只 import `model`。
- `github` 是唯一接触 `githubv4` 的包；GraphQL 类型不外泄。
- `cli` 是唯一编排者。

---

## 4. 核心数据结构 (Core Data Structures)

定义于 `internal/model`，API 无关。覆盖 spec 全部字段。

```go
package model

import "time"

type Kind string

const (
	KindIssue       Kind = "issue"
	KindPullRequest Kind = "pull_request"
	KindDiscussion  Kind = "discussion"
)

// Ref 由 parser 产出、被 github.Fetcher 消费。置于 model 以解耦 parser/github。
type Ref struct {
	Kind   Kind
	Owner  string
	Repo   string
	Number int
}

// Thread 统一表示一个 Issue / PR / Discussion（含主楼与全部讨论）。
type Thread struct {
	Kind      Kind
	Owner     string
	Repo      string
	Number    int
	Title     string
	State     string    // "open" / "closed"
	Author    User
	CreatedAt time.Time
	Body      string
	URL       string

	Reactions Reactions  // 主楼 reactions（spec FR-CONTENT，--reactions 时渲染）
	Comments  []Comment  // 全部普通评论，时间升序（FR-CONTENT-2）

	Reviews []Review      // 仅 PR：Review 总评，单独成节（FR-CONTENT-3）；其余类型为 nil

	AnsweredCommentID string // 仅 Discussion：被采纳答案的评论 ID（FR-CONTENT-4）；空=未采纳
}

type Comment struct {
	ID        string
	Author    User
	CreatedAt time.Time
	Body      string
	Reactions Reactions
}

type Review struct {
	Author    User
	CreatedAt time.Time
	Body      string
	State     ReviewState
}

type ReviewState string

const (
	ReviewApproved         ReviewState = "approved"
	ReviewChangesRequested ReviewState = "changes_requested"
	ReviewCommented        ReviewState = "commented"
)

// User 拆成结构体，便于 --link-users 渲染主页链接（Login 是 @handle）。
type User struct {
	Login string // 例如 "octocat"
	URL   string // 例如 "https://github.com/octocat"
}

// Reactions emoji 统计（仅 --reactions 时渲染）。
type Reactions struct {
	ThumbsUp  int // 👍
	ThumbsDown int // 👎
	Laugh     int // 😄
	Hooray    int // 🎉
	Confused  int // 😕
	Heart     int // ❤️
	Rocket    int // 🚀
	Eyes      int // 👀
}

// Total 便于 converter 判断「是否有任何 reaction，需否渲染」。
func (r Reactions) Total() int
```

> 设计说明：
> - `Author` 用 `User` 结构（含 `Login`+`URL`）而非裸 string —— 直接服务 `--link-users`（AC-15），避免在渲染层硬拼 URL。
> - `Reactions` 枚举 GitHub 全部 8 种 reaction；`converter` 只渲染计数 > 0 的项。
> - 不含 diff/commits/行内评论/事件 字段（spec §8 明确排除）。

---

## 5. 接口设计 (Key Interfaces)

### 5.1 `internal/github` — Fetcher 边界

```go
package github

import (
	"context"
	"net/http"

	"git.n.xiaomi.com/dshechn/issue2md/internal/model"
)

// Fetcher 是「数据获取」的抽象边界（spec NFR-ARCH-1）。
// cli 依赖此接口；converter 不依赖它。
type Fetcher interface {
	Fetch(ctx context.Context, ref model.Ref) (*model.Thread, error)
}

// Client 是基于 GitHub GraphQL v4（githubv4）的 Fetcher 实现。
type Client struct {
	gql *githubv4.Client // 内部细节，不外泄
}

// NewClient 构造 Client。httpClient 已携带（或未携带）token（spec FR-AUTH-2）。
// 依赖显式注入（宪法 3.2）。
func NewClient(httpClient *http.Client) *Client

// Fetch 根据 ref.Kind 选择对应 GraphQL query，处理评论分页（FR-FETCH-2），
// 翻译为 *model.Thread。错误用 %w 包装（宪法 3.1）；限流错误透传（FR-AUTH-3）。
func (c *Client) Fetch(ctx context.Context, ref model.Ref) (*model.Thread, error)
```

> 编译期断言：`var _ Fetcher = (*Client)(nil)`。

### 5.2 `internal/converter` — 纯转换函数

```go
package converter

import "git.n.xiaomi.com/dshechn/issue2md/internal/model"

type Options struct {
	Reactions bool // --reactions
	LinkUsers bool // --link-users
}

// Convert 将 Thread 渲染为含 YAML frontmatter 的完整 GFM 文档。
// 纯函数：无 I/O、无网络、无全局状态（宪法 3.2）；可用 fixture 表格驱动测试（NFR-TEST-1）。
func Convert(t *model.Thread, opts Options) (string, error)
```

### 5.3 `internal/parser`

```go
package parser

import "git.n.xiaomi.com/dshechn/issue2md/internal/model"

// Parse 解析 GitHub URL → model.Ref（FR-URL-1/2/3）。
// 忽略锚点/查询参数；非 github.com / 缺编号 / 非法 URL → error。
func Parse(rawURL string) (model.Ref, error)
```

### 5.4 `internal/config` & `internal/cli`

```go
package config

type Config struct {
	Token     string // 来自 GITHUB_TOKEN（可空）
	Output    string // -o（空=stdout）
	Reactions bool
	LinkUsers bool
}

// Load 从环境变量 + 已解析 flags 组装 Config（无全局变量，宪法 3.2）。
func Load(flags Flags) (Config, error)
```

```go
package cli

// Run 编排入口：构造 Fetcher → parser.Parse → Fetch → converter.Convert → 写出。
// 顶层捕获所有 error，输出 stderr 并返回非零退出码（NFR-ERR）。
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int
```

> `Run` 返回退出码而非直接 `os.Exit`，便于 `cli` 包本身可测（AC-18~22 端到端冒烟）。
> `cmd/issue2md/main.go` 仅 `os.Exit(cli.Run(...))`。

---

## 6. 关键技术决策 (Key Decisions)

### 6.1 ⚠️ GraphQL 客户端：`google/go-github` 无法满足，改用 `shurcooL/githubv4`

**冲突**：技术栈约束写明「使用 `google/go-github` 库，结合 GraphQL API v4」。但 **`google/go-github` 是 GitHub REST v3 的客户端，不提供 GraphQL v4 查询能力**。二者无法直接结合。

**方案**：GraphQL v4 的事实标准 Go 客户端是 **`shurcooL/githubv4`**（基于 `shurcooL/graphql`），这也是 GitHub 文档与社区的通行选择。本方案据此选用 `githubv4`。

**对宪法的符合性**：GraphQL 的请求构造、变量绑定、响应解码若手写，复杂度远超引入一个聚焦的小库，反而违背简单性原则（1.3 反过度工程）。故此例外符合宪法精神。

**决议（已定）**：采用 `shurcooL/githubv4`。备选路径 B（REST + go-github）因牺牲 Discussion 支持质量、增加请求次数而否决。

### 6.2 Token 注入方式

**决议（已定）**：用 `golang.org/x/oauth2` 构造 `*http.Client`，token 为空时退化为默认 client（匿名，FR-AUTH-2）。与 githubv4 文档一致，最省心。
（备选「手写 `http.RoundTripper` 注入 `Authorization: bearer` 头、零额外依赖」已否决。）

### 6.3 Markdown 渲染：`strings.Builder` 为主

逐节拼接（frontmatter → header → answer → reviews → comments），用 `strings.Builder` 保证零第三方且可控。YAML frontmatter 手写转义（标题需引号包裹并转义内部引号）。不引入 yaml 库（宪法 1.2）。

### 6.4 答案「双呈现」

Discussion 采纳答案：顶部用 `> [!IMPORTANT]` 高亮，同时该评论在 `## 评论` 时间线中原位保留（spec §6.3 已确认）。`converter` 通过 `Thread.AnsweredCommentID` 匹配。

---

## 7. 风险与备选 (Risks & Alternatives)

| 风险 | 影响 | 对策 |
|---|---|---|
| **go-github 与 GraphQL 不兼容** | 阻断 | §6.1 改用 `githubv4`（需你确认）。备选路径 B：REST + go-github，但 Discussion 支持差、请求数多，不推荐。 |
| 匿名限流 60/h | 测试/使用易撞墙 | FR-AUTH-2 支持 token；集成测试用 token 且可跳过（NFR-TEST-2）。 |
| GraphQL schema 漂移 | 解析失败 | fixture 快照测试隔离转换逻辑；网络层错误显式 `%w` 包装上抛。 |
| 评论分页遗漏 | 内容截断（违 FR-FETCH-2） | 专门的分页循环 + AC-10 覆盖。 |

---

## 8. 实施路线 (Implementation Roadmap · TDD)

每步严格 Red→Green→Refactor，先写失败测试（宪法 2.1）。

| 步 | 包 | 测试先行（AC） | 产物 |
|---|---|---|---|
| 0 | `go.mod` | — | 添加 `githubv4`/`oauth2` 依赖 |
| 1 | `model` | （随用例成形） | 领域模型 + `Reactions.Total()` |
| 2 | `parser` | AC-1~8 表格驱动 | `Parse` |
| 3 | `converter` | AC-9~17 表格驱动 + fixtures | `Convert` 及内部 render helpers |
| 4 | `github` | AC-20~22 集成测试（可跳过） | `Client`/`Fetch` + GraphQL queries |
| 5 | `config`+`cli` | AC-18~19、端到端冒烟 | `Load`/`Run` |
| 6 | `cmd/issue2md` | 手动冒烟 | 极薄 main |
| 7 | `Makefile` | — | `make test` / `make build` / `make web` |

> 与 spec NFR-TEST 一致：步 3 是 fixture 驱动的纯逻辑测试（不 mock）；步 4 是真实 API 集成测试（可跳过）。

---

## 9. 已定决议 (Resolved Decisions)

1. **§6.1 GraphQL 客户端**：采用 `shurcooL/githubv4`（REST 备选路径 B 已否决）。
2. **§6.2 Token 注入**：采用 `golang.org/x/oauth2`（手写 RoundTripper 备选已否决）。
