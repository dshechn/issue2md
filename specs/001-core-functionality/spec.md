# Spec 001: 核心功能 (Core Functionality)

- **状态**: Draft
- **作者**: dushe + AI 结对
- **日期**: 2026-06-07
- **关联宪法**: [`constitution.md`](../../constitution.md)

---

## 1. 概述 (Overview)

`issue2md` 是一个命令行工具，输入一个 GitHub 的 **Issue / Pull Request / Discussion** URL，
将其**讨论内容**转换为一份标准的 GitHub Flavored Markdown (GFM) 文档。

工具的目标是**归档讨论过程**，而非记录代码变更。因此对 PR 而言，我们关注「描述 + Review 讨论」，
而**不关注** diff、commits 或行内代码评论。

---

## 2. 用户故事 (User Stories)

### 2.1 本期实现：CLI

> **US-1**：作为一名开发者，我想把一个 GitHub Issue 的完整讨论（主楼 + 所有评论）
> 转换成一个 Markdown 文件，以便归档到我的知识库或离线阅读。
>
> ```bash
> issue2md https://github.com/owner/repo/issues/123 -o issue-123.md
> ```

> **US-2**：作为一名开发者，我想直接把转换结果输出到标准输出，
> 以便用管道传给其他工具（如 `pbcopy`、`glow`）。
>
> ```bash
> issue2md https://github.com/owner/repo/discussions/789 | glow -
> ```

> **US-3**：作为一名重度用户，我想配置 `GITHUB_TOKEN`，
> 以便摆脱匿名 API 的 60 次/小时 限流，正常地批量转换。

> **US-4**：作为一名社区维护者，我想在导出时附带 Reactions 统计和用户主页链接，
> 以便导出的归档更完整、更易追溯。
>
> ```bash
> issue2md <url> --reactions --link-users
> ```

### 2.2 未来故事：Web 服务 (本期不实现)

> **US-W1 (Future)**：作为一名非命令行用户，我想在一个网页里粘贴 GitHub URL，
> 点击按钮即可预览并下载转换后的 Markdown。
>
> - Web 服务必须复用 CLI 已有的核心转换逻辑（`internal/` 包），不得重复实现。
> - 依据宪法 1.2，Web 服务必须使用标准库 `net/http`。
> - 通过 `make web` 构建。
>
> **本期不实现，仅作为架构解耦的约束记录在此。** 见 §5.1。

---

## 3. 功能性需求 (Functional Requirements)

### 3.1 URL 识别 (FR-URL)

- **FR-URL-1**：工具必须从 URL **自动识别**资源类型，用户**无需**手动指定 `--type`。
  识别依据为 URL 路径的倒数第二段：

  | URL 模式 | 类型 |
  |---|---|
  | `https://github.com/<owner>/<repo>/issues/<n>` | Issue |
  | `https://github.com/<owner>/<repo>/pull/<n>` | Pull Request |
  | `https://github.com/<owner>/<repo>/discussions/<n>` | Discussion |

- **FR-URL-2**：必须忽略 URL 中的 `#锚点`（如 `#issuecomment-456`）和 `?查询参数`。
- **FR-URL-3**：以下输入必须**报错退出**：
  - 非 `github.com` 域名；
  - 列表页 / 缺少编号（如 `.../issues`）；
  - 无法匹配上述三种模式的任何路径。

### 3.2 认证与限流 (FR-AUTH)

- **FR-AUTH-1**：工具仅支持**公有仓库**。
- **FR-AUTH-2**：工具必须支持**可选**读取环境变量 `GITHUB_TOKEN`。
  - 若存在，则在 API 请求中携带，享受更高限流额度（5000 次/小时）。
  - 若不存在，则发起匿名请求（60 次/小时），工具**仍可运行**。
- **FR-AUTH-3**：当遭遇 API 限流时，**直接透传** GitHub 返回的原始错误信息至 stderr，
  **不做**自定义包装或重试。

### 3.3 数据获取 (FR-FETCH)

- **FR-FETCH-1**：必须使用 GitHub **GraphQL API (v4)** 获取数据。
  - *决策理由*：三种类型需统一处理且需 Reactions，GraphQL 可一次请求拉取
    「主楼 + 评论 + Reactions + 作者」，整体复杂度低于多次 REST 调用。
    此处「简单」依宪法 1.1 解读为**整体复杂度最低**，而非单请求最朴素。
