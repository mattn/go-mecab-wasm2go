# The engine is libmecab, built to wasm by wasm/build.sh and translated
# to Go by wasm2go into internal/engine.

WASM2GO_VERSION ?= v0.9.1

ENGINE_IMPORT := github.com/mattn/go-mecab-wasm2go/internal/engine

.PHONY: all wasm engine test bench clean

all: engine

wasm:
	./wasm/build.sh

# Makefile holds the version to install.
build/bin/wasm2go: Makefile
	mkdir -p build/bin
	GOBIN=$(CURDIR)/build/bin go install github.com/goccy/wasm2go/cmd/wasm2go@$(WASM2GO_VERSION)

engine: wasm build/bin/wasm2go
	rm -rf build/engine
	mkdir build/engine
	./build/bin/wasm2go -pure -i build/mecab.wasm -o build/engine/engine.go \
		-pkg engine -import $(ENGINE_IMPORT)
	rm -rf internal/engine
	mv build/engine internal/engine

test:
	go test ./...

bench:
	go test -run '^$$' -bench . ./...

clean:
	rm -rf build
