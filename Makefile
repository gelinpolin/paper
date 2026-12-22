# Paper build and verification targets. POSIX sh compatible.
GO ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
VERSION := $(patsubst v%,%,$(VERSION))
BINARY ?= paper
PREFIX ?= /usr/local
BINDIR ?= $(PREFIX)/bin
DESTDIR ?=
DIST_DIR ?= dist
TARGETS ?= linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64 windows/arm64

LDFLAGS := -s -w -X main.version=$(VERSION) -X github.com/egoist/mygo.production=1

.PHONY: all build test fmt fmt-check vet race install uninstall dist clean

all: build

build:
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags "$(LDFLAGS)" -o $(BINARY) .

test:
	$(GO) test -count=1 ./...

fmt:
	$(GO) fmt ./...

fmt-check:
	@out="$$(gofmt -l .)"; test -z "$$out" || { echo "$$out"; exit 1; }

vet:
	$(GO) vet ./...

race:
	$(GO) test -race -count=1 ./...

install: build
	install -d "$(DESTDIR)$(BINDIR)"
	install -m 0755 $(BINARY) "$(DESTDIR)$(BINDIR)/$(BINARY)"

uninstall:
	rm -f "$(DESTDIR)$(BINDIR)/$(BINARY)"

dist:
	VERSION="$(VERSION)" OUT_DIR="$(DIST_DIR)" TARGETS="$(TARGETS)" sh scripts/build.sh

clean:
	rm -f $(BINARY)
	rm -rf $(DIST_DIR)
