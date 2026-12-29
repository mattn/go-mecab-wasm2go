package mecab

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/mattn/go-mecab-wasm2go/internal/engine"
)

// Error numbers of WASI preview 1.
const (
	wasiOK     = 0
	wasiEBADF  = 8
	wasiEIO    = 29
	wasiEINVAL = 28
	wasiENOENT = 44
	wasiEROFS  = 69
	wasiESPIPE = 70
)

// rootFD is the directory every path of the engine is relative to.
const rootFD = 3

// emptyRC is a mecabrc that always exists and is empty. MeCab refuses to
// start without one, even when it is told where the dictionary is.
const emptyRC = "/go-mecab-wasm2go/empty/mecabrc"

// opener opens a file by the name MeCab uses, without the leading slash.
type opener func(name string) (fs.File, error)

// openFS returns an opener of the files in fsys.
func openFS(fsys fs.FS) opener {
	return func(name string) (fs.File, error) {
		return fsys.Open(path.Clean(name))
	}
}

// openOS opens a file of the operating system. wasi-libc drops the leading
// slash of a path. Paths given to New are made absolute, but those written
// in mecabrc may be relative to the current directory.
func openOS(name string) (fs.File, error) {
	if runtime.GOOS == "windows" && filepath.VolumeName(name) != "" {
		return os.Open(name)
	}
	root := "/"
	if runtime.GOOS == "windows" {
		root = "//" // only a UNC path is absolute without a drive
	}
	f, err := os.Open(root + name)
	if errors.Is(err, fs.ErrNotExist) {
		if f, err := os.Open(name); err == nil {
			return f, nil
		}
	}
	if err != nil {
		return nil, err
	}
	return f, nil
}

// exitError is the panic value of an exit() in the engine.
type exitError struct {
	code   int32
	stderr string
}

func (e *exitError) Error() string {
	if e.stderr != "" {
		return e.stderr
	}
	return fmt.Sprintf("exit status %d", e.code)
}

// host is what wasm/wasi.c imports, the part of WASI preview 1 that libmecab
// needs: it opens and reads files, and nothing else.
type host struct {
	mod    *engine.Module
	open   opener
	files  map[int32]fs.File
	stderr []byte // the end of what was written to stderr
}

func (h *host) bytes(p int32) []byte { return h.mod.Memory()[uint32(p):] }

func (h *host) put32(p int32, v uint32) { binary.LittleEndian.PutUint32(h.bytes(p), v) }
func (h *host) put64(p int32, v uint64) { binary.LittleEndian.PutUint64(h.bytes(p), v) }

// iovec returns the i-th buffer of an iovec array.
func (h *host) iovec(iovs, i int32) []byte {
	v := h.bytes(iovs + i*8)
	p := binary.LittleEndian.Uint32(v)
	n := binary.LittleEndian.Uint32(v[4:])
	return h.mod.Memory()[p:][:n]
}

func (h *host) Clock_time_get(_ *engine.Module, id int32, precision int64, p int32) int32 {
	h.put64(p, uint64(time.Now().UnixNano()))
	return wasiOK
}

func (h *host) Environ_get(_ *engine.Module, environ, buf int32) int32 { return wasiOK }

func (h *host) Environ_sizes_get(_ *engine.Module, count, size int32) int32 {
	h.put32(count, 0)
	h.put32(size, 0)
	return wasiOK
}

func (h *host) Fd_close(_ *engine.Module, fd int32) int32 {
	f, ok := h.files[fd]
	if !ok {
		return wasiEBADF
	}
	delete(h.files, fd)
	f.Close()
	return wasiOK
}

func (h *host) Fd_fdstat_get(_ *engine.Module, fd, p int32) int32 {
	var filetype byte
	switch {
	case fd >= 0 && fd < rootFD:
		filetype = 2 // character device
	case fd == rootFD:
		filetype = 3 // directory
	case h.files[fd] != nil:
		filetype = 4 // regular file
	default:
		return wasiEBADF
	}
	b := h.bytes(p)[:24]
	clear(b)
	b[0] = filetype
	h.put64(p+8, ^uint64(0))  // rights
	h.put64(p+16, ^uint64(0)) // rights inherited by opened files
	return wasiOK
}

func (h *host) Fd_fdstat_set_flags(_ *engine.Module, fd, flags int32) int32 { return wasiOK }

func (h *host) Fd_filestat_get(_ *engine.Module, fd, p int32) int32 {
	f, ok := h.files[fd]
	if !ok {
		return wasiEBADF
	}
	st, err := f.Stat()
	if err != nil {
		return wasiEIO
	}
	b := h.bytes(p)[:64]
	clear(b)
	b[16] = 4 // regular file
	if st.IsDir() {
		b[16] = 3
	}
	h.put64(p+24, 1) // links
	h.put64(p+32, uint64(st.Size()))
	return wasiOK
}

