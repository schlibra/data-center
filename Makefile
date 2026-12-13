APP_NAME	?= data-center
SRC_DIR		?= .
OUTPUT_DIR	?= build

VERSION		?= $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT      ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_TIME  ?= $(shell date -u '+%Y-%m-%d_%H:%M:%S')
GOOS		?= $(shell go env GOOS)

UPX_LEVEL	?= 9

LDFLAGS     := -s -w \
               -X 'main.Version=$(VERSION)' \
               -X 'main.GitCommit=$(COMMIT)' \
               -X 'main.BuildTime=$(BUILD_TIME)'

.PHONY: all build-all run-backend run-frontend

all: clean prepare build-all

build-all: linux windows darwin

linux: linux-amd64 linux-386 linux-arm64 linux-arm

windows: windows-amd64 windows-386 windows-arm64

darwin: darwin-amd64 darwin-arm64 darwin-universal

prepare: make-dir build-frontend install-swaggo build-docs

run:
	@$(MAKE) -j2 run-frontend run-backend

run-frontend:
	@yarn dev --host

run-backend:
	@go run . run

make-dir:
	@mkdir -p $(OUTPUT_DIR)

install-swaggo:
	go install github.com/swaggo/swag/cmd/swag@latest

build-docs:
	swag init -g main.go -o docs

build-frontend:
	@yarn install
	@yarn build

define build-bin
	@echo "Building $(APP_NAME)-$(1)-$(2)";\
	if [ "$(1)" = "windows" ]; then\
		EXT=.exe;\
	else\
		EXT=;\
	fi;\
	if [ "$(1)" = "darwin" ]; then\
		ORIG_NAME=;\
	else\
		ORIG_NAME=-original;\
	fi;\
	echo "    Building original binary";\
	CGO_ENABLED=0 GOOS=$(1) GOARCH=$(2) go build -ldflags "$(LDFLAGS)" -o $(OUTPUT_DIR)/$(APP_NAME)-$(1)-$(2)$$ORIG_NAME$$EXT $(SRC_DIR);\
	if [ "$(1)" != "darwin" ]; then\
		echo "    Building upx binary";\
		upx -q -$(UPX_LEVEL) $(OUTPUT_DIR)/$(APP_NAME)-$(1)-$(2)-original$$EXT -o $(OUTPUT_DIR)/$(APP_NAME)-$(1)-$(2)$$EXT $$UPX_FLAG;\
		echo "    Cleaning up original binary";\
		rm -vf $(OUTPUT_DIR)/$(APP_NAME)-$(1)-$(2)-original$$EXT;\
	fi;
endef

linux-amd64:
	$(call build-bin,linux,amd64)

linux-arm64:
	$(call build-bin,linux,arm64)

linux-386:
	$(call build-bin,linux,386)

linux-arm:
	$(call build-bin,linux,arm)

windows-amd64:
	$(call build-bin,windows,amd64)

windows-386:
	$(call build-bin,windows,386)

windows-arm64:
	$(call build-bin,windows,arm64)

darwin-amd64:
	$(call build-bin,darwin,amd64)

darwin-arm64:
	$(call build-bin,darwin,arm64)

darwin-universal:
	@if [ "$(GOOS)" = "darwin" ]; then\
		lipo -create -output $(OUTPUT_DIR)/data-center-darwin-universal $(OUTPUT_DIR)/data-center-darwin-arm64 $(OUTPUT_DIR)/data-center-darwin-amd64;\
	else\
		echo "Not darwin, skip universal";\
	fi;

clean:
	@echo "Cleaning up"
	@rm -rf $(OUTPUT_DIR)
	@rm -rf $(SRC_DIR)/dist