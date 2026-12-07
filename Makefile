.PHONY: all rust go build test test-rust test-go install clean

BINARY := ytc
RUST_DIR := rust/ytcore
RUST_LIB := $(RUST_DIR)/target/release/libytcore.a
UNAME_S := $(shell uname -s)

all: build

rust:
	cd $(RUST_DIR) && cargo build --release
ifeq ($(UNAME_S),Linux)
	objcopy --remove-section=.llvmbc --remove-section=.llvmcmd $(RUST_LIB)
endif

go: rust
	CGO_ENABLED=1 go build -trimpath -ldflags="-s -w" -o $(BINARY) ./cmd/ytc

build: go

test-rust:
	cd $(RUST_DIR) && cargo test

test-go: rust
	CGO_ENABLED=1 go test -v ./...

test: test-rust test-go

install: build
	install -Dm755 $(BINARY) $(HOME)/.local/bin/$(BINARY)

clean:
	rm -f $(BINARY)
	cd $(RUST_DIR) && cargo clean
