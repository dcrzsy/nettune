# NetTune 开发常用命令
SHELL := /bin/bash
GO ?= $(shell command -v go 2>/dev/null || echo .tools/go/bin/go)
WAILS ?= $(shell command -v wails 2>/dev/null || echo $(HOME)/go/bin/wails)
VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null | sed 's/^v//' || echo dev)
LDFLAGS := -s -w -X nettune/core.Version=$(VERSION)

.PHONY: help fmt vet test lint lint-golangci build build-cli build-gui deb install run promote release clean typecheck

help: ## 显示可用命令
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

fmt: ## 格式化 Go 代码（gofmt）
	$(GO) fmt ./...
	cd core && $(GO) fmt ./...
	cd gui && $(GO) fmt ./...

vet: ## 静态检查（go vet）
	$(GO) vet ./...
	cd core && $(GO) vet ./...
	cd gui && $(GO) vet ./...

test: ## 运行单元测试
	cd core && $(GO) test -race -cover ./...
	$(GO) test ./...
	cd gui && $(GO) test ./...

typecheck: ## 前端类型检查
	cd gui/frontend && npm run typecheck

lint-golangci: ## 运行 golangci-lint（需先安装：go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.64.8）
	golangci-lint run ./...
	cd core && golangci-lint run ./...
	cd gui && golangci-lint run ./...

lint: fmt-check vet ## 代码规范检查（CI 还会跑 golangci-lint）
	@test -z "$$(gofmt -l main.go core gui | grep -v '^$$')" || (echo "以下文件未 gofmt，请执行 make fmt：" && gofmt -l main.go core gui && exit 1)

fmt-check:
	@files=$$(gofmt -l main.go core gui 2>/dev/null | grep -v '^$$' || true); \
	if [ -n "$$files" ]; then echo "以下文件未 gofmt，请执行 make fmt："; echo "$$files"; exit 1; fi

build: build-cli build-gui ## 构建 CLI + GUI

build-cli: ## 构建 CLI（带版本号注入）
	$(GO) build -trimpath -ldflags "$(LDFLAGS)" -o build/nettune .

build-gui: ## 构建 GUI（Wails，webkit2gtk-4.1）
	cd gui && PATH="$(CURDIR)/.tools/go/bin:$(PATH)" $(WAILS) build -tags webkit2_41 -ldflags "-X nettune/core.Version=$(VERSION)"

deb: build ## 打 .deb 安装包（输出 dist/）
	VERSION=$(VERSION) ./packaging/build-deb.sh

install: build ## 安装到系统（/usr/local/bin）
	sudo ./install.sh

run: build-cli ## 直接运行 CLI 示例
	./build/nettune info

clean: ## 清理构建产物
	rm -rf build dist
	rm -rf gui/build/bin gui/frontend/dist

promote: ## 把 CHANGELOG 的「未发布」内容定为新版本号（用法：make promote VERSION=1.1.0）
	@test -n "$(VERSION)" -a "$(VERSION)" != "dev" -a "$(VERSION)" != "1.0.0" || (echo "请指定新版本号：make promote VERSION=1.1.0"; exit 1)
	@test "$$(grep -c '^## 未发布' core/CHANGELOG.md)" = "1" || (echo "core/CHANGELOG.md 缺少「## 未发布」段落"; exit 1)
	@date="$$(date +%F)"; \
	 sed -i "s/^## 未发布$$/## 未发布\n\n（暂无）\n\n## $(VERSION) - $$date/" core/CHANGELOG.md
	@echo "已在 core/CHANGELOG.md 中将「未发布」提升为 $(VERSION)，请编辑整理后提交"

release: ## 打新版本 tag 并推送触发自动发布（用法：make release VERSION=1.1.0）
	@test -n "$(VERSION)" -a "$(VERSION)" != "dev" || (echo "请指定版本号：make release VERSION=1.1.0"; exit 1)
	@git diff --quiet || (echo "工作区有未提交改动"; exit 1)
	@git rev-parse -q --verify "refs/tags/v$(VERSION)" >/dev/null && (echo "tag v$(VERSION) 已存在"; exit 1) || true
	@grep -q "^## $(VERSION) " core/CHANGELOG.md || (echo "core/CHANGELOG.md 缺少 $(VERSION) 的更新条目（先 make promote VERSION=$(VERSION) 并整理）"; exit 1)
	@test "$$(grep -c '^## 未发布' core/CHANGELOG.md)" = "1" || (echo "core/CHANGELOG.md 需保留一行「## 未发布」占位"; exit 1)
	git tag -a v$(VERSION) -m "NetTune v$(VERSION)"
	git push origin main
	git push origin v$(VERSION)
	@echo "已推送 v$(VERSION)，GitHub Actions 将自动构建并发布 Release"