- **FR-FETCH-2**：必须正确处理评论的**分页 (pagination)**，确保抓取**全部**评论，不得截断。
- **FR-FETCH-3**：**不需要**重试机制，保持 CLI 轻量。

### 3.4 内容范围 (FR-CONTENT)

三种类型**通用**的字段：

- **FR-CONTENT-1**：标题、编号、类型、状态（Open / Closed）、作者、创建时间、主楼正文。
- **FR-CONTENT-2**：**全部**普通评论（含正文、作者、时间），按时间升序。

类型**特有**规则：

- **FR-CONTENT-3 (PR)**：必须额外包含 **Review 总评**（approve / request changes / comment 时的总体评论），
  **单独成节** `## Reviews`。
  - **不包含**：diff、commits、行内代码评论、事件类条目（如 "added label"、"closed this"）。
- **FR-CONTENT-4 (Discussion)**：若存在**被采纳的答案 (answer)**，必须**高亮标注**（见 §6.3）。
- **FR-CONTENT-5 (图片/附件)**：正文与评论中的图片，**保留原始 URL**，**不下载**到本地。

### 3.5 命令行接口 (FR-CLI)

- **FR-CLI-1**：命令名为 `issue2md`。
- **FR-CLI-2**：接口形态：

  ```bash
  issue2md <url>                 # 转换并输出到 stdout
  issue2md <url> -o <file>       # 转换并写入指定文件
  issue2md <url> --reactions     # 附带 Reactions 统计
  issue2md <url> --link-users    # 用户名渲染为 GitHub 主页链接
  ```

- **FR-CLI-3**：Flag 定义：

  | Flag | 简写 | 类型 | 默认 | 说明 |
  |---|---|---|---|---|
  | `--output` | `-o` | string | "" (stdout) | 输出文件路径；为空时输出到 stdout |
  | `--reactions` | | bool | false | 在主楼和各评论下方显示 Reactions 统计 |
  | `--link-users` | | bool | false | 将 `@用户名` 渲染为指向其 GitHub 主页的链接 |

### 3.6 输出 (FR-OUTPUT)

- **FR-OUTPUT-1**：默认输出到 **stdout**。
- **FR-OUTPUT-2**：指定 `-o` 时写入文件；若文件已存在，**覆盖**（本期不做交互确认）。
- **FR-OUTPUT-3**：输出为标准 **GFM**，并在文件**顶部携带 YAML Frontmatter**（见 §6.1）。
- **FR-OUTPUT-4**：时间格式为 `YYYY-MM-DD HH:MM`，使用**本地时区**。

---

## 4. 输出格式规范 (Output Format)

详见 §6 的完整示例。结构约定如下：

1. **YAML Frontmatter**：机器可读的元数据。
2. **H1 标题**：Issue/PR/Discussion 的标题。
3. **元信息块** (blockquote)：编号 · 类型 · 状态 / 作者 · 创建时间。
4. **主楼正文**。
5. （可选）主楼 Reactions。
6. （Discussion）高亮的「已采纳答案」。
7. `## Reviews` 节（仅 PR，且存在 Review 总评时）。
8. `## 评论 (N)` 节：各评论以 `### @作者 · 时间` 为小标题，`---` 分隔。

---

## 5. 非功能性需求 (Non-Functional Requirements)

### 5.1 架构解耦 (NFR-ARCH)

- **NFR-ARCH-1**：必须将「**数据获取**」与「**Markdown 转换**」解耦。
  - 定义获取边界接口（如 `Fetcher`），返回与 API 无关的**领域模型**（如 `Thread`/`Comment`）。
  - 转换层只依赖领域模型，不感知 GitHub API 细节。
- **NFR-ARCH-2 (依据宪法 3.2)**：禁止使用全局变量传递状态；
  所有依赖（HTTP client、token、flags）通过函数参数或结构体成员**显式注入**。
- **NFR-ARCH-3**：核心转换逻辑置于 `internal/` 包中，确保**未来 Web 服务可直接复用**（见 US-W1），无需改动。