func (h *host) Fd_prestat_get(_ *engine.Module, fd, p int32) int32 {
	if fd != rootFD {
		return wasiEBADF
	}
	h.put32(p, 0) // a directory
	h.put32(p+4, 1)
	return wasiOK
}

func (h *host) Fd_prestat_dir_name(_ *engine.Module, fd, p, n int32) int32 {
	if fd != rootFD || n < 1 {
		return wasiEBADF
	}
	h.bytes(p)[0] = '/'
	return wasiOK
}

func (h *host) Fd_read(_ *engine.Module, fd, iovs, n, nread int32) int32 {
	f, ok := h.files[fd]
	if !ok {
		return wasiEBADF
	}
	total := 0
	for i := range n {
		buf := h.iovec(iovs, i)
		m, err := io.ReadFull(f, buf)
		total += m
		if err == io.EOF || err == io.ErrUnexpectedEOF {
			break
		}
		if err != nil {
			return wasiEIO
		}
	}
	h.put32(nread, uint32(total))
	return wasiOK
}

// Map_file puts the content of a file of n bytes at p, the start of a page
// that nothing else uses.
func (h *host) Map_file(_ *engine.Module, fd, p, n int32) int32 {
	f, ok := h.files[fd]
	if !ok {
		return wasiEBADF
	}
	b := h.bytes(p)[:uint32(n)]
	if mapFile(b, f) {
		return wasiOK
	}
	if _, err := io.ReadFull(f, b); err != nil {
		return wasiEIO
	}
	return wasiOK
}

func (h *host) Unmap_file(_ *engine.Module, p, n int32) {
	unmapFile(h.bytes(p)[:uint32(n)])
}

func (h *host) Fd_seek(_ *engine.Module, fd int32, offset int64, whence, p int32) int32 {
	f, ok := h.files[fd]
	if !ok {
		return wasiEBADF
	}
	s, ok := f.(io.Seeker)
	if !ok {
		return wasiESPIPE
	}
	pos, err := s.Seek(offset, int(whence))
	if err != nil {
		return wasiEINVAL
	}
	h.put64(p, uint64(pos))
	return wasiOK
}

func (h *host) Fd_write(_ *engine.Module, fd, iovs, n, nwritten int32) int32 {
	if fd != 1 && fd != 2 {
		return wasiEBADF
	}
	total := 0
	for i := range n {
		buf := h.iovec(iovs, i)
		total += len(buf)
		if fd == 2 {
			h.stderr = append(h.stderr, buf...)
		}
	}
	if over := len(h.stderr) - 4096; over > 0 {
		h.stderr = append(h.stderr[:0], h.stderr[over:]...)
	}
	h.put32(nwritten, uint32(total))
	return wasiOK
}

func (h *host) Path_open(_ *engine.Module, dirfd, dirflags, p, oflags int32, rights, inheriting int64, fdflags, pfd int32) int32 {
	if dirfd != rootFD {
		return wasiEBADF
	}
	const rightWrite = 1 << 6
	if oflags&(1|8) != 0 || rights&rightWrite != 0 { // O_CREAT, O_TRUNC
		return wasiEROFS
	}
	name := goString(h.mod, p)
	var f fs.File
	if name == emptyRC[1:] {
		f = emptyFile{}
	} else {
		var err error
		if f, err = h.open(name); err != nil {
			return wasiENOENT
		}
	}
	fd := int32(rootFD + 1)
	for h.files[fd] != nil {
		fd++
	}
	h.files[fd] = f
	h.put32(pfd, uint32(fd))
	return wasiOK
}

func (h *host) Proc_exit(_ *engine.Module, code int32) {
	panic(&exitError{code: code, stderr: strings.TrimSpace(string(bytes.ToValidUTF8(h.stderr, []byte("?"))))})
}

// emptyFile is the content of emptyRC.
type emptyFile struct{}

func (emptyFile) Read([]byte) (int, error)       { return 0, io.EOF }
func (emptyFile) Seek(int64, int) (int64, error) { return 0, nil }
func (emptyFile) Close() error                   { return nil }
func (emptyFile) Stat() (fs.FileInfo, error)     { return emptyInfo{}, nil }

type emptyInfo struct{}

func (emptyInfo) Name() string       { return "mecabrc" }
func (emptyInfo) Size() int64        { return 0 }
func (emptyInfo) Mode() fs.FileMode  { return 0o444 }
func (emptyInfo) ModTime() time.Time { return time.Time{} }
func (emptyInfo) IsDir() bool        { return false }
func (emptyInfo) Sys() any           { return nil }
