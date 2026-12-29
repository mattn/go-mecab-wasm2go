//go:build (linux || darwin) && (amd64 || arm64 || riscv64 || loong64 || ppc64le)

package mecab

import (
	"io/fs"
	"os"
	"syscall"
	"unsafe"
)

// On these systems the memory of the engine is a mapping, which never moves.
// So a part of it can be a mapping of a file: a dictionary is then read as
// far as it is used, and shared with everything else that maps it.

// mapFile maps the file f over b. It reports false, and changes nothing, if
// it cannot.
func mapFile(b []byte, f fs.File) bool {
	file, ok := f.(*os.File)
	if !ok || len(b) < os.Getpagesize() {
		return false
	}
	conn, err := file.SyscallConn()
	if err != nil {
		return false
	}
	mapped := false
	err = conn.Control(func(fd uintptr) {
		mapped = mapFixed(b, syscall.MAP_PRIVATE, fd)
	})
	return err == nil && mapped
}

// unmapFile replaces what mapFile mapped with memory of its own.
func unmapFile(b []byte) {
	if len(b) >= os.Getpagesize() && !mapFixed(b, syscall.MAP_PRIVATE|syscall.MAP_ANON, ^uintptr(0)) {
		panic("mecab: cannot unmap a dictionary")
	}
}

func mapFixed(b []byte, flags int, fd uintptr) bool {
	addr := uintptr(unsafe.Pointer(unsafe.SliceData(b)))
	if addr%uintptr(os.Getpagesize()) != 0 {
		return false
	}
	_, _, errno := syscall.Syscall6(syscall.SYS_MMAP, addr, uintptr(len(b)),
		syscall.PROT_READ|syscall.PROT_WRITE, uintptr(flags|syscall.MAP_FIXED), fd, 0)
	return errno == 0
}
