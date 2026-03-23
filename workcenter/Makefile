BINARY_DIR := dist
GOOS_TARGET := linux
GOARCH_TARGET := arm64

.PHONY: build build-local test lint docker clean help

## build: Compile both binaries for linux/arm64
build:
	CGO_ENABLED=0 GOOS=$(GOOS_TARGET) GOARCH=$(GOARCH_TARGET) go build -o $(BINARY_DIR)/workcenter ./cmd/workcenter
	CGO_ENABLED=0 GOOS=$(GOOS_TARGET) GOARCH=$(GOARCH_TARGET) go build -o $(BINARY_DIR)/dashboard ./cmd/dashboard

## build-local: Compile both binaries for host architecture
build-local:
	go build -o $(BINARY_DIR)/workcenter ./cmd/workcenter
	go build -o $(BINARY_DIR)/dashboard ./cmd/dashboard

## test: Run all tests
test:
	go test ./...

## lint: Run go vet
lint:
	go vet ./...

## docker: Build docker image
docker:
	docker build -t workcenter:latest .

## clean: Remove build artifacts
clean:
	rm -rf $(BINARY_DIR)

## help: List targets
help:
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## //'
