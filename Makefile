.PHONY: build build-all test clean install

BINARY=vradahts
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
COMMIT?=$(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
DATE?=$(shell date -u +%Y-%m-%dT%H:%M:%SZ)
# Google OAuth credentials injected at build time
# Example: GOOGLE_CLIENT_ID=xxx GOOGLE_CLIENT_SECRET=yyy make build
GOOGLE_CLIENT_ID?=
GOOGLE_CLIENT_SECRET?=

LDFLAGS=-s -w \
	-X main.version=$(VERSION) \
	-X main.commit=$(COMMIT) \
	-X main.date=$(DATE) \
	-X github.com/raucheacho/radahts-vault/internal/storage.defaultClientID=$(GOOGLE_CLIENT_ID) \
	-X github.com/raucheacho/radahts-vault/internal/storage.defaultClientSecret=$(GOOGLE_CLIENT_SECRET)

build:
	go build -ldflags "$(LDFLAGS)" -o $(BINARY) .

build-all:
	GOOS=darwin  GOARCH=arm64  go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-darwin-arm64 .
	GOOS=darwin  GOARCH=amd64  go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-darwin-amd64 .
	GOOS=linux   GOARCH=amd64  go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-linux-amd64 .
	GOOS=windows GOARCH=amd64  go build -ldflags "$(LDFLAGS)" -o dist/$(BINARY)-windows-amd64.exe .

test:
	go test ./...

clean:
	rm -rf dist/ $(BINARY)

install:
	go install -ldflags "$(LDFLAGS)" .
