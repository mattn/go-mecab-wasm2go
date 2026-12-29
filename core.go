package mecab

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/mattn/go-mecab-wasm2go/internal/engine"
)

// Error is an error of MeCab.
type Error struct {
	err string
}

func (e *Error) Error() string {
	return e.err
}

// core is an instance of the engine with one loaded model. It has a linear
// memory of its own, that holds the dictionary and all taggers and lattices
// made from the model. The memory is not Go memory, where the engine can map
// it: the garbage collector releases it with the core, but does not see how
// large it is. So it is released as soon as nothing uses it.
type core struct {
	mu     sync.Mutex // the engine is single threaded
	mod    *engine.Module
	model  int32
	users  int   // the Model, taggers and lattices that use it
	broken error // set once the engine trapped or exited, or is released
}

var errReleased = &Error{err: "mecab: used after Destroy"}

// retain adds a user. It fails if the last one is gone.
func (c *core) retain() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.broken != nil {
		return c.broken
	}
	c.users++
	return nil
}

// release removes a user, and the memory with the last one.
func (c *core) release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.users--
	if c.users == 0 {
		c.broken = errReleased
		c.mod.ReleaseMemory()
	}
}

// do runs f with the engine locked. An engine that traps is left in an
// unknown state, so it is not used again.
func (c *core) do(f func(m *engine.Module) error) (err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.broken != nil {
		return c.broken
	}
	defer func() {
		if r := recover(); r != nil {
			c.broken = &Error{err: fmt.Sprintf("mecab: engine stopped: %v", r)}
			err = c.broken
		}
	}()
	return f(c.mod)
}

// must is do for the functions that have no error to return.
func (c *core) must(f func(m *engine.Module)) {
	if err := c.do(func(m *engine.Module) error { f(m); return nil }); err != nil {
		panic(err)
	}
}

// newCore loads a model. The caller is its first user.
func newCore(open opener, args []string) (*core, error) {
	h := &host{open: open, files: map[int32]fs.File{}}
	c := &core{mod: engine.New(h), users: 1}
	h.mod = c.mod
	err := c.do(func(m *engine.Module) error {
		m.Initialize()
		argv := m.Malloc(int32(4 * len(args)))
		if argv == 0 {
			return errNoMemory
		}
		defer m.Free(argv)
		for i, arg := range args {
			p, err := newCString(m, arg)
			if err != nil {
				return err
			}
			defer m.Free(p)
			binary.LittleEndian.PutUint32(m.Memory()[uint32(argv)+uint32(4*i):], uint32(p))
		}
		c.model = m.MecabModelNew(int32(len(args)), argv)
		if c.model == 0 {
			return lastError(m)
		}
		return nil
	})
	for _, f := range h.files {
		f.Close()
	}
	clear(h.files)
	if err != nil {
		c.release()
		return nil, err
	}
	return c, nil
}

var errNoMemory = &Error{err: "mecab: out of memory"}

// newCString copies s into the engine, with a NUL at the end.
func newCString(m *engine.Module, s string) (int32, error) {
	if uint64(len(s)) >= math.MaxInt32 {
		return 0, errNoMemory
	}
	p := m.Malloc(int32(len(s) + 1))
	if p == 0 {
		return 0, errNoMemory
	}
	b := m.Memory()[uint32(p):]
	copy(b, s)
	b[len(s)] = 0
	return p, nil
}

// goString returns a copy of the NUL terminated string at p.
func goString(m *engine.Module, p int32) string {
	if p == 0 {
		return ""
	}
	b := m.Memory()[uint32(p):]
	return string(b[:bytes.IndexByte(b, 0)])
}

func lastError(m *engine.Module) error {
	if s := goString(m, m.MecabStrerror(0)); s != "" {
		return &Error{err: s}
	}
	return &Error{err: "mecab: unknown error"}
}

// cmdline builds the arguments of MeCab. --allocate-sentence makes it keep
// a copy of its input.
func cmdline(args map[string]string) []string {
	opts := []string{"mecab", "--allocate-sentence"}
	for k, v := range args {
		if v != "" {
			opts = append(opts, "--"+k+"="+v)
		} else {
			opts = append(opts, "--"+k)
		}
	}
	return opts
}

// openCore loads the dictionary that args and mecabrc name.
func openCore(args map[string]string) (*core, error) {
	opts := make(map[string]string, len(args)+1)
	for k, v := range args {
		switch k {
		case "rcfile", "dicdir":
			v = absPath(v)
		case "userdic":
			files := strings.Split(v, ",")
			for i := range files {
				files[i] = absPath(files[i])
			}
			v = strings.Join(files, ",")
		}
		opts[k] = v
	}
	if opts["rcfile"] == "" {
		rc := findRC()
		if rc == "" {
			if opts["dicdir"] == "" {
				return nil, &Error{err: "mecab: mecabrc is not found: set rcfile or dicdir"}
			}
			rc = emptyRC
		}
		opts["rcfile"] = rc
	}
	return newCore(openOS, cmdline(opts))
}

// openCoreFS loads the dictionary from fsys.
func openCoreFS(fsys fs.FS, args map[string]string) (*core, error) {
	if fsys == nil {
		return nil, errors.New("mecab: nil fs.FS")
	}
	opts := make(map[string]string, len(args)+2)
	for k, v := range args {
		opts[k] = v
	}
	if opts["rcfile"] == "" {
		opts["rcfile"] = emptyRC
		if opts["dicdir"] == "" {
			opts["dicdir"] = "."
		}
	}
	return newCore(openFS(fsys), cmdline(opts))
}

// absPath makes a path absolute, with slashes. MeCab splits paths at
// slashes, and has no current directory.
func absPath(p string) string {
	if p == "" || strings.HasPrefix(p, "$(rcpath)") {
		return p
	}
	if abs, err := filepath.Abs(p); err == nil {
		p = abs
	}
	return filepath.ToSlash(p)
}

// findRC looks for mecabrc: first where libmecab does, then where the
// packages of MeCab put it.
func findRC() string {
	if home, err := os.UserHomeDir(); err == nil {
		if rc := filepath.Join(home, ".mecabrc"); isFile(rc) {
			return absPath(rc)
		}
	}
	if rc := os.Getenv("MECABRC"); rc != "" {
		return absPath(rc)
	}
	for _, rc := range []string{
		"/usr/local/etc/mecabrc",
		"/opt/homebrew/etc/mecabrc",
		"/etc/mecabrc",
		`C:\Program Files\MeCab\etc\mecabrc`,
		`C:\Program Files (x86)\MeCab\etc\mecabrc`,
	} {
		if isFile(rc) {
			return absPath(rc)
		}
	}
	return ""
}

func isFile(name string) bool {
	st, err := os.Stat(name)
	return err == nil && !st.IsDir()
}
