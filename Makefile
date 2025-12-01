SHELL := /bin/bash

SERVER_BIN := build/bin/finance-tracker-server
GO_FILES := $(shell find . -type f -name '*.go' -not -path "./frontend/*")

.PHONY: help deps fmt test run-server dev-desktop build-server build-desktop build-all clean

help:
	@echo "可用指令："
	@echo "  make deps          # 安装 / 更新 Go 依赖"
	@echo "  make fmt           # 统一格式化后端 Go 代码"
	@echo "  make test          # 执行全部 Go 单元测试"
	@echo "  make run-server    # 启动服务端开发模式 (go run . -server)"
	@echo "  make dev-desktop   # 启动桌面应用开发模式 (wails dev)"
	@echo "  make build-server  # 构建服务端二进制 ($(SERVER_BIN))"
	@echo "  make build-desktop # 构建桌面应用 (wails build)"
	@echo "  make build-all     # 同时构建服务端与桌面应用"
	@echo "  make clean         # 清理由 Makefile 生成的构建产物"

deps:
	@echo "➡️  安装 / 更新 Go 依赖..."
	go mod tidy

fmt:
	@echo "➡️  对后端 Go 代码进行 gofmt..."
	gofmt -w $(GO_FILES)

test:
	@echo "➡️  执行 go test ./..."
	go test ./...

run-server:
	@echo "➡️  启动服务端模式..."
	go run . -server

dev-desktop:
	@echo "➡️  启动 Wails 桌面开发环境..."
	wails dev

build-server:
	@echo "➡️  构建服务端可执行文件..."
	@mkdir -p $(dir $(SERVER_BIN))
	go build -o $(SERVER_BIN) .
	@echo "✅  服务端构建完成：$(SERVER_BIN)"
	@echo "💡  运行方式：$(SERVER_BIN) -server"

build-desktop:
	@echo "➡️  构建桌面应用..."
	wails build
	@echo "✅  桌面应用构建完成，可直接运行生成的应用程序"

build-all: build-server build-desktop
	@echo "🎉 已同时完成服务端与桌面应用构建"

clean:
	@echo "➡️  清理由 Makefile 生成的产物..."
	rm -rf build/bin
	rm -rf build/darwin
	@echo "✅  已删除，可执行文件将重新生成"

