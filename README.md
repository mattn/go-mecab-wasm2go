# go-mecab-wasm2go

[MeCab](https://taku910.github.io/mecab/) in pure Go. No cgo, no libmecab,
one static binary.

libmecab is compiled to WebAssembly with wasi-sdk and then translated to Go
by [wasm2go](https://github.com/goccy/wasm2go). No wasm runtime is
involved at run time: the engine is ordinary Go code, so `CGO_ENABLED=0`
builds and cross-compiles work. There are no dependencies outside the
standard library.

The API follows [github.com/shogo82148/go-mecab](https://github.com/shogo82148/go-mecab),
so a program written for it usually needs only its import changed.

```go
import "github.com/mattn/go-mecab-wasm2go"
```

```go
tagger, err := mecab.New(map[string]string{"output-format-type": "wakati"})
if err != nil {
	log.Fatal(err)
}
defer tagger.Destroy()

s, err := tagger.Parse("すもももももももものうち")
if err != nil {
	log.Fatal(err)
}
fmt.Print(s) // すもも も もも も もも の うち
```

## Dictionary

A compiled dictionary is needed, such as the one of the `mecab-ipadic-utf8`
package. It is found through `mecabrc`, as libmecab does, or named with
`dicdir`. With `dicdir`, no `mecabrc` is needed:

```go
mecab.New(map[string]string{"dicdir": "/var/lib/mecab/dic/ipadic-utf8"})
```

`NewFS` and `NewModelFS` read it from an `fs.FS`. With `go:embed`, the
program and its dictionary are a single file:

```go
//go:embed ipadic
var dic embed.FS

tagger, err := mecab.NewFS(dic, map[string]string{"dicdir": "ipadic"})
```

The directory needs `dicrc`, `sys.dic`, `unk.dic`, `matrix.bin` and
`char.bin`. Mind the license of the dictionary when you distribute it.

This package does not compile dictionaries: use `mecab-dict-index`.

## Differences from go-mecab

- **The dictionary is mapped from its files only on 64-bit Linux and macOS**,
  and only from files of the operating system: with `New`, `NewModel` or an
  `os.DirFS`. From another `fs.FS`, such as an `embed.FS`, and on other
  systems it is read into memory, about 60 MB for each `New` or `NewModel`
  with the IPA dictionary. Parsers made by `Model.NewMeCab` share it.
- **Call `Destroy`.** The garbage collector does not see how large the memory
  of a model is. It is released with the model and everything made from it. A
  `Node` can not be used after that.
- **Parsers of one model take turns.** They are safe to use from multiple
  goroutines, but to parse in parallel, make a model for each.
- **`SetRequestType` replaces the request type.** go-mecab adds to it.
- **`Swap` leaves the other model usable.**

## Performance

Linux amd64, Ryzen 7 7735HS, IPA dictionary:

| | go-mecab (cgo) | go-mecab-wasm2go |
|---|---|---|
| Parse, `testdata/text.txt` | 190 µs | 193 µs |
| ParseToNode, こんにちは世界 | 2.1 µs | 2.2 µs |
| New | 0.2 ms | 0.8 ms |

`New` takes longer where the dictionary is read, not mapped.

## Building the engine

`internal/engine` is generated. To regenerate it, on Linux amd64:

```sh
make engine
```

`wasm/build.sh` downloads wasi-sdk and MeCab into `build/` and links
`build/mecab.wasm` with the functions of `wasm/exports.txt` exported.
`make engine` then translates it with wasm2go.

## License

The Go code of this repository is under the [MIT license](LICENSE). It
follows the API of [go-mecab](https://github.com/shogo82148/go-mecab),
Copyright (c) 2020 Ichinose Shogo, which is under the MIT license, too.

The engine in `internal/engine` is not: it is translated from MeCab and the
C and C++ libraries it is linked with, under their own licenses. MeCab is
Copyright (c) 2001-2008, Taku Kudo and Copyright (c) 2004-2008, Nippon
Telegraph and Telephone Corporation. Of its three licenses, GPL, LGPL and
BSD, this repository uses it under the BSD license.

A program that uses this package contains all of them. See
[THIRD-PARTY.md](THIRD-PARTY.md) for the list, and [licenses](licenses) for
the texts to distribute with it.

Dictionaries are not part of this repository and have their own licenses.