### 5.2 错误处理 (NFR-ERR，依据宪法 3.1)

- **NFR-ERR-1**：所有错误必须**显式处理**；向上传递时必须用 `fmt.Errorf("...: %w", err)` 包装。
- **NFR-ERR-2**：用户可见错误一律输出到 **stderr**，并以**非零退出码**结束。
- **NFR-ERR-3**：错误信息须清晰指明原因（URL 非法 / 资源不存在(404) / 限流 / 网络失败）。

### 5.3 测试策略 (NFR-TEST，依据宪法第二条)

> **对「拒绝 Mocks / 优先集成测试」的显式处理**：
> 本工具核心依赖 GitHub 线上 API，直接用真实 API 跑全部测试会受限流、网络、数据漂移影响，CI 中尤其脆弱。
> 处理方式 = **切分纯逻辑 + 喂真实数据**，而非 mock：

- **NFR-TEST-1 (转换层)**：以**真实 API 响应样本**（保存为 testdata 中的 fixture）作为输入，
  对 Markdown 转换逻辑做**表格驱动测试**（宪法 2.2）。此过程**不使用 mock**，输入是真实数据快照。
- **NFR-TEST-2 (网络层)**：保留少量针对真实 API 的**集成测试**，可通过构建标签 / 环境变量在 CI 中跳过。
- **NFR-TEST-3 (TDD)**：所有功能遵循 Red-Green-Refactor（宪法 2.1）。

---

## 6. 输出格式示例 (Output Examples)

### 6.1 Issue 示例

````markdown
---
source_url: https://github.com/owner/repo/issues/123
type: issue
number: 123
title: "登录页在 Safari 下样式错乱"
state: open
author: octocat
created_at: 2026-01-15 09:30
comments_count: 2
generated_by: issue2md
generated_at: 2026-06-07 14:00
---

# 登录页在 Safari 下样式错乱

> **#123** · Issue · 🟢 Open
> 作者 @octocat · 创建于 2026-01-15 09:30

在 Safari 16 下，登录按钮被遮挡了，截图如下：

