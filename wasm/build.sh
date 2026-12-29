#!/bin/sh
# build.sh builds libmecab into build/mecab.wasm, a wasm32-wasip1 reactor
# that exports the functions of wasm/exports.txt.
#
# It downloads wasi-sdk and MeCab into build/ the first time.
set -eu
# The order of the objects, and so the output, depends on the locale.
export LC_ALL=C

WASI_SDK_VERSION=${WASI_SDK_VERSION:-34}
MECAB_COMMIT=${MECAB_COMMIT:-61b90ba6e669dc2d7d533d4a80d206f3b31d52b1}

ROOT=$(cd "$(dirname "$0")/.." && pwd)
B=$ROOT/build
W=$B/wasi-sdk-$WASI_SDK_VERSION.0-x86_64-linux
M=$B/mecab-$MECAB_COMMIT
mkdir -p "$B"
# A module of its own keeps the Go files of the downloads out of ./...
[ -f "$B/go.mod" ] || printf 'module build\n' > "$B/go.mod"

if [ ! -d "$W" ]; then
	curl -fsSL "https://github.com/WebAssembly/wasi-sdk/releases/download/wasi-sdk-$WASI_SDK_VERSION/wasi-sdk-$WASI_SDK_VERSION.0-x86_64-linux.tar.gz" | tar xz -C "$B"
fi
if [ ! -d "$M" ]; then
	rm -rf "$M.tmp"
	git init -q "$M.tmp"
	git -C "$M.tmp" fetch -q --depth 1 https://github.com/taku910/mecab.git "$MECAB_COMMIT"
	git -C "$M.tmp" checkout -q FETCH_HEAD
	git -C "$M.tmp" apply "$ROOT/wasm/mmap.patch"
	mv "$M.tmp" "$M"
fi

SRC=$M/mecab/src
OBJ=$B/obj
rm -rf "$OBJ"
mkdir -p "$OBJ"

# MeCab writes __FILE__ into its error messages: -ffile-prefix-map leaves
# the name of the file only, whatever directory this is built in.
# What configure would find. No HAVE_GETENV: mecab.go looks for mecabrc.
# No HAVE_MMAP: WASI has none, dictionaries are read into memory.
CXX="$W/bin/clang++ --target=wasm32-wasip1 -std=c++11 -O2 -fno-exceptions -w -I$SRC
	-ffile-prefix-map=$SRC/=
	-DDIC_VERSION=102 -DVERSION=\"0.996\" -DPACKAGE=\"mecab\" -DMECAB_DEFAULT_RC=\"/etc/mecabrc\"
	-DHAVE_STDINT_H -DHAVE_FCNTL_H -DHAVE_STRING_H -DHAVE_UNISTD_H
	-DHAVE_SYS_TYPES_H -DHAVE_SYS_STAT_H -DHAVE_DIRENT_H"

# libmecab_la_SOURCES of src/Makefile.am. The linker drops the training
# and dictionary compiling code, which no export reaches.
pids=
for f in viterbi tagger utils eval iconv_utils dictionary_rewriter \
	dictionary_generator dictionary_compiler context_id connector \
	nbest_generator writer string_buffer param tokenizer char_property \
	dictionary feature_index lbfgs learner_tagger learner libmecab; do
	$CXX -c "$SRC/$f.cpp" -o "$OBJ/$f.o" &
	pids="$pids $!"
done
$CXX -c "$ROOT/wasm/layout.cpp" -o "$OBJ/layout.o" &
pids="$pids $!"
"$W/bin/clang" --target=wasm32-wasip1 -O2 -Wall -c "$ROOT/wasm/wasi.c" -o "$OBJ/wasi.o" &
pids="$pids $!"
for p in $pids; do wait "$p"; done

WRAP=$(sed -n 's/.*__wrap___wasi_\([a-z_]*\)(.*/\1/p; s/^HOST([^,]*, \([a-z_]*\),.*/\1/p' "$ROOT/wasm/wasi.c" | sed 's/^/-Wl,--wrap=__wasi_/' | tr '\n' ' ')
EXPORTS=$(sed 's/^/-Wl,--export=/' "$ROOT/wasm/exports.txt" | tr '\n' ' ')
$W/bin/clang++ --target=wasm32-wasip1 -mexec-model=reactor -O2 -fno-exceptions \
	-o "$B/mecab.wasm" "$OBJ"/*.o $EXPORTS $WRAP -Wl,--strip-debug -Wl,-z,stack-size=1048576
ls -l "$B/mecab.wasm"
