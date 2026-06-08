# issue2md

将 GitHub **Issue / Pull Request / Discussion** 的讨论内容转换为标准
GitHub Flavored Markdown 文档的命令行工具。

它专注于**归档讨论过程**——主楼描述 + 完整评论。对 PR 只保留「描述 + Review 讨论」，
**不包含** diff、commits 与行内代码评论。

## 核心特性

- **自动识别类型**：从 URL 结构判断 Issue / PR / Discussion，无需手动指定。
- **完整讨论**：抓取主楼与**全部**评论（自动处理分页，不截断）。
- **PR Reviews**：把 Review 总评单独整理成 `## Reviews` 节，并标注 Approved / Commented / Changes requested。
- **Discussion 采纳答案**：用 GFM Alert 高亮置顶被采纳的答案。
- **YAML Frontmatter**：输出顶部携带机器可读的元数据，便于知识库工具链消费。
- **可选 Reactions / 用户链接**：通过 flag 开启。
- **零配置可用**：默认匿名请求即可运行；提供 token 可提高限流额度。
- **容器化**：附带多阶段 `Dockerfile`，产出基于 distroless 的最小化镜像。

## 安装指南

需要 **Go ≥ 1.25**。

### 从源码构建

```bash
git clone https://github.com/dshechn/issue2md.git
cd issue2md
make build          # 生成 bin/issue2md
```

### 使用 go install

```bash
go install github.com/dshechn/issue2md/cmd/issue2md@latest
```

### 使用 Docker

构建生产镜像（多阶段构建 + distroless，默认入口为 CLI）：

```bash
make docker-build                       # 构建 issue2md:latest
make docker-build IMAGE=foo TAG=v1      # 自定义镜像名与标签
```

运行（`make docker-run` 会自动透传宿主机的 `GITHUB_TOKEN`）：

```bash
make docker-run ARGS="https://github.com/owner/repo/issues/123"
```

或直接用原生 docker 命令：

```bash
docker build -t issue2md:latest .
docker run --rm -e GITHUB_TOKEN=$GITHUB_TOKEN issue2md:latest \
  https://github.com/owner/repo/issues/123
```

镜像同时打包了 Web 占位入口 `issue2mdweb`（尚未实现，见路线图），可通过覆盖
entrypoint 运行：`docker run --rm --entrypoint /usr/local/bin/issue2mdweb issue2md:latest`。

## 使用方法

```bash
# 转换并输出到标准输出
issue2md https://github.com/owner/repo/issues/123

# 写入文件
issue2md https://github.com/owner/repo/pull/456 -o pr-456.md

# 附带 reaction 统计
issue2md https://github.com/owner/repo/issues/123 --reactions

# 把 @用户名 渲染为指向 GitHub 主页的链接
issue2md https://github.com/owner/repo/discussions/789 --link-users

# 配合管道
issue2md https://github.com/owner/repo/issues/123 | glow -
```

### 命令行参数

用法：`issue2md [选项] <github-url>`

| 选项 | 说明 | 默认 |
|---|---|---|
| `-o`, `--output <file>` | 输出到文件 | 标准输出 (stdout) |
| `--reactions` | 在主楼与各评论下方显示 reaction 统计 | 关闭 |
| `--link-users` | 将 `@用户名` 渲染为指向其 GitHub 主页的链接 | 关闭 |
| `-h`, `--help` | 显示帮助信息并退出 | — |

位置参数 `<github-url>` 为必填，且**恰好一个**——指向某个 Issue / PR / Discussion 的 GitHub URL。

| 环境变量 | 说明 |
|---|---|
| `GITHUB_TOKEN` | 提供后可提高 API 限流额度（匿名约 60 次/小时，带 token 约 5000 次/小时） |

### 认证与限流

工具仅支持**公有仓库**。匿名请求受 GitHub API 限流约束（约 60 次/小时），
转换几个 Issue 即可能撞墙。设置 `GITHUB_TOKEN` 环境变量可提升至约 5000 次/小时：

```bash
export GITHUB_TOKEN=ghp_xxxxxxxxxxxx
issue2md https://github.com/owner/repo/issues/123
```

不设置 token 也能运行，只是更容易触发限流。限流时工具会透传 GitHub 返回的原始错误信息。

## 输出示例

```markdown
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

在 Safari 16 下，登录按钮被遮挡了。

---

## 评论 (1)

### @alice · 2026-01-16 10:05

我也复现了，应该是 `flex` 兼容性问题。
```

完整示例（含 PR Reviews、Discussion 采纳答案高亮）见
[`specs/001-core-functionality/spec.md`](specs/001-core-functionality/spec.md) §6。

## 构建方法（Building from Source）

项目通过 `Makefile` 标准化所有构建与测试操作：

```bash
make build              # 构建 CLI 二进制到 bin/issue2md
make web                # 构建 Web 服务二进制到 bin/issue2mdweb（当前为占位骨架）
make run ARGS="<url>"    # 构建并运行 CLI
make test               # 运行单元测试（不联网）
make test-integration   # 运行真实 GitHub API 集成测试（需联网，建议设置 GITHUB_TOKEN）
make cover              # 运行测试并输出覆盖率摘要
make cover-html         # 生成 HTML 覆盖率报告到 coverage.html
make vet                # 静态检查（go vet）
make fmt                # 格式化全部 Go 源码
make tidy               # 整理依赖（go mod tidy）
make docker-build       # 构建生产镜像（多阶段 + distroless）
make docker-run ARGS="" # 运行镜像 CLI（透传 GITHUB_TOKEN）
make clean              # 清理构建产物与覆盖率报告
make all                # 默认目标：fmt + vet + test + build
make help               # 列出全部 make 目标
```

## 开发

项目遵循一套[开发宪法](constitution.md)：简单性优先、测试先行、错误显式处理。

### 架构

数据获取与 Markdown 转换严格解耦，便于测试与未来复用：

```
cmd/
  issue2md/       CLI 入口（极薄）
  issue2mdweb/    Web 服务入口（占位骨架，尚未实现）
internal/
  parser/         URL → 资源引用（自动识别类型）
  github/         GitHub GraphQL v4 抓取 → 领域模型
  converter/      领域模型 → Markdown（纯函数，不依赖 github）
  cli/            编排各包
  config/         flags 与环境变量
  model/          领域模型（叶子包）
```

设计与实现规格详见 [`specs/001-core-functionality/`](specs/001-core-functionality/)。

## 路线图

- [x] CLI：Issue / PR / Discussion 转 Markdown
- [ ] Web 服务（`cmd/issue2mdweb`，复用核心逻辑，标准库 `net/http`）

## 技术栈

- Go ≥ 1.25
- [shurcooL/githubv4](https://github.com/shurcooL/githubv4) — GitHub GraphQL v4 客户端
- [golang.org/x/oauth2](https://pkg.go.dev/golang.org/x/oauth2) — token 认证
- Markdown 渲染与 Web 服务仅用标准库