![bug screenshot](https://user-images.githubusercontent.com/xxx/yyy.png)

👍 12 · 🎉 3

---

## 评论 (2)

### @alice · 2026-01-16 10:05

我也复现了，应该是 `flex` 兼容性问题。

👍 2

---

### @bob · 2026-01-17 11:20

已提交修复 PR，等 review。
````

> 说明：
> - `👍 12 · 🎉 3` 与评论下的 `👍 2` **仅在 `--reactions` 开启时**出现。
> - 若开启 `--link-users`，`@octocat` 渲染为 `[@octocat](https://github.com/octocat)`。

### 6.2 Pull Request 示例（Reviews 单独成节）

````markdown
---
source_url: https://github.com/owner/repo/pull/456
type: pull_request
number: 456
title: "修复 Safari 登录样式问题"
state: closed
author: bob
created_at: 2026-01-17 12:00
comments_count: 1
generated_by: issue2md
generated_at: 2026-06-07 14:00
---

# 修复 Safari 登录样式问题

> **#456** · Pull Request · 🔴 Closed
> 作者 @bob · 创建于 2026-01-17 12:00

修复了 #123 中描述的 flex 兼容性问题。

---

## Reviews

### @alice · 2026-01-17 15:30 · ✅ Approved

改动看起来不错，逻辑清晰。

### @carol · 2026-01-17 16:10 · 💬 Commented

建议补一个回归测试。

---

## 评论 (1)

### @bob · 2026-01-17 17:00

已补测试，感谢 review！
````

> 说明：PR **不含** diff / commits / 行内代码评论 / 事件条目。
> `## Reviews` 节中每条 Review 标题附带其状态（Approved / Commented / Changes requested）。

### 6.3 Discussion 示例（高亮已采纳答案）

````markdown
---
source_url: https://github.com/owner/repo/discussions/789
type: discussion
number: 789
title: "如何配置 GITHUB_TOKEN？"
state: open
author: newbie
created_at: 2026-02-01 08:00
comments_count: 2
is_answered: true
generated_by: issue2md
generated_at: 2026-06-07 14:00
---

# 如何配置 GITHUB_TOKEN？

> **#789** · Discussion · 🟢 Open
> 作者 @newbie · 创建于 2026-02-01 08:00

请问怎么设置 token 来提高限流？

> [!IMPORTANT]
> ### ✅ 已采纳答案 — @maintainer · 2026-02-01 09:15
>
> 设置环境变量 `export GITHUB_TOKEN=ghp_xxx` 即可。

---

## 评论 (2)

### @maintainer · 2026-02-01 09:15

设置环境变量 `export GITHUB_TOKEN=ghp_xxx` 即可。

### @other · 2026-02-01 10:00

补充：也可以写进 `.zshrc`。
````

> 说明：被采纳答案使用 GFM Alert (`> [!IMPORTANT]`) 高亮置顶；
> 该答案在下方「评论」节中仍按时间顺序正常出现（一份内容，两处呈现：顶部高亮 + 时间线原位）。

---

## 7. 验收标准 (Acceptance Criteria)

以下为必须覆盖的测试 Case（✅ = 期望通过）：

### 7.1 URL 解析

| # | 输入 | 期望 |
|---|---|---|
| AC-1 | `https://github.com/o/r/issues/123` | ✅ 识别为 Issue, number=123 |
| AC-2 | `https://github.com/o/r/pull/456` | ✅ 识别为 PR |
| AC-3 | `https://github.com/o/r/discussions/789` | ✅ 识别为 Discussion |
| AC-4 | `https://github.com/o/r/issues/123#issuecomment-1` | ✅ 忽略锚点，识别为 Issue |
| AC-5 | `https://github.com/o/r/pull/456?diff=split` | ✅ 忽略查询参数 |
| AC-6 | `https://github.com/o/r/issues` | ❌ 报错：缺少编号 |
| AC-7 | `https://gitlab.com/o/r/issues/1` | ❌ 报错：非 github.com |
| AC-8 | `not-a-url` | ❌ 报错：URL 非法 |

### 7.2 内容转换（基于 testdata fixture，表格驱动）

| # | 场景 | 期望 |
|---|---|---|
| AC-9 | Issue 含 2 条评论 | 输出主楼 + `## 评论 (2)` + 两条按时间升序 |
| AC-10 | 评论超过单页（分页） | 全部评论被抓取，无截断 (FR-FETCH-2) |
| AC-11 | PR 含 Review 总评 | 输出 `## Reviews` 节，不含 diff/行内评论 |
| AC-12 | Discussion 有采纳答案 | 顶部出现 `> [!IMPORTANT]` 高亮答案，且时间线中原位保留 |
| AC-13 | `--reactions` 开启 | 主楼/评论下出现 Reactions 统计行 |
| AC-14 | `--reactions` 关闭（默认） | 输出中无任何 Reactions 行 |
| AC-15 | `--link-users` 开启 | `@user` 渲染为 `[@user](https://github.com/user)` |
| AC-16 | 时间字段 | 格式为 `YYYY-MM-DD HH:MM`，本地时区 |
| AC-17 | Frontmatter | 输出顶部含合法 YAML frontmatter，字段齐全 |

### 7.3 输出与错误

| # | 场景 | 期望 |
|---|---|---|
| AC-18 | 无 `-o` | 结果写入 stdout |
| AC-19 | 指定 `-o out.md` | 结果写入文件，stdout 无内容 |
| AC-20 | 资源不存在 (404) | stderr 输出清晰错误，退出码非零 (NFR-ERR-2/3) |
| AC-21 | API 限流 | 透传 GitHub 原始错误至 stderr (FR-AUTH-3) |
| AC-22 | 无 `GITHUB_TOKEN` | 仍能发起匿名请求并工作 (FR-AUTH-2) |

---

## 8. 超出范围 (Out of Scope)

本期**明确不做**以下内容：

- ❌ Web 服务（列入未来故事 US-W1）。
- ❌ 私有仓库 / GitHub Enterprise 支持。
- ❌ PR 的 diff、commits、行内代码评论、事件类条目。
- ❌ 图片/附件下载到本地。
- ❌ 自定义输出模板。
- ❌ API 失败重试机制。
- ❌ 输出文件已存在时的交互确认。
