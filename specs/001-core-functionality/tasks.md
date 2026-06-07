# Tasks 001: 核心功能任务分解

- **依据**: [`spec.md`](./spec.md) · [`plan.md`](./plan.md) · [`constitution.md`](../../constitution.md)
- **模块路径**: `git.n.xiaomi.com/dshechn/issue2md`

## 约定 (Conventions)

- **TDD 强制（宪法第二条）**：每个有逻辑的包，**测试任务排在实现任务之前**。
  测试任务完成时应处于「Red」（编译通过、断言失败或因缺实现而失败）；实现任务使其转「Green」。
- **`[P]` = 可并行**：与同批次其他 `[P]` 任务无文件/依赖冲突，可同时执行。
- **粒度**：每个任务只创建/修改**一个主要文件**。
- **完成定义 (DoD)**：`make test` 通过（或该任务对应测试由 Red 转 Green），`go vet` 无警告，错误均 `%w` 包装（宪法 3.1）。
- **`parser` 归类说明**：`parser` 是纯逻辑、零外部依赖，且其产出 `model.Ref` 是 Fetcher 的输入，故归入 **Phase 1 Foundation**，而非单列阶段。

---

## Phase 1: Foundation（数据结构与 URL 解析）

> 目标：立起领域模型与 URL 解析。无网络、无第三方逻辑依赖，纯 Go。

### 依赖与模块初始化

- [x] **T001** — 在 `go.mod` 中添加依赖：`github.com/shurcooL/githubv4` 与 `golang.org/x/oauth2`（plan §1.1 / §6）。运行 `go mod tidy`，确认可下载。
  *文件*：`go.mod` / `go.sum`
  *备注*：依赖已验证可下载（githubv4 v0.0.0-20260209…、oauth2 v0.36.0）。但 `go mod tidy` 会移除尚无 `.go` 文件 import 的依赖，故 Phase 1 结束时 `go.mod` 仍仅含 `go 1.25.0`；依赖将在 **Phase 2（github 包 import githubv4）** 由 tidy 自动写回固化。这是 Go 的正确行为，非遗漏。

### 领域模型（model）

- [x] **T002** `[P]` — 创建领域模型。定义 `Kind` 及常量、`Ref`、`Thread`、`Comment`、`Review`、`ReviewState` 及常量、`User`、`Reactions`（plan §4）。仅此一文件，零 internal 依赖。
  *文件*：`internal/model/model.go`
  *依赖*：T001

- [x] **T003** `[P]` — **[测试先行]** 为 `Reactions.Total()` 编写表格驱动测试（覆盖：全零→0、单项、多项求和）。此时 `Total()` 尚未实现 → Red。
  *文件*：`internal/model/model_test.go`
  *依赖*：T002

- [x] **T004** — 实现 `Reactions.Total() int`，使 T003 转 Green。
  *文件*：`internal/model/model.go`
  *依赖*：T003

### URL 解析（parser）

- [x] **T005** `[P]` — **[测试先行]** 为 `parser.Parse` 编写表格驱动测试，**逐条对齐 spec §7.1 AC-1~8**：
  - AC-1/2/3：issues/pull/discussions 正确识别类型与 number
  - AC-4：忽略 `#issuecomment-1` 锚点
  - AC-5：忽略 `?diff=split` 查询参数
  - AC-6：`.../issues`（缺编号）→ error
  - AC-7：`gitlab.com` → error
  - AC-8：`not-a-url` → error
  此时 `Parse` 未实现 → Red。
  *文件*：`internal/parser/parser_test.go`
  *依赖*：T002（用 `model.Ref`）

- [x] **T006** — 实现 `parser.Parse(rawURL string) (model.Ref, error)`（plan §5.3，FR-URL-1/2/3），使 T005 全绿。错误用 `%w` 包装。
  *文件*：`internal/parser/parser.go`
  *依赖*：T005

---

## Phase 2: GitHub Fetcher（API 交互，TDD）

> 目标：实现 `Fetcher` 接口与 GraphQL 客户端。依 plan NFR-TEST：网络层用真实 API 集成测试（可跳过），数据翻译逻辑可用 fixture 测试。

- [x] **T007** — 定义 `Fetcher` 接口与 `Client` 骨架（`NewClient`、`Fetch` 方法签名 + 编译期断言 `var _ Fetcher = (*Client)(nil)`）。`Fetch` 暂返回 `errors.New("not implemented")`。（plan §5.1）
  *文件*：`internal/github/client.go`
  *依赖*：T002

- [x] **T008** `[P]` — 定义三种类型的 GraphQL query 结构体（issue / pullRequest / discussion），含 主楼、作者、reactions、评论连接（含分页 `pageInfo`/`endCursor`）；PR 额外含 `reviews`（仅总评）；Discussion 额外含 `answer`。（plan §4 字段映射、FR-FETCH）
  *文件*：`internal/github/query.go`
  *依赖*：T007

