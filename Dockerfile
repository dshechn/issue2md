# syntax=docker/dockerfile:1

# =============================================================================
# issue2md —— 生产级多阶段构建
#
# 设计要点：
#   - builder 阶段：完整 Go 工具链编译；final 阶段：distroless static，
#     仅含编译好的二进制 + CA 证书，无源码 / 无 shell / 无包管理器。
#   - 依赖层与源码层分离，go.mod/go.sum 单独 COPY 以最大化 Docker 缓存命中。
#   - CGO_ENABLED=0 编译纯静态二进制，配合 distroless static 运行。
#   - final 阶段以非 root 用户 (nonroot, UID 65532) 运行。
# =============================================================================

# ---- 构建参数（可在 build 时覆盖）------------------------------------------
ARG GO_VERSION=1.25
ARG ALPINE_VERSION=3.20

# =============================================================================
# 阶段 1: builder —— 编译应用
# =============================================================================
FROM golang:${GO_VERSION}-alpine${ALPINE_VERSION} AS builder

WORKDIR /src

# 1) 仅先拷贝依赖清单并下载依赖。
#    只要 go.mod / go.sum 不变，这一层即被缓存，后续改源码不会重新拉依赖。
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download && go mod verify

# 2) 再拷贝其余源码进行编译。
COPY . .

# 3) 编译纯静态二进制：
#    - CGO_ENABLED=0 + GOOS=linux 产出无外部链接依赖的二进制。
#    - -trimpath 去除本地路径信息；-ldflags "-s -w" 去除符号表/调试信息减小体积。
#    - 同时构建 CLI (issue2md) 与 Web 占位入口 (issue2mdweb)。
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" -o /out/issue2md    ./cmd/issue2md && \
    CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" -o /out/issue2mdweb ./cmd/issue2mdweb

# =============================================================================
# 阶段 2: final —— 最小化运行镜像
#
# distroless static 已内置：CA 证书、/etc/passwd 中的 nonroot 用户、tzdata。
# 不含 shell、包管理器、构建工具或任何源码。
# =============================================================================
FROM gcr.io/distroless/static-debian12:nonroot AS final

# 仅拷贝编译产物。
COPY --from=builder /out/issue2md    /usr/local/bin/issue2md
COPY --from=builder /out/issue2mdweb /usr/local/bin/issue2mdweb

# 以非 root 用户运行（distroless nonroot = UID 65532）。
USER nonroot:nonroot

# 默认运行 CLI。镜像用法示例：
#   docker run --rm -e GITHUB_TOKEN=$GITHUB_TOKEN issue2md \
#     https://github.com/owner/repo/issues/123
# 覆盖入口以运行 Web 占位二进制：
#   docker run --rm --entrypoint /usr/local/bin/issue2mdweb issue2md
ENTRYPOINT ["/usr/local/bin/issue2md"]
