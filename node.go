package mecab

import (
	"encoding/binary"
	"math"
	"runtime"
)

// Offsets of the fields of mecab_node_t in the engine.
// wasm/layout.cpp checks them.
const (
	nodePrev     = 0
	nodeNext     = 4
	nodeENext    = 8
	nodeBNext    = 12
	nodeSurface  = 24
	nodeFeature  = 28
	nodeID       = 32
	nodeLength   = 36
	nodeRLength  = 38
	nodeRCAttr   = 40
	nodeLCAttr   = 42
	nodePosID    = 44
	nodeCharType = 46
	nodeStat     = 47
	nodeIsBest   = 48
	nodeAlpha    = 52
	nodeBeta     = 56
	nodeProb     = 60
	nodeWCost    = 64
	nodeCost     = 68
	nodeSize     = 72
)

// Node is a node in a lattice.
type Node struct {
	c   *core
	ptr int32

	// The parser or lattice that owns the node, to keep it from being
	// garbage collected.
	owner any
}

func newNode(c *core, p int32, owner any) Node {
	if p == 0 {
		return Node{}
	}
	return Node{c: c, ptr: p, owner: owner}
}

// NodeStat is status of a node.
type NodeStat int

const (
	// NormalNode is status for normal node.
	NormalNode NodeStat = 0

	// UnknownNode is status for unknown node.
	UnknownNode NodeStat = 1

	// BOSNode is status for BOS(Begin Of Sentence) node.
	BOSNode NodeStat = 2

	// EOSNode is status for EOS(End Of Sentence) node.
	EOSNode NodeStat = 3

	// EONNode is status for EON(End Of Node) node.
	EONNode NodeStat = 4
)

func (stat NodeStat) String() string {
	switch stat {
	case NormalNode:
		return "Normal"
	case UnknownNode:
		return "Unknown"
	case BOSNode:
		return "BOS"
	case EOSNode:
		return "EOS"
	case EONNode:
		return "EON"
	}
	return ""
}

// read calls f with the node, with the engine locked: a parse in another
// goroutine may move its memory.
func (node Node) read(f func(mem, n []byte)) {
	if node.ptr == 0 {
		panic("mecab: use of a zero Node")
	}
	node.c.mu.Lock()
	defer node.c.mu.Unlock()
	if node.c.users == 0 {
		panic(errReleased)
	}
	mem := node.c.mod.Memory()
	f(mem, mem[uint32(node.ptr):][:nodeSize])
	runtime.KeepAlive(node.owner)
}

func (node Node) u8(off int) (v int) {
	node.read(func(_, n []byte) { v = int(n[off]) })
	return v
}

func (node Node) u16(off int) (v int) {
	node.read(func(_, n []byte) { v = int(binary.LittleEndian.Uint16(n[off:])) })
	return v
}

func (node Node) u32(off int) (v uint32) {
	node.read(func(_, n []byte) { v = binary.LittleEndian.Uint32(n[off:]) })
	return v
}

func (node Node) f32(off int) float32 {
	return math.Float32frombits(node.u32(off))
}

func (node Node) node(off int) Node {
	return newNode(node.c, int32(node.u32(off)), node.owner)
}

// String returns Surface and Feature
func (node Node) String() string {
	return node.Surface() + "\t" + node.Feature()
}

// Surface returns the surface string.
func (node Node) Surface() (s string) {
	node.read(func(mem, n []byte) {
		p := binary.LittleEndian.Uint32(n[nodeSurface:])
		s = string(mem[p:][:binary.LittleEndian.Uint16(n[nodeLength:])])
	})
	return s
}

// Feature returns the feature.
func (node Node) Feature() (s string) {
	node.read(func(_, n []byte) {
		s = goString(node.c.mod, int32(binary.LittleEndian.Uint32(n[nodeFeature:])))
	})
	return s
}

// Length returns the length of the surface string.
func (node Node) Length() int { return node.u16(nodeLength) }

// RLength returns the length of the surface string including white space before the morph.
func (node Node) RLength() int { return node.u16(nodeRLength) }

// PosID returns the part-of-speech id.
func (node Node) PosID() int { return node.u16(nodePosID) }

// Prev returns the previous Node.
func (node Node) Prev() Node { return node.node(nodePrev) }

// Next returns the next Node.
func (node Node) Next() Node { return node.node(nodeNext) }

// ENext returns a node which ends same position
func (node Node) ENext() Node { return node.node(nodeENext) }

// BNext returns a node which begins same position
func (node Node) BNext() Node { return node.node(nodeBNext) }

// Stat returns the type of Node.
func (node Node) Stat() NodeStat { return NodeStat(node.u8(nodeStat)) }

// ID returns the id of Node.
func (node Node) ID() int { return int(node.u32(nodeID)) }

// RCAttr returns the right context attribute.
func (node Node) RCAttr() int { return node.u16(nodeRCAttr) }

// LCAttr returns the left context attribute.
func (node Node) LCAttr() int { return node.u16(nodeLCAttr) }

// CharType returns the character type.
func (node Node) CharType() int { return node.u8(nodeCharType) }

// IsBest returns that if the Node is the best solution.
func (node Node) IsBest() bool { return node.u8(nodeIsBest) != 0 }

// Alpha returns the forward accumulative log summation.
func (node Node) Alpha() float32 { return node.f32(nodeAlpha) }

// Beta returns the backward accumulative log summation.
func (node Node) Beta() float32 { return node.f32(nodeBeta) }

// Prob returns the marginal probability.
func (node Node) Prob() float32 { return node.f32(nodeProb) }

// WCost returns word cost.
func (node Node) WCost() int { return int(int16(node.u16(nodeWCost))) }

// Cost returns the best accumulative cost from bos node to this node.
func (node Node) Cost() int { return int(int32(node.u32(nodeCost))) }

// IsZero returns whether the node is zero.
func (node Node) IsZero() bool { return node.ptr == 0 }
