# issue2md Makefile
# 标准化构建与测试操作（见 CLAUDE.md / constitution.md）。

# 二进制输出目录
BIN_DIR := bin
CLI_BIN := $(BIN_DIR)/issue2md
WEB_BIN := $(BIN_DIR)/issue2mdweb

# go 命令
GO := go

# Docker 镜像名与标签（可在命令行覆盖：make docker-build IMAGE=foo TAG=v1）
IMAGE := issue2md
TAG   := latest

# 测试覆盖率产物
COVER_PROFILE := coverage.out
COVER_HTML    := coverage.html

.PHONY: all build web test test-integration cover cover-html vet fmt tidy clean run \
        docker-build docker-run help

## all: 默认目标——格式化、检查、测试、构建 CLI
all: fmt vet test build

## build: 构建 CLI 二进制到 bin/issue2md
build:
	$(GO) build -o $(CLI_BIN) ./cmd/issue2md

## web: 构建 Web 服务二进制到 bin/issue2mdweb（本期为占位骨架，US-W1）
web:
	$(GO) build -o $(WEB_BIN) ./cmd/issue2mdweb

## test: 运行全部单元测试（不含需联网的集成测试）
test:
	$(GO) test ./...

## test-integration: 运行真实 GitHub API 集成测试（需联网；建议设置 GITHUB_TOKEN）
test-integration:
	$(GO) test -tags=integration ./...

## cover: 运行测试并在终端输出各包/函数覆盖率摘要
cover:
	$(GO) test -coverprofile=$(COVER_PROFILE) ./...
	$(GO) tool cover -func=$(COVER_PROFILE)

## cover-html: 生成 HTML 覆盖率报告到 coverage.html
cover-html: cover
	$(GO) tool cover -html=$(COVER_PROFILE) -o $(COVER_HTML)
	@echo "覆盖率报告已生成：$(COVER_HTML)"

## vet: 静态检查
vet:
	$(GO) vet ./...

## fmt: 格式化全部 Go 源码
fmt:
	$(GO) fmt ./...

## tidy: 整理依赖
tidy:
	$(GO) mod tidy

## run: 构建并运行 CLI（用法：make run ARGS="<github-url> [选项]"）
run: build
	$(CLI_BIN) $(ARGS)

## docker-build: 构建生产镜像（多阶段 + distroless）到 $(IMAGE):$(TAG)
docker-build:
	DOCKER_BUILDKIT=1 docker build -t $(IMAGE):$(TAG) .

## docker-run: 运行镜像 CLI（用法：make docker-run ARGS="<github-url> [选项]"；透传 GITHUB_TOKEN）
docker-run:
	docker run --rm -e GITHUB_TOKEN=$${GITHUB_TOKEN} $(IMAGE):$(TAG) $(ARGS)

## clean: 清理构建产物与覆盖率报告
clean:
	rm -rf $(BIN_DIR)
	rm -f $(COVER_PROFILE) $(COVER_HTML)

## help: 列出可用目标
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'
