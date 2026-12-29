//go:build !((linux || darwin) && (amd64 || arm64 || riscv64 || loong64 || ppc64le))

package mecab

import "io/fs"

// mapFile reports false: the memory of the engine is Go memory here, and
// dictionaries are read into it.
func mapFile([]byte, fs.File) bool { return false }

func unmapFile([]byte) {}