- [x] **T009** `[P]` — 编写 GraphQL 响应 → `*model.Thread` 的翻译函数（如 `toThread`），含 reactions 映射、User 的 Login/URL、Discussion `AnsweredCommentID` 匹配。纯函数，便于测试。
  *文件*：`internal/github/translate.go`
  *依赖*：T008

- [x] **T010** — **[测试先行]** 为翻译函数 `toThread` 编写表格驱动单元测试，输入为构造好的 query 结构体（或 testdata JSON fixture），断言输出 `*model.Thread` 字段正确（含 PR Reviews、Discussion 采纳答案、reactions）。先于 T011 完成 → Red。
  *文件*：`internal/github/translate_test.go`
  *依赖*：T009

- [x] **T011** — 在 `Client.Fetch` 中按 `ref.Kind` 选择 query、执行、调用翻译函数，并实现**评论分页循环**直至 `hasNextPage == false`（FR-FETCH-2 / AC-10）。错误 `%w` 包装、限流错误透传（FR-AUTH-3）。使 T010 转 Green。
  *文件*：`internal/github/client.go`
  *依赖*：T010

- [x] **T012** `[P]` — **[集成测试，可跳过]** 编写针对真实 GraphQL API 的集成测试，覆盖 spec AC-20（404→清晰错误+非零）、AC-21（限流透传）、AC-22（无 token 匿名可跑）。用 build tag `//go:build integration` 或 `GITHUB_TOKEN` 缺失时 `t.Skip`，确保默认 CI 不依赖网络（NFR-TEST-2）。
  *文件*：`internal/github/client_integration_test.go`
  *依赖*：T011

---

## Phase 3: Markdown Converter（转换逻辑，TDD）

> 目标：`*model.Thread` + `Options` → GFM 文档。纯函数，**只依赖 model**，用 fixture 表格驱动（NFR-TEST-1）。这是测试最密集的阶段。

- [x] **T013** `[P]` — 准备 testdata fixtures：三个 `*model.Thread` 构造样本（issue / pr / discussion），及其对应的**期望 Markdown 输出**（golden 文件），严格对照 spec §6.1/6.2/6.3。覆盖含/不含 reactions、含/不含采纳答案等情形。
  *文件*：`internal/converter/testdata/`（如 `issue.golden.md`、`pr.golden.md`、`discussion.golden.md` 及构造样本）
  *依赖*：T002

- [x] **T014** — **[测试先行]** 编写 `converter.Convert` 的表格驱动 + golden 测试，对齐 spec §7.2 **AC-9~17**：
  - AC-9 评论计数与升序、AC-11 PR Reviews 单独成节且无 diff、AC-12 Discussion 答案顶部高亮 + 时间线原位、AC-13/14 reactions 开关、AC-15 `--link-users`、AC-16 时间格式 `YYYY-MM-DD HH:MM` 本地时区、AC-17 frontmatter 合法齐全。
  `Convert` 未实现 → Red。
  *文件*：`internal/converter/converter_test.go`
  *依赖*：T013

- [x] **T015** — 实现 `Options` 结构与 `Convert` 主函数框架（编排各 render 节，返回拼接结果）。（plan §5.2）
  *文件*：`internal/converter/converter.go`
  *依赖*：T014

- [x] **T016** `[P]` — 实现内部 render helpers：`renderFrontmatter`（YAML 头 + 标题转义，AC-17）、`renderHeader`（H1 + 元信息 blockquote）。
  *文件*：`internal/converter/render.go`
  *依赖*：T015

- [x] **T017** `[P]` — 实现内部 render helpers：`renderComments`（`## 评论 (N)`、`### @作者 · 时间`、`---` 分隔、时间格式 AC-16）、`renderUser`（受 `LinkUsers` 控制，AC-15）、`renderReactions`（受 `Reactions` 控制、仅渲染计数>0，AC-13/14）。
  *文件*：`internal/converter/render.go`
  *依赖*：T015（与 T016 同文件 → **不并行**，见下方提醒）

- [x] **T018** `[P]` — 实现类型特有 render：`renderReviews`（仅 PR，`## Reviews` 节 + 状态标注，AC-11）、`renderAnswer`（Discussion 采纳答案 `> [!IMPORTANT]` 高亮，AC-12）。
  *文件*：`internal/converter/render_special.go`
  *依赖*：T015

- [x] **T019** — 跑通 T014 全部 AC（T016/T017/T018 完成后），确认 golden 测试全绿；按需 Refactor。
  *文件*：`internal/converter/*.go`
  *依赖*：T016, T017, T018

