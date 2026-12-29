package mecab

import (
	"errors"
	"io/fs"
	"sync/atomic"
)

var errModelNotAvailable = errors.New("mecab: model is not available")

type model struct {
	c atomic.Pointer[core] // nil after Destroy
}

func newModel(c *core) Model {
	m := &model{}
	m.c.Store(c)
	return Model{m: m}
}

func (m *model) core() *core {
	c := m.c.Load()
	if c == nil {
		panic(errModelNotAvailable)
	}
	return c
}

// Model is a dictionary model of MeCab.
//
// The parsers and lattices of a model share its dictionary. They can be
// used by multiple goroutines but take turns: to parse in parallel, make
// a model for each goroutine.
type Model struct {
	m *model
}

// NewModel returns a new model. See [New] for args.
func NewModel(args map[string]string) (Model, error) {
	c, err := openCore(args)
	if err != nil {
		return Model{}, err
	}
	return newModel(c), nil
}

// NewModelFS is like [NewModel] but reads the dictionary from fsys.
// See [NewFS].
func NewModelFS(fsys fs.FS, args map[string]string) (Model, error) {
	c, err := openCoreFS(fsys, args)
	if err != nil {
		return Model{}, err
	}
	return newModel(c), nil
}

// Destroy frees the model. Its memory is released when the parsers and
// lattices made from it are destroyed, too. Nodes can not be used then.
func (m Model) Destroy() {
	if c := m.m.c.Swap(nil); c != nil {
		c.release()
	}
}

// NewMeCab returns a new mecab.
func (m Model) NewMeCab() (MeCab, error) {
	return newMeCab(m.m.core(), m.m)
}

// NewLattice returns a new lattice.
func (m Model) NewLattice() (Lattice, error) {
	l := newLattice()
	l.fromModel = true
	if err := l.bind(m.m.core()); err != nil {
		return Lattice{}, err
	}
	return Lattice{l: l}, nil
}

// Swap replaces the model by the other model. The parsers made from m use
// the dictionary of m2 from their next parse on.
func (m Model) Swap(m2 Model) error {
	m.m.core()
	c := m2.m.core()
	if err := c.retain(); err != nil {
		return err
	}
	if old := m.m.c.Swap(c); old != nil {
		old.release()
	}
	return nil
}
