BINARY      := url-shortener
VERSION     ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS     := -s -w -X main.version=$(VERSION)
GOBIN       := $(CURDIR)/bin

GOLANGCI_LINT_VERSION := v2.16.0

.PHONY: all build test cover lint release clean

all: lint test build

build:
	mkdir -p bin
	CGO_ENABLED=1 go build -trimpath -ldflags "$(LDFLAGS)" -o $(GOBIN)/$(BINARY) .

test:
	go test -race -count=1 ./...

cover:
	go test -race -count=1 -covermode=atomic -coverprofile=coverage.out ./...
	go tool cover -func=coverage.out

lint: $(GOBIN)/golangci-lint
	$(GOBIN)/golangci-lint run ./...

$(GOBIN)/golangci-lint:
	mkdir -p $(GOBIN)
	GOBIN=$(GOBIN) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

release:
	mkdir -p dist
	CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "$(LDFLAGS)" \
		-o dist/$(BINARY)-$(VERSION)-linux-amd64 .
	cd dist && sha256sum $(BINARY)-$(VERSION)-linux-amd64 > checksums.txt

clean:
	rm -rf $(GOBIN) dist
