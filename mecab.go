// Package mecab is MeCab, the Japanese morphological analyzer, in pure Go.
//
// libmecab is compiled to WebAssembly and translated to Go, so neither cgo
// nor an installed libmecab is needed. A dictionary is: one that is
// installed for MeCab, or one in an [io/fs.FS].
//
// The API follows github.com/shogo82148/go-mecab.
package mecab

import (
	"errors"
	"io/fs"
	"runtime"
	"sync"

	"github.com/mattn/go-mecab-wasm2go/internal/engine"
)

var errMeCabNotAvailable = errors.New("mecab: mecab is not available")

type mecab struct {
	mu    sync.Mutex // guards the fields below
	model *model     // the model it follows after Swap, or nil
	c     *core      // nil after Destroy
	ptr   int32
	err   error // of the last parse
}

func newMeCab(c *core, md *model) (MeCab, error) {
	t := &mecab{model: md}
	if err := t.attach(c); err != nil {
		return MeCab{}, err
	}
	runtime.SetFinalizer(t, (*mecab).destroy)
	return MeCab{m: t}, nil
}

// attach creates the tagger in c.
func (t *mecab) attach(c *core) error {
	return c.do(func(m *engine.Module) error {
		p := m.MecabModelNewTagger(c.model)
		if p == 0 {
			return lastError(m)
		}
		c.users++
		t.c, t.ptr = c, p
		return nil
	})
}

func (t *mecab) destroy() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.detach()
}

func (t *mecab) detach() {
	if t.c != nil {
		c, p := t.c, t.ptr
		// An error means that the engine is gone, and the tagger with it.
		_ = c.do(func(m *engine.Module) error { m.MecabDestroy(p); return nil })
		c.release()
	}
	t.c, t.ptr = nil, 0
}

// current returns the engine and the tagger to parse with. When the model
// was swapped it makes a new tagger.
func (t *mecab) current() (*core, int32, error) {
	if t.c == nil {
		panic(errMeCabNotAvailable)
	}
	if t.model != nil {
		if c := t.model.c.Load(); c != nil && c != t.c {
			old, p := t.c, t.ptr
			if err := t.attach(c); err == errReleased {
				return t.c, t.ptr, nil // swapped again meanwhile
			} else if err != nil {
				return nil, 0, err
			}
			_ = old.do(func(m *engine.Module) error { m.MecabDestroy(p); return nil })
			old.release()
		}
	}
	return t.c, t.ptr, nil
}

// parse calls f with the tagger and a copy of s in the engine.
func (t *mecab) parse(s string, f func(c *core, m *engine.Module, tagger, input int32) bool) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	c, tagger, err := t.current()
	if err == nil {
		err = c.do(func(m *engine.Module) error {
			input, err := newCString(m, s)
			if err != nil {
				return err
			}
			defer m.Free(input)
			if !f(c, m, tagger, input) {
				if msg := goString(m, m.MecabStrerror(tagger)); msg != "" {
					return &Error{err: msg}
				}
				return &Error{err: "mecab: cannot parse"}
			}
			return nil
		})
	}
	t.err = err
	return err
}

// MeCab is a morphological parser.
type MeCab struct {
	m *mecab
}

// New returns new MeCab parser.
//
// The keys of args are the long options of the mecab command, such as
// "dicdir", "userdic", "rcfile" and "output-format-type". The value of an
// option that takes none is "".
//
// Each parser made by New loads the dictionary into its own memory. To have
// several parsers of one dictionary, use [NewModel] and [Model.NewMeCab].
func New(args map[string]string) (MeCab, error) {
	c, err := openCore(args)
	if err != nil {
		return MeCab{}, err
	}
	defer c.release()
	return newMeCab(c, nil)
}

// NewFS is like [New] but reads the dictionary, and all other files, from
// fsys. "dicdir" is a directory in fsys, and its root by default.
func NewFS(fsys fs.FS, args map[string]string) (MeCab, error) {
	c, err := openCoreFS(fsys, args)
	if err != nil {
		return MeCab{}, err
	}
	defer c.release()
	return newMeCab(c, nil)
}

// Destroy frees the MeCab parser.
func (m MeCab) Destroy() {
	runtime.SetFinalizer(m.m, nil) // clear the finalizer
	m.m.destroy()
}

// Parse parses the string and returns the result as string.
func (m MeCab) Parse(s string) (string, error) {
	var result string
	err := m.m.parse(s, func(c *core, mod *engine.Module, tagger, input int32) bool {
		p := mod.MecabSparseTostr2(tagger, input, int32(len(s)))
		if p == 0 {
			return false
		}
		result = goString(mod, p)
		return true
	})
	return result, err
}

// ParseToString is alias of [MeCab.Parse].
func (m MeCab) ParseToString(s string) (string, error) {
	return m.Parse(s)
}

// ParseLattice parses the sentence of the lattice and stores the result in
// the lattice.
// ParseLattice is safe for concurrent use by multiple goroutines.
// Create a lattice for each goroutine.
func (m MeCab) ParseLattice(lattice Lattice) error {
	lattice.l.check()
	m.m.mu.Lock()
	defer m.m.mu.Unlock()
	c, tagger, err := m.m.current()
	if err == nil {
		err = lattice.l.bind(c)
	}
	if err == nil {
		p := lattice.l.ptr
		err = c.do(func(mod *engine.Module) error {
			if mod.MecabParseLattice(tagger, p) == 0 {
				if msg := goString(mod, mod.MecabLatticeStrerror(p)); msg != "" {
					return &Error{err: msg}
				}
				return &Error{err: "mecab: cannot parse"}
			}
			return nil
		})
	}
	m.m.err = err
	runtime.KeepAlive(lattice.l)
	return err
}

// ParseToNode parses the string and returns the result as [Node].
// The nodes are valid until the parser parses again.
func (m MeCab) ParseToNode(s string) (Node, error) {
	var node Node
	err := m.m.parse(s, func(c *core, mod *engine.Module, tagger, input int32) bool {
		p := mod.MecabSparseTonode2(tagger, input, int32(len(s)))
		node = Node{c: c, ptr: p, owner: m.m}
		return p != 0
	})
	if err != nil {
		return Node{}, err
	}
	return node, nil
}

// Error returns the error of the last parse.
func (m MeCab) Error() error {
	m.m.mu.Lock()
	defer m.m.mu.Unlock()
	if m.m.c == nil {
		panic(errMeCabNotAvailable)
	}
	return m.m.err
}
