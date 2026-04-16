VERSION   ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS   := -ldflags "-X main.version=$(VERSION)"
BIN       := gw
INSTALL   := $(HOME)/.local/bin

.PHONY: build install test lint clean

build:
	go build $(LDFLAGS) -o $(BIN) ./cmd/gw

install: build
	mkdir -p $(INSTALL)
	cp $(BIN) $(INSTALL)/$(BIN)

test:
	go test -race -count=1 ./...

lint:
	golangci-lint run ./...

clean:
	rm -f $(BIN)
	go clean -testcache