> ⚠️ **同文件冲突提醒**：T016 与 T017 都写 `render.go`，**不可真正并行**，需串行执行（先 T016 后 T017，或合并）。`[P]` 标记仅表示「逻辑上独立」，执行时注意文件锁。若希望真正并行，可将 T017 拆到独立文件 `render_user_reactions.go`。

---

## Phase 4: CLI Assembly（命令行入口集成）

> 目标：把各包串成可运行的 CLI。`cli.Run` 可测，`main` 极薄。

- [x] **T020** `[P]` — 实现 `config` 包：`Flags` 结构、`Config` 结构、`Load(flags) (Config, error)`，读取 `GITHUB_TOKEN` 环境变量（FR-AUTH-2），无全局变量（宪法 3.2）。
  *文件*：`internal/config/config.go`
  *依赖*：T001

- [x] **T021** `[P]` — **[测试先行]** 为 `config.Load` 编写表格驱动测试（有/无 token、各 flag 组合）。→ Red。
  *文件*：`internal/config/config_test.go`
  *依赖*：T020

- [x] **T022** — 实现 `cli.Run(ctx, args, stdout, stderr) int`：解析 flags → `config.Load` → 构造带 oauth2 的 `*http.Client` → `github.NewClient` → `parser.Parse` → `Fetch` → `converter.Convert` → 写 stdout 或 `-o` 文件（FR-OUTPUT）。顶层捕获 error → stderr + 非零退出码（NFR-ERR）。
  *文件*：`internal/cli/cli.go`
  *依赖*：T006, T011, T015, T020

- [x] **T023** — **[测试先行 / 端到端冒烟]** 为 `cli.Run` 编写测试，覆盖 spec §7.3 **AC-18**（无 `-o`→stdout）、**AC-19**（`-o file`→写文件且 stdout 空）。网络部分用注入的假 `Fetcher`（实现接口，非 mock 框架；或用集成 tag）。
  *文件*：`internal/cli/cli_test.go`
  *依赖*：T022

- [x] **T024** `[P]` — 实现 CLI 入口 `main`：仅 `os.Exit(cli.Run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))`。极薄，无业务逻辑。删除 `.gitkeep`。
  *文件*：`cmd/issue2md/main.go`
  *依赖*：T022

- [x] **T025** `[P]` — 编写 `Makefile`：`test`（`go test ./...`）、`build`（构建 `cmd/issue2md`）、`web`（构建 `cmd/issue2mdweb`，本期可仅占位）。与 CLAUDE.md 的 `make test` / `make web` 对齐。
  *文件*：`Makefile`
  *依赖*：T024

---

## 依赖关系总览 (Dependency Graph)

```
T001 ─┬─ T002 ─┬─ T003 ── T004
      │        ├─ T005 ── T006
      │        ├─ T007 ── T008 ── T009 ── T010 ── T011 ── T012
      │        ├─ T013 ── T014 ── T015 ─┬─ T016 ─┐
      │        │                        ├─ T017 ─┼─ T019
      │        │                        └─ T018 ─┘
      │        └────────────────────────────────────────────┐
      └─ T020 ── T021                                        │
         T020 ───────────────────────────────────────────── T022 ── T023
                                                              T022 ── T024 ── T025
   (T022 还依赖 T006, T011, T015)
```

## 并行执行建议 (Parallel Batches)

- **批 1**（T001 后）：T002 与 T020 可并行（不同包）。
- **批 2**（T002 后）：T003、T005、T007、T013 可并行（不同文件/包）。
- **批 3**：Phase 2（T007→T012 链）与 Phase 3（T013→T019 链）整体可并行推进——两条链互不依赖，直到 T022 才汇合。
- **收口**：T022 是汇合点，依赖 parser/github/converter/config 全部就绪。

## 全程合宪性检查清单

- [ ] 每个实现任务前都存在对应失败测试（宪法 2.1）。
- [ ] `parser`/`converter`/`config`/`model` 测试均为表格驱动（宪法 2.2）。
- [ ] 无 mock 框架；`converter` 喂真实 fixture，`github` 网络层用真实 API 集成测试（宪法 2.3）。
- [ ] 所有跨边界错误 `fmt.Errorf("...: %w", err)`（宪法 3.1）。
- [ ] 无全局变量，依赖显式注入（宪法 3.2）。
- [ ] `converter` 不 import `github`；`model` 不 import 任何 internal 包（plan §3.1）。

## 实施期决策记录 (Decisions Log)

- **D-1（Phase 3 / T014）**：spec §6.1(Issue) 的评论之间用 `---` 分隔，而 §6.3(Discussion)
  的评论之间无 `---`——spec 示例自身不一致。经确认，**统一为评论之间均加 `---` 分隔**
  （采用 §6.1 样式：渲染规则不因类型而异、长讨论边界更清晰）。据此修正了
  `discussion.golden.md`。后续若回写 spec，应同步把 §6.3 的评论间补上 `---`。
