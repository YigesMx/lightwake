# Makefile for LightWake

BINARY_NAME=lightwake
BUILD_DIR=build
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")

# OpenWrt 常见架构
# AMD64 (x86_64)
TARGET_LINUX_AMD64=linux/amd64
OUTPUT_AMD64=$(BUILD_DIR)/$(BINARY_NAME)-linux-amd64

# ARM64 (aarch64)
TARGET_LINUX_ARM64=linux/arm64
OUTPUT_ARM64=$(BUILD_DIR)/$(BINARY_NAME)-linux-arm64

# ARMv6 (Raspberry Pi 1, Zero)
TARGET_LINUX_ARMV6=linux/arm
OUTPUT_ARMV6=$(BUILD_DIR)/$(BINARY_NAME)-linux-armv6

# ARMv7 (Raspberry Pi 2, 3, 4)
TARGET_LINUX_ARMV7=linux/arm
OUTPUT_ARMV7=$(BUILD_DIR)/$(BINARY_NAME)-linux-armv7

# MIPS (老款路由器)
TARGET_LINUX_MIPS=linux/mips
OUTPUT_MIPS=$(BUILD_DIR)/$(BINARY_NAME)-linux-mips

# MIPSLE (小端序 MIPS)
TARGET_LINUX_MIPSLE=linux/mipsle
OUTPUT_MIPSLE=$(BUILD_DIR)/$(BINARY_NAME)-linux-mipsle

# 本地开发构建
.PHONY: build
build:
	go build -o $(BUILD_DIR)/$(BINARY_NAME) -ldflags="-X 'main.Version=$(VERSION)'"

# AMD64 构建 (x86_64 设备)
.PHONY: build-amd64
build-amd64:
	GOOS=linux GOARCH=amd64 go build -o $(OUTPUT_AMD64) -ldflags="-s -w -X 'main.Version=$(VERSION)'"

# ARM64 构建 (现代 OpenWrt 路由器)
.PHONY: build-arm64
build-arm64:
	GOOS=linux GOARCH=arm64 go build -o $(OUTPUT_ARM64) -ldflags="-s -w -X 'main.Version=$(VERSION)'"

# ARMv6 构建
.PHONY: build-armv6
build-armv6:
	GOOS=linux GOARCH=arm GOARM=6 go build -o $(OUTPUT_ARMV6) -ldflags="-s -w -X 'main.Version=$(VERSION)'"

# ARMv7 构建
.PHONY: build-armv7
build-armv7:
	GOOS=linux GOARCH=arm GOARM=7 go build -o $(OUTPUT_ARMV7) -ldflags="-s -w -X 'main.Version=$(VERSION)'"

# MIPS 构建
.PHONY: build-mips
build-mips:
	GOOS=linux GOARCH=mips GOMIPS=softfloat go build -o $(OUTPUT_MIPS) -ldflags="-s -w -X 'main.Version=$(VERSION)'"

# MIPSLE 构建 (小端序)
.PHONY: build-mipsle
build-mipsle:
	GOOS=linux GOARCH=mipsle GOMIPS=softfloat go build -o $(OUTPUT_MIPSLE) -ldflags="-s -w -X 'main.Version=$(VERSION)'"

# 构建所有常见架构
.PHONY: build-all
build-all: build-amd64 build-arm64 build-armv6 build-armv7 build-mips build-mipsle

# 清理构建文件
.PHONY: clean
clean:
	rm -rf $(BUILD_DIR)

# 创建发布包
.PHONY: release
release: build-all
	mkdir -p $(BUILD_DIR)/release
	cp lightwake.example.init $(BUILD_DIR)/release/
	cp config.example.json $(BUILD_DIR)/release/
	cd $(BUILD_DIR) && tar czf release.tar.gz release/
	@echo "发布包已创建: $(BUILD_DIR)/release.tar.gz"

# 帮助信息
.PHONY: help
help:
	@echo "LightWake 构建命令:"
	@echo ""
	@echo "  make              - 本地开发构建"
	@echo "  make build-amd64  - 构建 AMD64 (x86_64)"
	@echo "  make build-arm64  - 构建 ARM64 (现代 OpenWrt)"
	@echo "  make build-armv6  - 构建 ARMv6 (Raspberry Pi 1, Zero)"
	@echo "  make build-armv7  - 构建 ARMv7 (Raspberry Pi 2, 3, 4)"
	@echo "  make build-mips   - 构建 MIPS (老款路由器)"
	@echo "  make build-mipsle - 构建 MIPSLE (小端序 MIPS)"
	@echo "  make build-all    - 构建所有架构"
	@echo "  make clean        - 清理构建文件"
	@echo "  make release      - 创建发布包"
	@echo ""
	@echo "使用示例:"
	@echo "  make build-amd64 && scp build/lightwake-linux-amd64 root@192.168.1.1:/tmp/"
	@echo "  make build-arm64 && sh install.sh arm64"
