# Простой Makefile для быстрого старта
APP_NAME = duratory
BUILD_DIR = ./bin
VERSION = $(shell git describe --tags 2>/dev/null || echo "0.1.0")

# Определение ОС
UNAME_S := $(shell uname -s)
UNAME_M := $(shell uname -m)

# Установка переменных для сборки
ifeq ($(UNAME_S),Linux)
    OS = linux
    BINARY_EXT = 
endif
ifeq ($(UNAME_S),Darwin)
    OS = darwin
    BINARY_EXT = 
endif
ifeq ($(UNAME_S),Windows_NT)
    OS = windows
    BINARY_EXT = .exe
endif

# Определение архитектуры
ifeq ($(UNAME_M),x86_64)
    ARCH = amd64
else ifeq ($(UNAME_M),aarch64)
    ARCH = arm64
else ifeq ($(UNAME_M),arm64)
    ARCH = arm64
else
    ARCH = $(UNAME_M)
endif

.PHONY: all build clean test run deps tidy check-go install help

all: build

check-go: clean
	@if ! command -v go &> /dev/null; then \
		echo "Error: Go is not installed"; \
		exit 1; \
	fi

deps: check-go
	go mod download

tidy: check-go
	go mod tidy

build: check-go
	@echo "Building $(APP_NAME) v$(VERSION) for $(OS)/$(ARCH)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME)$(BINARY_EXT) \
		-ldflags="-X main.Version=$(VERSION) -s -w" \
		./cmd/duratory/main.go

run: check-go
	go run ./cmd/duratory/main.go

install: build
	@echo "Installing to $(GOPATH)/bin..."
	@cp $(BUILD_DIR)/$(APP_NAME)$(BINARY_EXT) $(GOPATH)/bin/$(APP_NAME)$(BINARY_EXT)

clean:
	rm -rf $(BUILD_DIR)

help:
	@echo "$(APP_NAME) Makefile"
	@echo "Usage:"
	@echo "  make deps      - Download dependencies"
	@echo "  make tidy      - Clean up go.mod"
	@echo "  make build     - Build for current platform ($(OS)/$(ARCH))"
	@echo "  make run       - Run application"
	@echo "  make install   - Install to GOPATH/bin"
	@echo "  make clean     - Clean binaries"
	@echo "  make help      - Show this help"
	@echo ""
	@echo "Version: $(VERSION)"