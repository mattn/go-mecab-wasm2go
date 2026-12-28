# The engine is libmecab, built to wasm by wasm/build.sh and translated
# to Go by wasm2go into internal/engine.

WASM2GO_VERSION ?= v0.5.0

.PHONY: all wasm engine test bench clean

all: engine

wasm:
	./wasm/build.sh

# Makefile holds the version to install.
build/bin/wasm2go: Makefile
	mkdir -p build/bin
	GOBIN=$(CURDIR)/build/bin go install github.com/ncruces/wasm2go@$(WASM2GO_VERSION)

engine: wasm build/bin/wasm2go
	./build/bin/wasm2go -unsafe -pkg engine -o build/engine.go build/mecab.wasm
	mv build/engine.go internal/engine/engine.go

test:
	go test ./...

bench:
	go test -run '^$$' -bench . ./...

clean:
	rm -rf build
