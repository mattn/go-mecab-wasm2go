# Third-party software

The Go files in the root directory follow the API of go-mecab, and take
their documentation comments and type definitions from it:

| Component | License | Text |
|---|---|---|
| [go-mecab](https://github.com/shogo82148/go-mecab), Copyright (c) 2020 Ichinose Shogo | MIT | [go-mecab.txt](licenses/go-mecab.txt) |

`internal/engine` is generated from `build/mecab.wasm`, which is compiled
from the following software. Each keeps its own license.

| Component | License | Text |
|---|---|---|
| [MeCab](https://github.com/taku910/mecab), Copyright (c) 2001-2008, Taku Kudo, Copyright (c) 2004-2008, Nippon Telegraph and Telephone Corporation | BSD-3-Clause, chosen from GPL, LGPL and BSD | [mecab.txt](licenses/mecab.txt) |
| [wasi-libc](https://github.com/WebAssembly/wasi-libc) | Apache-2.0 WITH LLVM-exception, Apache-2.0 or MIT | [wasi-libc.txt](licenses/wasi-libc.txt) |
| musl, in wasi-libc | MIT | [musl.txt](licenses/musl.txt) |
| cloudlibc, in wasi-libc | BSD-2-Clause | [cloudlibc.txt](licenses/cloudlibc.txt) |
| dlmalloc, in wasi-libc | CC0-1.0 | |
| [libc++, libc++abi and compiler-rt](https://github.com/llvm/llvm-project), of wasi-sdk 34 | Apache-2.0 WITH LLVM-exception | [llvm.txt](licenses/llvm.txt) |

The runtime code that wasm2go generates with the engine is under the license
of [wasm2go](https://github.com/ncruces/wasm2go), MIT:
[wasm2go.txt](licenses/wasm2go.txt).

`wasm/mmap.patch` changes MeCab, and is under the license of MeCab.

No dictionary is in this repository. Dictionaries have licenses of their own.
