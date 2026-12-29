package mecab

import (
	"errors"
	"runtime"

	"github.com/mattn/go-mecab-wasm2go/internal/engine"
)

// RequestType is a request type.
type RequestType int

const (
	// RequestTypeOneBest is a request type for one best result.
	RequestTypeOneBest RequestType = 1

	// RequestTypeNBest is a request type for N-best results.
	RequestTypeNBest RequestType = 2

	// RequestTypePartial enables a partial parsing mode.
	// When this flag is set, the input sentence needs to be written
	// in partial parsing format.
	RequestTypePartial RequestType = 4

	// RequestTypeMarginalProb is a request type for marginal probability.
	// Set this flag if you want to obtain marginal probabilities.
	// Marginal probability is set in [Node.Prob].
	// The parsing speed will get 3-5 times slower than the default mode.
	RequestTypeMarginalProb RequestType = 8

	// RequestTypeAlternative is a request type for alternative results.
	// Not implemented.
	RequestTypeAlternative RequestType = 16

	// RequestTypeAllMorphs is a request type for all morphs.
	RequestTypeAllMorphs RequestType = 32

	// RequestTypeAllocateSentence is a request type for allocating sentence.
	// When this flag is set, tagger internally copies the body of passed
	// sentence into internal buffer.
	RequestTypeAllocateSentence RequestType = 64
)

var errLatticeNotAvailable = errors.New("mecab: lattice is not available")

// lattice is a lattice in the engine c. One that NewLattice made is in no
// engine until a parser parses it: until then c is nil, and sentence and
// request are what was set.
type lattice struct {
	c         *core
	ptr       int32
	fromModel bool // it writes in the output format of the model
	destroyed bool

	sentence    string
	hasSentence bool
	request     RequestType
}

func newLattice() *lattice {
	l := &lattice{request: RequestTypeOneBest}
	runtime.SetFinalizer(l, (*lattice).release)
	return l
}

func (l *lattice) check() {
	if l.destroyed {
		panic(errLatticeNotAvailable)
	}
}

// release frees the lattice in the engine.
func (l *lattice) release() {
	if l.c != nil {
		p := l.ptr
		_ = l.c.do(func(m *engine.Module) error { m.MecabLatticeDestroy(p); return nil })
		l.c.release()
	}
	l.c, l.ptr = nil, 0
}

// bind moves the lattice, that is its sentence and request type, into c.
func (l *lattice) bind(c *core) error {
	if l.c == c {
		return nil
	}
	if l.c != nil {
		p := l.ptr
		err := l.c.do(func(m *engine.Module) error {
			s := m.MecabLatticeGetSentence(p)
			l.sentence, l.hasSentence = goString(m, s), s != 0
			l.request = RequestType(m.MecabLatticeGetRequestType(p))
			return nil
		})
		if err != nil {
			return err
		}
	}
	var ptr int32
	err := c.do(func(m *engine.Module) error {
		if l.fromModel {
			ptr = m.MecabModelNewLattice(c.model)
		} else {
			ptr = m.MecabLatticeNew()
		}
		if ptr == 0 {
			return lastError(m)
		}
		m.MecabLatticeSetRequestType(ptr, int32(l.request))
		if l.hasSentence {
			if err := setSentence(m, ptr, l.sentence); err != nil {
				m.MecabLatticeDestroy(ptr)
				return err
			}
		}
		c.users++
		return nil
	})
	if err != nil {
		return err
	}
	l.release()
	l.c, l.ptr = c, ptr
	l.sentence = ""
	return nil
}

func setSentence(m *engine.Module, p int32, s string) error {
	input, err := newCString(m, s)
	if err != nil {
		return err
	}
	defer m.Free(input)
	m.MecabLatticeSetRequestType(p, m.MecabLatticeGetRequestType(p)|int32(RequestTypeAllocateSentence))
	m.MecabLatticeSetSentence2(p, input, int32(len(s)))
	return nil
}

// Lattice is a lattice.
type Lattice struct {
	l *lattice
}

// NewLattice creates new lattice.
func NewLattice() (Lattice, error) {
	return Lattice{l: newLattice()}, nil
}

