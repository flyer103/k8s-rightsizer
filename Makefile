.PHONY: all build install clean test fmt vet

BINARY_NAME=k8s-rightsizer
GO=go
GOFLAGS=-v

all: fmt vet build

build:
	$(GO) build $(GOFLAGS) -o bin/$(BINARY_NAME) ./cmd

install: build
	cp bin/$(BINARY_NAME) /usr/local/bin/

clean:
	rm -rf bin/
	$(GO) clean

test:
	$(GO) test -v ./...

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

# Build for multiple platforms
build-all:
	GOOS=linux GOARCH=amd64 $(GO) build -o bin/$(BINARY_NAME)-linux-amd64 ./cmd
	GOOS=darwin GOARCH=amd64 $(GO) build -o bin/$(BINARY_NAME)-darwin-amd64 ./cmd
	GOOS=darwin GOARCH=arm64 $(GO) build -o bin/$(BINARY_NAME)-darwin-arm64 ./cmd
	GOOS=windows GOARCH=amd64 $(GO) build -o bin/$(BINARY_NAME)-windows-amd64.exe ./cmd

# Release
VERSION=$(shell git describe --tags --always --dirty)
release: build-all
	tar -czf releases/$(BINARY_NAME)-$(VERSION)-linux-amd64.tar.gz -C bin $(BINARY_NAME)-linux-amd64
	tar -czf releases/$(BINARY_NAME)-$(VERSION)-darwin-amd64.tar.gz -C bin $(BINARY_NAME)-darwin-amd64
	tar -czf releases/$(BINARY_NAME)-$(VERSION)-darwin-arm64.tar.gz -C bin $(BINARY_NAME)-darwin-arm64
	zip -j releases/$(BINARY_NAME)-$(VERSION)-windows-amd64.zip bin/$(BINARY_NAME)-windows-amd64.exe

# Docker
docker-build:
	docker build -t $(BINARY_NAME):latest .

# Install dependencies
deps:
	$(GO) mod download
	$(GO) mod tidy
