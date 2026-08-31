# whyrun Makefile — zero third-party Go dependencies required.

BINARY   := whyrun
VERSION  ?= v1.0.0
COMMIT   ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
LDFLAGS  := -s -w -X main.version=$(VERSION) -X main.commit=$(COMMIT)

.PHONY: all fmt vet test build release clean tidy

all: fmt vet test build

fmt:
	gofmt -w .

vet:
	go vet ./...

test:
	go test -race -cover ./...

build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o dist/$(BINARY) .

release:
	bash build.sh $(VERSION)

clean:
	rm -rf dist