// Destroy frees the lattice.
func (l Lattice) Destroy() {
	runtime.SetFinalizer(l.l, nil) // clear the finalizer
	l.l.release()
	l.l.destroyed = true
}

// Clear set empty string to the lattice.
func (l Lattice) Clear() {
	l.l.check()
	if l.l.c == nil {
		l.l.sentence, l.l.hasSentence = "", false
		return
	}
	l.l.c.must(func(m *engine.Module) { m.MecabLatticeClear(l.l.ptr) })
	runtime.KeepAlive(l.l)
}

// IsAvailable returns the lattice is available.
func (l Lattice) IsAvailable() bool {
	if l.l.destroyed {
		return false
	}
	if l.l.c == nil {
		return l.l.hasSentence
	}
	var available bool
	l.l.c.must(func(m *engine.Module) { available = m.MecabLatticeIsAvailable(l.l.ptr) != 0 })
	runtime.KeepAlive(l.l)
	return available
}

// node returns the node that get returns, or the zero Node when the lattice
// is not parsed.
func (l Lattice) node(get func(m *engine.Module, p int32) int32) Node {
	l.l.check()
	if l.l.c == nil {
		return Node{}
	}
	var p int32
	l.l.c.must(func(m *engine.Module) {
		if m.MecabLatticeIsAvailable(l.l.ptr) != 0 {
			p = get(m, l.l.ptr)
		}
	})
	return newNode(l.l.c, p, l.l)
}

// BOSNode returns the Begin Of Sentence node.
func (l Lattice) BOSNode() Node {
	return l.node((*engine.Module).MecabLatticeGetBosNode)
}

// EOSNode returns the End Of Sentence node.
func (l Lattice) EOSNode() Node {
	return l.node((*engine.Module).MecabLatticeGetEosNode)
}

// Sentence returns the sentence in the lattice.
func (l Lattice) Sentence() string {
	l.l.check()
	if l.l.c == nil {
		return l.l.sentence
	}
	var s string
	l.l.c.must(func(m *engine.Module) { s = goString(m, m.MecabLatticeGetSentence(l.l.ptr)) })
	runtime.KeepAlive(l.l)
	return s
}

// SetSentence set the sentence in the lattice.
func (l Lattice) SetSentence(s string) {
	l.l.check()
	if l.l.c == nil {
		l.l.sentence, l.l.hasSentence = s, true
		return
	}
	if err := l.l.c.do(func(m *engine.Module) error { return setSentence(m, l.l.ptr, s) }); err != nil {
		panic(err)
	}
	runtime.KeepAlive(l.l)
}

// String returns the result as string, or "" when the lattice is not parsed.
func (l Lattice) String() string {
	if l.BOSNode().IsZero() {
		return ""
	}
	var s string
	l.l.c.must(func(m *engine.Module) { s = goString(m, m.MecabLatticeTostr(l.l.ptr)) })
	runtime.KeepAlive(l.l)
	return s
}

// Next obtains next-best result. The internal linked list structure is updated.
// You should set [RequestTypeNBest] in advance.
// Return false if no more results are available or [RequestType] is invalid.
func (l Lattice) Next() bool {
	if l.BOSNode().IsZero() {
		return false
	}
	var next bool
	l.l.c.must(func(m *engine.Module) { next = m.MecabLatticeNext(l.l.ptr) != 0 })
	runtime.KeepAlive(l.l)
	return next
}

// RequestType returns the request type.
func (l Lattice) RequestType() RequestType {
	l.l.check()
	if l.l.c == nil {
		return l.l.request
	}
	var t RequestType
	l.l.c.must(func(m *engine.Module) { t = RequestType(m.MecabLatticeGetRequestType(l.l.ptr)) })
	runtime.KeepAlive(l.l)
	return t
}

// SetRequestType sets the request type.
func (l Lattice) SetRequestType(t RequestType) {
	l.l.check()
	if l.l.c == nil {
		l.l.request = t
		return
	}
	l.l.c.must(func(m *engine.Module) { m.MecabLatticeSetRequestType(l.l.ptr, int32(t)) })
	runtime.KeepAlive(l.l)
}

// AddRequestType adds the request type.
func (l Lattice) AddRequestType(t RequestType) {
	l.SetRequestType(l.RequestType() | t)
}
