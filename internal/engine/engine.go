package engine

import (
	_ "embed"
	"math"
	"math/bits"
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"unsafe"
)

type EnvImports interface {
	Map_file(m *Module, l0 int32, l1 int32, l2 int32) int32
	Unmap_file(m *Module, l0 int32, l1 int32)
	Environ_get(m *Module, l0 int32, l1 int32) int32
	Environ_sizes_get(m *Module, l0 int32, l1 int32) int32
	Clock_time_get(m *Module, l0 int32, l1 int64, l2 int32) int32
	Fd_close(m *Module, l0 int32) int32
	Fd_fdstat_get(m *Module, l0 int32, l1 int32) int32
	Fd_fdstat_set_flags(m *Module, l0 int32, l1 int32) int32
	Fd_filestat_get(m *Module, l0 int32, l1 int32) int32
	Fd_prestat_get(m *Module, l0 int32, l1 int32) int32
	Fd_prestat_dir_name(m *Module, l0 int32, l1 int32, l2 int32) int32
	Fd_read(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	Fd_seek(m *Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
	Fd_write(m *Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
	Path_open(m *Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32) int32
	Proc_exit(m *Module, l0 int32)
}
type Module struct {
	memory      []byte
	maxMem      uint64
	M           unsafe.Pointer
	t0          []any
	g0          int32
	g1          int32
	g2          int32
	g3          int32
	g4          int32
	g5          int32
	g6          int32
	g7          int32
	g8          int32
	g9          int32
	g10         int32
	g11         int32
	g12         int32
	g13         int32
	g14         int32
	g15         int32
	g16         int32
	g17         int32
	g18         int32
	g19         int32
	g20         int32
	g21         int32
	g22         int32
	g23         int32
	g24         int32
	g25         int32
	g26         int32
	g27         int32
	g28         int32
	g29         int32
	g30         int32
	g31         int32
	g32         int32
	g33         int32
	g34         int32
	g35         int32
	g36         int32
	g37         int32
	g38         int32
	g39         int32
	g40         int32
	g41         int32
	g42         int32
	g43         int32
	g44         int32
	g45         int32
	g46         int32
	g47         int32
	g48         int32
	g49         int32
	g50         int32
	g51         int32
	g52         int32
	g53         int32
	g54         int32
	g55         int32
	g56         int32
	g57         int32
	g58         int32
	g59         int32
	g60         int32
	g61         int32
	g62         int32
	g63         int32
	g64         int32
	g65         int32
	g66         int32
	g67         int32
	g68         int32
	g69         int32
	g70         int32
	g71         int32
	g72         int32
	g73         int32
	g74         int32
	g75         int32
	g76         int32
	g77         int32
	g78         int32
	g79         int32
	g80         int32
	g81         int32
	g82         int32
	g83         int32
	g84         int32
	g85         int32
	g86         int32
	g87         int32
	g88         int32
	g89         int32
	g90         int32
	g91         int32
	g92         int32
	g93         int32
	g94         int32
	env         EnvImports
	memMu       *sync.Mutex
	memSize     *atomic.Uint64
	dataEnd     uint32
	memShared   bool
	threads     *threadPool
	threadStart func(*Module, int32, int32)
	memReserve  []byte
}

func New(env EnvImports) *Module {
	m := &Module{env: env}
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	m.memMu = &sync.Mutex{}
	m.memSize = &atomic.Uint64{}
	m.threads = &threadPool{}
	m.maxMem = 4294967296
	m.memory = initLinearMemory(m, uint64(1507328), uint64(1884160))
	m.memSize.Store(1507328)
	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	m.t0 = make([]any, 538)
	m.g0 = int32(1048576)
	m.g1 = int32(0)
	m.g2 = int32(1)
	m.g3 = int32(1463596)
	m.g4 = int32(1466128)
	m.g5 = int32(1466152)
	m.g6 = int32(1473108)
	m.g7 = int32(1472772)
	m.g8 = int32(1472788)
	m.g9 = int32(1466296)
	m.g10 = int32(1466504)
	m.g11 = int32(1473116)
	m.g12 = int32(1466440)
	m.g13 = int32(1466748)
	m.g14 = int32(1467000)
	m.g15 = int32(1467108)
	m.g16 = int32(1463600)
	m.g17 = int32(1471568)
	m.g18 = int32(1466216)
	m.g19 = int32(1463604)
	m.g20 = int32(1471716)
	m.g21 = int32(1466256)
	m.g22 = int32(1471860)
	m.g23 = int32(1472004)
	m.g24 = int32(1472156)
	m.g25 = int32(1466360)
	m.g26 = int32(1473124)
	m.g27 = int32(1472304)
	m.g28 = int32(1466400)
	m.g29 = int32(1472448)
	m.g30 = int32(1472592)
	m.g31 = int32(1473164)
	m.g32 = int32(1473096)
	m.g33 = int32(1474656)
	m.g34 = int32(1451312)
	m.g35 = int32(1473100)
	m.g36 = int32(1473172)
	m.g37 = int32(258)
	m.g38 = int32(259)
	m.g39 = int32(1472844)
	m.g40 = int32(1472836)
	m.g41 = int32(1472860)
	m.g42 = int32(1472852)
	m.g43 = int32(1468932)
	m.g44 = int32(1472756)
	m.g45 = int32(1468964)
	m.g46 = int32(1472764)
	m.g47 = int32(1468292)
	m.g48 = int32(1468400)
	m.g49 = int32(1468488)
	m.g50 = int32(1473132)
	m.g51 = int32(1468648)
	m.g52 = int32(1473148)
	m.g53 = int32(1468568)
	m.g54 = int32(1473140)
	m.g55 = int32(1468728)
	m.g56 = int32(1473156)
	m.g57 = int32(1468996)
	m.g58 = int32(1469124)
	m.g59 = int32(1472780)
	m.g60 = int32(1469244)
	m.g61 = int32(1469360)
	m.g62 = int32(1472796)
	m.g63 = int32(1469860)
	m.g64 = int32(1469956)
	m.g65 = int32(1470044)
	m.g66 = int32(1470132)
	m.g67 = int32(1470220)
	m.g68 = int32(1472868)
	m.g69 = int32(1470288)
	m.g70 = int32(1472876)
	m.g71 = int32(1470356)
	m.g72 = int32(1472884)
	m.g73 = int32(1470424)
	m.g74 = int32(1472892)
	m.g75 = int32(1469468)
	m.g76 = int32(1472804)
	m.g77 = int32(1469608)
	m.g78 = int32(1472812)
	m.g79 = int32(1468260)
	m.g80 = int32(1469740)
	m.g81 = int32(1472820)
	m.g82 = int32(1469804)
	m.g83 = int32(1472828)
	m.g84 = int32(1470492)
	m.g85 = int32(1472900)
	m.g86 = int32(1470564)
	m.g87 = int32(1472908)
	m.g88 = int32(1468056)
	m.g89 = int32(1468108)
	m.g90 = int32(1468156)
	m.g91 = int32(1468196)
	m.g92 = int32(1474652)
	m.g93 = int32(1470648)
	m.g94 = int32(1470636)
	initElem0_0(m)
	initElem0_1(m)
	initElem0_2(m)
	m.dataEnd = 1471220
	initData_0(m)
	return m
}

const InitialMemoryBytes = 1507328

func NewWithMemory(env EnvImports, memory []byte, memSize uint64) *Module {
	m := &Module{env: env}
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	m.memMu = &sync.Mutex{}
	m.memSize = &atomic.Uint64{}
	m.threads = &threadPool{}
	m.maxMem = uint64(len(memory))
	m.memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.memory = adoptCallerMemory(m, memory, memSize, false)
	m.memSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	m.t0 = make([]any, 538)
	m.g0 = int32(1048576)
	m.g1 = int32(0)
	m.g2 = int32(1)
	m.g3 = int32(1463596)
	m.g4 = int32(1466128)
	m.g5 = int32(1466152)
	m.g6 = int32(1473108)
	m.g7 = int32(1472772)
	m.g8 = int32(1472788)
	m.g9 = int32(1466296)
	m.g10 = int32(1466504)
	m.g11 = int32(1473116)
	m.g12 = int32(1466440)
	m.g13 = int32(1466748)
	m.g14 = int32(1467000)
	m.g15 = int32(1467108)
	m.g16 = int32(1463600)
	m.g17 = int32(1471568)
	m.g18 = int32(1466216)
	m.g19 = int32(1463604)
	m.g20 = int32(1471716)
	m.g21 = int32(1466256)
	m.g22 = int32(1471860)
	m.g23 = int32(1472004)
	m.g24 = int32(1472156)
	m.g25 = int32(1466360)
	m.g26 = int32(1473124)
	m.g27 = int32(1472304)
	m.g28 = int32(1466400)
	m.g29 = int32(1472448)
	m.g30 = int32(1472592)
	m.g31 = int32(1473164)
	m.g32 = int32(1473096)
	m.g33 = int32(1474656)
	m.g34 = int32(1451312)
	m.g35 = int32(1473100)
	m.g36 = int32(1473172)
	m.g37 = int32(258)
	m.g38 = int32(259)
	m.g39 = int32(1472844)
	m.g40 = int32(1472836)
	m.g41 = int32(1472860)
	m.g42 = int32(1472852)
	m.g43 = int32(1468932)
	m.g44 = int32(1472756)
	m.g45 = int32(1468964)
	m.g46 = int32(1472764)
	m.g47 = int32(1468292)
	m.g48 = int32(1468400)
	m.g49 = int32(1468488)
	m.g50 = int32(1473132)
	m.g51 = int32(1468648)
	m.g52 = int32(1473148)
	m.g53 = int32(1468568)
	m.g54 = int32(1473140)
	m.g55 = int32(1468728)
	m.g56 = int32(1473156)
	m.g57 = int32(1468996)
	m.g58 = int32(1469124)
	m.g59 = int32(1472780)
	m.g60 = int32(1469244)
	m.g61 = int32(1469360)
	m.g62 = int32(1472796)
	m.g63 = int32(1469860)
	m.g64 = int32(1469956)
	m.g65 = int32(1470044)
	m.g66 = int32(1470132)
	m.g67 = int32(1470220)
	m.g68 = int32(1472868)
	m.g69 = int32(1470288)
	m.g70 = int32(1472876)
	m.g71 = int32(1470356)
	m.g72 = int32(1472884)
	m.g73 = int32(1470424)
	m.g74 = int32(1472892)
	m.g75 = int32(1469468)
	m.g76 = int32(1472804)
	m.g77 = int32(1469608)
	m.g78 = int32(1472812)
	m.g79 = int32(1468260)
	m.g80 = int32(1469740)
	m.g81 = int32(1472820)
	m.g82 = int32(1469804)
	m.g83 = int32(1472828)
	m.g84 = int32(1470492)
	m.g85 = int32(1472900)
	m.g86 = int32(1470564)
	m.g87 = int32(1472908)
	m.g88 = int32(1468056)
	m.g89 = int32(1468108)
	m.g90 = int32(1468156)
	m.g91 = int32(1468196)
	m.g92 = int32(1474652)
	m.g93 = int32(1470648)
	m.g94 = int32(1470636)
	initElem0_0(m)
	initElem0_1(m)
	initElem0_2(m)
	m.dataEnd = 1471220
	return m
}
func NewFromSnapshot(env EnvImports, memory []byte, memSize uint64, globals []uint64) *Module {
	m := &Module{env: env}
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	m.memMu = &sync.Mutex{}
	m.memSize = &atomic.Uint64{}
	m.threads = &threadPool{}
	m.maxMem = uint64(len(memory))
	m.memory = memory
	if memSize > 4294836224 {
		panic("wasm2go: memory size exceeds the implementation limit (4294836224 bytes)")
	}
	if memSize > uint64(len(memory)) {
		panic("wasm2go: memory size exceeds the memory handed in")
	}
	m.memory = adoptCallerMemory(m, memory, memSize, false)
	m.memSize.Store(memSize)
	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	m.t0 = make([]any, 538)
	m.g0 = int32(1048576)
	m.g1 = int32(0)
	m.g2 = int32(1)
	m.g3 = int32(1463596)
	m.g4 = int32(1466128)
	m.g5 = int32(1466152)
	m.g6 = int32(1473108)
	m.g7 = int32(1472772)
	m.g8 = int32(1472788)
	m.g9 = int32(1466296)
	m.g10 = int32(1466504)
	m.g11 = int32(1473116)
	m.g12 = int32(1466440)
	m.g13 = int32(1466748)
	m.g14 = int32(1467000)
	m.g15 = int32(1467108)
	m.g16 = int32(1463600)
	m.g17 = int32(1471568)
	m.g18 = int32(1466216)
	m.g19 = int32(1463604)
	m.g20 = int32(1471716)
	m.g21 = int32(1466256)
	m.g22 = int32(1471860)
	m.g23 = int32(1472004)
	m.g24 = int32(1472156)
	m.g25 = int32(1466360)
	m.g26 = int32(1473124)
	m.g27 = int32(1472304)
	m.g28 = int32(1466400)
	m.g29 = int32(1472448)
	m.g30 = int32(1472592)
	m.g31 = int32(1473164)
	m.g32 = int32(1473096)
	m.g33 = int32(1474656)
	m.g34 = int32(1451312)
	m.g35 = int32(1473100)
	m.g36 = int32(1473172)
	m.g37 = int32(258)
	m.g38 = int32(259)
	m.g39 = int32(1472844)
	m.g40 = int32(1472836)
	m.g41 = int32(1472860)
	m.g42 = int32(1472852)
	m.g43 = int32(1468932)
	m.g44 = int32(1472756)
	m.g45 = int32(1468964)
	m.g46 = int32(1472764)
	m.g47 = int32(1468292)
	m.g48 = int32(1468400)
	m.g49 = int32(1468488)
	m.g50 = int32(1473132)
	m.g51 = int32(1468648)
	m.g52 = int32(1473148)
	m.g53 = int32(1468568)
	m.g54 = int32(1473140)
	m.g55 = int32(1468728)
	m.g56 = int32(1473156)
	m.g57 = int32(1468996)
	m.g58 = int32(1469124)
	m.g59 = int32(1472780)
	m.g60 = int32(1469244)
	m.g61 = int32(1469360)
	m.g62 = int32(1472796)
	m.g63 = int32(1469860)
	m.g64 = int32(1469956)
	m.g65 = int32(1470044)
	m.g66 = int32(1470132)
	m.g67 = int32(1470220)
	m.g68 = int32(1472868)
	m.g69 = int32(1470288)
	m.g70 = int32(1472876)
	m.g71 = int32(1470356)
	m.g72 = int32(1472884)
	m.g73 = int32(1470424)
	m.g74 = int32(1472892)
	m.g75 = int32(1469468)
	m.g76 = int32(1472804)
	m.g77 = int32(1469608)
	m.g78 = int32(1472812)
	m.g79 = int32(1468260)
	m.g80 = int32(1469740)
	m.g81 = int32(1472820)
	m.g82 = int32(1469804)
	m.g83 = int32(1472828)
	m.g84 = int32(1470492)
	m.g85 = int32(1472900)
	m.g86 = int32(1470564)
	m.g87 = int32(1472908)
	m.g88 = int32(1468056)
	m.g89 = int32(1468108)
	m.g90 = int32(1468156)
	m.g91 = int32(1468196)
	m.g92 = int32(1474652)
	m.g93 = int32(1470648)
	m.g94 = int32(1470636)
	initElem0_0(m)
	initElem0_1(m)
	initElem0_2(m)
	m.dataEnd = 1471220
	restoreGlobals(m, globals)
	return m
}
func initElem0_0(m *Module) {
	m.t0[1] = fn57
	m.t0[2] = fn61
	m.t0[3] = fn62
	m.t0[4] = fn63
	m.t0[5] = fn64
	m.t0[6] = fn65
	m.t0[7] = fn66
	m.t0[8] = fn67
	m.t0[9] = fn56
	m.t0[10] = fn68
	m.t0[11] = fn55
	m.t0[12] = fn69
	m.t0[13] = fn70
	m.t0[14] = fn71
	m.t0[15] = fn73
	m.t0[16] = fn77
	m.t0[17] = fn79
	m.t0[18] = fn80
	m.t0[19] = fn87
	m.t0[20] = fn88
	m.t0[21] = fn89
	m.t0[22] = fn90
	m.t0[23] = fn91
	m.t0[24] = fn92
	m.t0[25] = fn93
	m.t0[26] = fn94
	m.t0[27] = fn95
	m.t0[28] = fn96
	m.t0[29] = fn97
	m.t0[30] = fn129
	m.t0[31] = fn130
	m.t0[32] = fn144
	m.t0[33] = fn145
	m.t0[34] = fn146
	m.t0[35] = fn147
	m.t0[36] = fn148
	m.t0[37] = fn149
	m.t0[38] = fn150
	m.t0[39] = fn151
	m.t0[40] = fn152
	m.t0[41] = fn153
	m.t0[42] = fn154
	m.t0[43] = fn155
	m.t0[44] = fn156
	m.t0[45] = fn157
	m.t0[46] = fn158
	m.t0[47] = fn159
	m.t0[48] = fn160
	m.t0[49] = fn161
	m.t0[50] = fn162
	m.t0[51] = fn163
	m.t0[52] = fn164
	m.t0[53] = fn165
	m.t0[54] = fn166
	m.t0[55] = fn167
	m.t0[56] = fn168
	m.t0[57] = fn169
	m.t0[58] = fn170
	m.t0[59] = fn171
	m.t0[60] = fn172
	m.t0[61] = fn173
	m.t0[62] = fn174
	m.t0[63] = fn175
	m.t0[64] = fn176
	m.t0[65] = fn177
	m.t0[66] = fn178
	m.t0[67] = fn179
	m.t0[68] = fn180
	m.t0[69] = fn181
	m.t0[70] = fn182
	m.t0[71] = fn183
	m.t0[72] = fn184
	m.t0[73] = fn185
	m.t0[74] = fn186
	m.t0[75] = fn187
	m.t0[76] = fn188
	m.t0[77] = fn189
	m.t0[78] = fn190
	m.t0[79] = fn191
	m.t0[80] = fn192
	m.t0[81] = fn193
	m.t0[82] = fn194
	m.t0[83] = fn195
	m.t0[84] = fn196
	m.t0[85] = fn198
	m.t0[86] = fn199
	m.t0[87] = fn200
	m.t0[88] = fn201
	m.t0[89] = fn202
	m.t0[90] = fn203
	m.t0[91] = fn204
	m.t0[92] = fn205
	m.t0[93] = fn206
	m.t0[94] = fn207
	m.t0[95] = fn208
	m.t0[96] = fn209
	m.t0[97] = fn210
	m.t0[98] = fn212
	m.t0[99] = fn214
	m.t0[100] = fn216
	m.t0[101] = fn218
	m.t0[102] = fn219
	m.t0[103] = fn220
	m.t0[104] = fn221
	m.t0[105] = fn222
	m.t0[106] = fn223
	m.t0[107] = fn224
	m.t0[108] = fn226
	m.t0[109] = fn228
	m.t0[110] = fn230
	m.t0[111] = fn231
	m.t0[112] = fn232
	m.t0[113] = fn233
	m.t0[114] = fn234
	m.t0[115] = fn235
	m.t0[116] = fn236
	m.t0[117] = fn237
	m.t0[118] = fn238
	m.t0[119] = fn239
	m.t0[120] = fn240
	m.t0[121] = fn241
	m.t0[122] = fn242
	m.t0[123] = fn243
	m.t0[124] = fn244
	m.t0[125] = fn245
	m.t0[126] = fn247
	m.t0[127] = fn248
	m.t0[128] = fn249
	m.t0[129] = fn250
	m.t0[130] = fn143
	m.t0[131] = fn253
	m.t0[132] = fn254
	m.t0[133] = fn255
	m.t0[134] = fn280
	m.t0[135] = fn283
	m.t0[136] = fn282
	m.t0[137] = fn299
	m.t0[138] = fn281
	m.t0[139] = fn300
	m.t0[140] = fn303
	m.t0[141] = fn304
	m.t0[142] = fn324
	m.t0[143] = fn328
	m.t0[144] = fn329
	m.t0[145] = fn330
	m.t0[146] = fn331
	m.t0[147] = fn333
	m.t0[148] = fn325
	m.t0[149] = fn326
	m.t0[150] = fn362
	m.t0[151] = fn363
	m.t0[152] = fn368
	m.t0[153] = fn369
	m.t0[154] = fn370
	m.t0[155] = fn371
	m.t0[156] = fn372
	m.t0[157] = fn373
	m.t0[158] = fn374
	m.t0[159] = fn375
	m.t0[160] = fn376
	m.t0[161] = fn377
	m.t0[162] = fn378
	m.t0[163] = fn379
	m.t0[164] = fn380
	m.t0[165] = fn381
	m.t0[166] = fn383
	m.t0[167] = fn385
	m.t0[168] = fn384
	m.t0[169] = fn386
	m.t0[170] = fn398
	m.t0[171] = fn400
	m.t0[172] = fn399
	m.t0[173] = fn401
	m.t0[174] = fn416
	m.t0[175] = fn417
	m.t0[176] = fn418
	m.t0[177] = fn419
	m.t0[178] = fn420
	m.t0[179] = fn421
	m.t0[180] = fn422
	m.t0[181] = fn423
	m.t0[182] = fn424
	m.t0[183] = fn425
	m.t0[184] = fn426
	m.t0[185] = fn427
	m.t0[186] = fn428
	m.t0[187] = fn429
	m.t0[188] = fn430
	m.t0[189] = fn432
	m.t0[190] = fn431
	m.t0[191] = fn433
	m.t0[192] = fn435
	m.t0[193] = fn437
	m.t0[194] = fn436
	m.t0[195] = fn438
	m.t0[196] = fn460
	m.t0[197] = fn461
	m.t0[198] = fn445
	m.t0[199] = fn462
	m.t0[200] = fn442
	m.t0[201] = fn443
	m.t0[202] = fn444
	m.t0[203] = fn449
	m.t0[204] = fn451
	m.t0[205] = fn459
	m.t0[206] = fn456
	m.t0[207] = fn457
	m.t0[208] = fn458
	m.t0[209] = fn450
	m.t0[210] = fn477
	m.t0[211] = fn452
	m.t0[212] = fn454
	m.t0[213] = fn478
	m.t0[214] = fn455
	m.t0[215] = fn463
	m.t0[216] = fn464
	m.t0[217] = fn465
	m.t0[218] = fn466
	m.t0[219] = fn467
	m.t0[220] = fn468
	m.t0[221] = fn410
	m.t0[222] = fn413
	m.t0[223] = fn411
	m.t0[224] = fn414
	m.t0[225] = fn412
	m.t0[226] = fn415
	m.t0[227] = fn469
	m.t0[228] = fn470
	m.t0[229] = fn471
	m.t0[230] = fn472
	m.t0[231] = fn473
	m.t0[232] = fn474
	m.t0[233] = fn475
	m.t0[234] = fn476
	m.t0[235] = fn482
	m.t0[236] = fn479
	m.t0[237] = fn484
	m.t0[238] = fn485
	m.t0[239] = fn486
	m.t0[240] = fn488
	m.t0[241] = fn489
	m.t0[242] = fn490
	m.t0[243] = fn491
	m.t0[244] = fn492
	m.t0[245] = fn493
	m.t0[246] = fn494
	m.t0[247] = fn495
	m.t0[248] = fn496
	m.t0[249] = fn497
	m.t0[250] = fn499
	m.t0[251] = fn500
	m.t0[252] = fn501
	m.t0[253] = fn502
	m.t0[254] = fn503
	m.t0[255] = fn504
	m.t0[256] = fn505
}
func initElem0_1(m *Module) {
	m.t0[257] = fn520
	m.t0[258] = fn665
	m.t0[259] = fn1063
	m.t0[260] = fn798
	m.t0[261] = fn801
	m.t0[262] = fn804
	m.t0[263] = fn807
	m.t0[264] = fn810
	m.t0[265] = fn813
	m.t0[266] = fn815
	m.t0[267] = fn817
	m.t0[268] = fn819
	m.t0[269] = fn821
	m.t0[270] = fn823
	m.t0[271] = fn825
	m.t0[272] = fn827
	m.t0[273] = fn829
	m.t0[274] = fn692
	m.t0[275] = fn693
	m.t0[276] = fn700
	m.t0[277] = fn715
	m.t0[278] = fn716
	m.t0[279] = fn717
	m.t0[280] = fn718
	m.t0[281] = fn719
	m.t0[282] = fn720
	m.t0[283] = fn721
	m.t0[284] = fn722
	m.t0[285] = fn723
	m.t0[286] = fn724
	m.t0[287] = fn830
	m.t0[288] = fn734
	m.t0[289] = fn735
	m.t0[290] = fn736
	m.t0[291] = fn737
	m.t0[292] = fn738
	m.t0[293] = fn739
	m.t0[294] = fn740
	m.t0[295] = fn741
	m.t0[296] = fn781
	m.t0[297] = fn782
	m.t0[298] = fn785
	m.t0[299] = fn787
	m.t0[300] = fn789
	m.t0[301] = fn791
	m.t0[302] = fn794
	m.t0[303] = fn783
	m.t0[304] = fn784
	m.t0[305] = fn786
	m.t0[306] = fn788
	m.t0[307] = fn790
	m.t0[308] = fn792
	m.t0[309] = fn795
	m.t0[310] = fn853
	m.t0[311] = fn699
	m.t0[312] = fn701
	m.t0[313] = fn702
	m.t0[314] = fn703
	m.t0[315] = fn704
	m.t0[316] = fn705
	m.t0[317] = fn706
	m.t0[318] = fn707
	m.t0[319] = fn708
	m.t0[320] = fn709
	m.t0[321] = fn710
	m.t0[322] = fn711
	m.t0[323] = fn712
	m.t0[324] = fn713
	m.t0[325] = fn725
	m.t0[326] = fn726
	m.t0[327] = fn727
	m.t0[328] = fn728
	m.t0[329] = fn729
	m.t0[330] = fn730
	m.t0[331] = fn731
	m.t0[332] = fn732
	m.t0[333] = fn742
	m.t0[334] = fn743
	m.t0[335] = fn745
	m.t0[336] = fn747
	m.t0[337] = fn748
	m.t0[338] = fn749
	m.t0[339] = fn750
	m.t0[340] = fn752
	m.t0[341] = fn753
	m.t0[342] = fn754
	m.t0[343] = fn755
	m.t0[344] = fn756
	m.t0[345] = fn757
	m.t0[346] = fn758
	m.t0[347] = fn759
	m.t0[348] = fn760
	m.t0[349] = fn761
	m.t0[350] = fn762
	m.t0[351] = fn763
	m.t0[352] = fn765
	m.t0[353] = fn766
	m.t0[354] = fn767
	m.t0[355] = fn768
	m.t0[356] = fn770
	m.t0[357] = fn771
	m.t0[358] = fn772
	m.t0[359] = fn773
	m.t0[360] = fn774
	m.t0[361] = fn775
	m.t0[362] = fn776
	m.t0[363] = fn777
	m.t0[364] = fn778
	m.t0[365] = fn509
	m.t0[366] = fn510
	m.t0[367] = fn511
	m.t0[368] = fn512
	m.t0[369] = fn513
	m.t0[370] = fn514
	m.t0[371] = fn515
	m.t0[372] = fn516
	m.t0[373] = fn517
	m.t0[374] = fn518
	m.t0[375] = fn831
	m.t0[376] = fn519
	m.t0[377] = fn522
	m.t0[378] = fn524
	m.t0[379] = fn526
	m.t0[380] = fn528
	m.t0[381] = fn530
	m.t0[382] = fn532
	m.t0[383] = fn534
	m.t0[384] = fn538
	m.t0[385] = fn540
	m.t0[386] = fn542
	m.t0[387] = fn832
	m.t0[388] = fn543
	m.t0[389] = fn545
	m.t0[390] = fn547
	m.t0[391] = fn549
	m.t0[392] = fn551
	m.t0[393] = fn553
	m.t0[394] = fn555
	m.t0[395] = fn557
	m.t0[396] = fn561
	m.t0[397] = fn563
	m.t0[398] = fn565
	m.t0[399] = fn833
	m.t0[400] = fn566
	m.t0[401] = fn567
	m.t0[402] = fn571
	m.t0[403] = fn574
	m.t0[404] = fn576
	m.t0[405] = fn578
	m.t0[406] = fn583
	m.t0[407] = fn585
	m.t0[408] = fn834
	m.t0[409] = fn586
	m.t0[410] = fn587
	m.t0[411] = fn591
	m.t0[412] = fn593
	m.t0[413] = fn595
	m.t0[414] = fn597
	m.t0[415] = fn600
	m.t0[416] = fn602
	m.t0[417] = fn835
	m.t0[418] = fn836
	m.t0[419] = fn604
	m.t0[420] = fn605
	m.t0[421] = fn606
	m.t0[422] = fn607
	m.t0[423] = fn608
	m.t0[424] = fn609
	m.t0[425] = fn611
	m.t0[426] = fn796
	m.t0[427] = fn802
	m.t0[428] = fn808
	m.t0[429] = fn822
	m.t0[430] = fn826
	m.t0[431] = fn814
	m.t0[432] = fn818
	m.t0[433] = fn837
	m.t0[434] = fn838
	m.t0[435] = fn615
	m.t0[436] = fn616
	m.t0[437] = fn617
	m.t0[438] = fn618
	m.t0[439] = fn619
	m.t0[440] = fn620
	m.t0[441] = fn622
	m.t0[442] = fn799
	m.t0[443] = fn805
	m.t0[444] = fn811
	m.t0[445] = fn824
	m.t0[446] = fn828
	m.t0[447] = fn816
	m.t0[448] = fn820
	m.t0[449] = fn841
	m.t0[450] = fn839
	m.t0[451] = fn625
	m.t0[452] = fn842
	m.t0[453] = fn840
	m.t0[454] = fn626
	m.t0[455] = fn843
	m.t0[456] = fn628
	m.t0[457] = fn629
	m.t0[458] = fn630
	m.t0[459] = fn631
	m.t0[460] = fn632
	m.t0[461] = fn633
	m.t0[462] = fn634
	m.t0[463] = fn635
	m.t0[464] = fn636
	m.t0[465] = fn844
	m.t0[466] = fn637
	m.t0[467] = fn638
	m.t0[468] = fn639
	m.t0[469] = fn640
	m.t0[470] = fn641
	m.t0[471] = fn642
	m.t0[472] = fn643
	m.t0[473] = fn644
	m.t0[474] = fn645
	m.t0[475] = fn845
	m.t0[476] = fn646
	m.t0[477] = fn647
	m.t0[478] = fn648
	m.t0[479] = fn649
	m.t0[480] = fn650
	m.t0[481] = fn651
	m.t0[482] = fn652
	m.t0[483] = fn653
	m.t0[484] = fn654
	m.t0[485] = fn846
	m.t0[486] = fn655
	m.t0[487] = fn656
	m.t0[488] = fn657
	m.t0[489] = fn658
	m.t0[490] = fn659
	m.t0[491] = fn660
	m.t0[492] = fn661
	m.t0[493] = fn662
	m.t0[494] = fn663
	m.t0[495] = fn847
	m.t0[496] = fn664
	m.t0[497] = fn668
	m.t0[498] = fn848
	m.t0[499] = fn670
	m.t0[500] = fn673
	m.t0[501] = fn849
	m.t0[502] = fn675
	m.t0[503] = fn678
	m.t0[504] = fn850
	m.t0[505] = fn679
	m.t0[506] = fn682
	m.t0[507] = fn851
	m.t0[508] = fn683
	m.t0[509] = fn684
	m.t0[510] = fn685
	m.t0[511] = fn852
	m.t0[512] = fn686
}
func initElem0_2(m *Module) {
	m.t0[513] = fn687
	m.t0[514] = fn688
	m.t0[515] = fn865
	m.t0[516] = fn868
	m.t0[517] = fn866
	m.t0[518] = fn867
	m.t0[519] = fn871
	m.t0[520] = fn881
	m.t0[521] = fn878
	m.t0[522] = fn873
	m.t0[523] = fn869
	m.t0[524] = fn880
	m.t0[525] = fn877
	m.t0[526] = fn874
	m.t0[527] = fn870
	m.t0[528] = fn879
	m.t0[529] = fn876
	m.t0[530] = fn875
	m.t0[531] = fn971
	m.t0[532] = fn973
	m.t0[533] = fn976
	m.t0[534] = fn977
	m.t0[535] = fn1008
	m.t0[536] = fn1013
	m.t0[537] = fn1016
}
func initData_0(m *Module) {
	copy(m.memory[1048576:], wasm2goData_data_bin[0:422644])
}

// InstallDataSegments copies the module's active data segments into
// memory, as New does into the memory it allocates. NewWithMemory takes
// its memory as it is: a fresh memory (all zeros, InitialMemoryBytes
// long or more) gets the segments from here first.
func InstallDataSegments(memory []byte) {
	m := &Module{}
	m.memory = memory
	initData_0(m)
}

var _consts = [625]uintptr{1471232, 1467044, 1467048, 1473092, 1473084, 1473080, 1473088, 1467040, 1467052, 1474664, 1474656, 1474660, 1456364, 1473108, 1473112, 1049785, 1049793, 1466816, 1466820, 1466824, 1466828, 1466812, 1466832, 1466808, 1466840, 1466844, 1316112, 1185040, 971728, 1471503, 1467152, 1467156, 1467148, 1467160, 1049760, 1049757, 1050818, 1050822, 1449612, 1450020, 1050945, 1050796, 1050799, 1050788, 1050791, 1051549, 1051557, 1050761, 1050765, 1456984, 1456992, 1457008, 1457000, 1457040, 1457032, 1457024, 1457016, 1457096, 1457104, 1049804, 1049808, 1049034, 1049041, 1049001, 1049009, 1048990, 1048998, 1049023, 1049031, 1049012, 1049020, 1449992, 1471504, 1471560, 1471508, 1471528, 1471520, 1471512, 1471556, 1471552, 1471544, 1471536, 1471708, 1471660, 1471664, 1471684, 1471676, 1471668, 1471692, 1471700, 1471696, 1471704, 1471852, 1471804, 1471808, 1471828, 1471820, 1471812, 1471836, 1471844, 1471840, 1471848, 1471996, 1471948, 1471952, 1471972, 1471964, 1471956, 1471980, 1471988, 1471984, 1471992, 1472092, 1472148, 1472096, 1472116, 1472108, 1472100, 1472144, 1472140, 1472132, 1472124, 1472296, 1472248, 1472252, 1472272, 1472264, 1472256, 1472280, 1472288, 1472284, 1472292, 1472440, 1472392, 1472396, 1472416, 1472408, 1472400, 1472424, 1472432, 1472428, 1472436, 1472584, 1472536, 1472540, 1472560, 1472552, 1472544, 1472568, 1472576, 1472572, 1472580, 1472682, 1474692, 1474684, 1474688, 1475096, 1472684, 1472688, 1472692, 1472708, 1474960, 1474980, 1472704, 1475040, 1472696, 1472700, 1472720, 1472716, 1472920, 1472916, 1451360, 1451356, 1451352, 1451345, 1451544, 1451536, 1451528, 1451520, 1451504, 1451496, 1451488, 1451480, 1451472, 1451464, 1451456, 1451448, 1451440, 1451432, 1451424, 1451416, 1451408, 1451400, 1451392, 1451384, 1451376, 1051109, 1051102, 1474352, 1474348, 1474360, 1474356, 1474376, 1474372, 1474364, 1474368, 1474384, 1474380, 1474392, 1474388, 1474396, 1474400, 1474404, 1474412, 1474408, 1474420, 1474416, 1474428, 1474424, 1474436, 1474432, 1474452, 1474448, 1474460, 1474440, 1474444, 1474480, 1474472, 1474488, 1474464, 1474468, 1474496, 1474492, 1474504, 1474500, 1474512, 1474508, 1474520, 1474516, 1474528, 1474524, 1474536, 1474532, 1474544, 1474540, 1474552, 1474548, 1474560, 1474556, 1474568, 1474564, 1474576, 1474572, 1474584, 1474580, 1474592, 1474596, 1474588, 1474604, 1474608, 1474600, 1474616, 1474612, 1474620, 1474628, 1474624, 1474632, 1474640, 1474636, 1474648, 1474644, 1463392, 1452576, 1452584, 1050014, 1050018, 1452596, 1452604, 1452612, 1473184, 1473180, 1473496, 1473339, 1473332, 1473328, 1048693, 1048689, 1473351, 1473344, 1473340, 1048700, 1048696, 1473363, 1473356, 1473352, 1048674, 1048671, 1473375, 1473368, 1473364, 1048687, 1048679, 1473387, 1473380, 1473376, 1473399, 1473392, 1473388, 1048707, 1048703, 1473411, 1473404, 1473400, 1473423, 1473416, 1473412, 1049767, 1049765, 1473435, 1473428, 1473424, 1049783, 1049781, 1473447, 1473440, 1473436, 1050012, 1050010, 1473459, 1473452, 1473448, 1050716, 1050714, 1473471, 1473464, 1473460, 1048797, 1048795, 1473483, 1473476, 1473472, 1049862, 1049860, 1473495, 1473488, 1473484, 1049292, 1049290, 1473192, 1473672, 1473188, 1473200, 1473196, 1473968, 1473691, 1473684, 1473680, 1048636, 1048633, 1473703, 1473696, 1473692, 1473715, 1473708, 1473704, 1049899, 1049895, 1473727, 1473720, 1473716, 1049827, 1049823, 1473739, 1473732, 1473728, 1048712, 1048710, 1473751, 1473744, 1473740, 1473763, 1473756, 1473752, 1473775, 1473768, 1473764, 1048853, 1048849, 1473787, 1473780, 1473776, 1049465, 1049457, 1473799, 1473792, 1473788, 1049452, 1049449, 1473811, 1473804, 1473800, 1473823, 1473816, 1473812, 1473835, 1473828, 1473824, 1049802, 1049800, 1473847, 1473840, 1473836, 1050816, 1050814, 1473859, 1473852, 1473848, 1049485, 1049483, 1473871, 1473864, 1473860, 1049384, 1049382, 1473883, 1473876, 1473872, 1473895, 1473888, 1473884, 1049771, 1049769, 1473907, 1473900, 1473896, 1049821, 1049819, 1473919, 1473912, 1473908, 1049910, 1049908, 1473931, 1473924, 1473920, 1049691, 1049689, 1473943, 1473936, 1473932, 1048988, 1048986, 1473955, 1473948, 1473944, 1048793, 1048791, 1473967, 1473960, 1473956, 1050806, 1050804, 1473208, 1473204, 1474272, 1473216, 1474312, 1474299, 1474292, 1474288, 1474311, 1474304, 1474300, 1473212, 1473224, 1474344, 1473220, 1474343, 1474332, 1474331, 1474320, 1473225, 1468247, 1468236, 1473240, 1473236, 1473232, 1473228, 1473239, 1473241, 1468259, 1468248, 1473256, 1473252, 1473248, 1473244, 1473255, 1473272, 1473268, 1473264, 1473260, 1473271, 1473288, 1473284, 1473280, 1473276, 1473287, 1473304, 1473300, 1473296, 1473292, 1473303, 1473320, 1473316, 1473312, 1473308, 1473319, 1474676, 1474668, 1474680, 1474672, 1474956, 1470804, 1475016, 1475012, 1475008, 1474972, 1474968, 1474964, 1474996, 1475036, 1475032, 1456384, 1470808, 1051130, 1050925, 1051032, 1051045, 1475104, 1456820, 1456856, 1456864, 1456872, 1456880, 1456888, 1456896, 1475156, 1475108, 1475112, 1475116, 1475120, 1475124, 1475128, 1475132, 1475140, 1475148, 1459144, 1459296, 1459288, 1461336, 1461344, 1459192, 1459184, 1459176, 1459168, 1459160, 1459152, 1459200, 1459280, 1459272, 1459264, 1459256, 1459248, 1459240, 1459232, 1459224, 1459216, 1459208, 1475172, 1471216, 1470944, 1050836, 1471080, 1463617, 1463873, 1465440, 1465535, 1466064, 1466096, 1466056, 1477280, 1477728, 1477736, 1477740, 1477732, 1477748, 1477700, 1477704, 1477272, 1477292, 1477288, 1477708, 1477692, 1477688, 1477572, 1477560, 1477564, 1477580, 1477568, 1477588, 1477576, 1477584, 1507276, 1477744, 1477284, 1477268, 1477772, 1477256, 1477304, 1477260, 1477264, 1477276, 1477696, 1477716, 1477712}

func (m *Module) Initialize() {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn18(m)
}
func (m *Module) MecabStrerror(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn100(m, l0)
}
func (m *Module) MecabDestroy(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn101(m, l0)
}
func (m *Module) MecabSparseTostr2(l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn102(m, l0, l1, l2)
}
func (m *Module) MecabSparseTonode2(l0 int32, l1 int32, l2 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn103(m, l0, l1, l2)
}
func (m *Module) MecabParseLattice(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn104(m, l0, l1)
}
func (m *Module) MecabLatticeNew() int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn105(m)
}
func (m *Module) MecabLatticeDestroy(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn106(m, l0)
}
func (m *Module) MecabLatticeClear(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn107(m, l0)
}
func (m *Module) MecabLatticeIsAvailable(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn108(m, l0)
}
func (m *Module) MecabLatticeGetBosNode(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn109(m, l0)
}
func (m *Module) MecabLatticeGetEosNode(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn110(m, l0)
}
func (m *Module) MecabLatticeGetSentence(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn111(m, l0)
}
func (m *Module) MecabLatticeSetSentence2(l0 int32, l1 int32, l2 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn112(m, l0, l1, l2)
}
func (m *Module) MecabLatticeNext(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn113(m, l0)
}
func (m *Module) MecabLatticeGetRequestType(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn114(m, l0)
}
func (m *Module) MecabLatticeSetRequestType(l0 int32, l1 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn115(m, l0, l1)
}
func (m *Module) MecabLatticeTostr(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn116(m, l0)
}
func (m *Module) MecabLatticeStrerror(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn117(m, l0)
}
func (m *Module) MecabModelNew(l0 int32, l1 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn118(m, l0, l1)
}
func (m *Module) MecabModelNewTagger(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn119(m, l0)
}
func (m *Module) MecabModelNewLattice(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn120(m, l0)
}
func (m *Module) Free(l0 int32) {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	fn1063(m, l0)
}
func (m *Module) Malloc(l0 int32) int32 {
	defer func(old bool) {
		setPanicOnFault(old)
		if r := recover(); r != nil {
			panic(memoryAccessTrap(m, r))
		}
	}(setPanicOnFault(true))
	return fn1060(m, l0)
}

// Memory returns the linear memory. A memory in a guarded reservation
// (on 64-bit linux and darwin) lives outside the Go heap, so
// the slice is valid only while m is reachable and its memory has
// not been released.
func (m *Module) Memory() []byte {
	return m.memory
}

// GrowMemory grows the module's linear memory by pages wasm pages (64 KiB
// each), as memory.grow does when the guest executes it, and returns the
// previous size in pages, or -1 when the memory cannot grow that far. It is
// the embedder's side of memory.grow: a module that imports its memory is
// given its size this way before it runs. It must not be called while
// guest code runs on another goroutine, unless the memory is shared.
func (m *Module) GrowMemory(pages int32) int32 {
	return memoryGrow(m, pages)
}

// ReleaseMemory gives back now the address space the runtime reserved for
// the module's linear memory (on 64-bit linux and darwin), instead of when
// the garbage collector finds the module unreachable: a process that makes
// modules faster than it collects them runs out of address space. Nothing
// may run the module's code or touch its memory any more; the module is left
// without a memory. A memory the constructor was handed stays its caller's
// to release (UnmapMemory), and a heap memory the collector's.
func (m *Module) ReleaseMemory() {
	releaseMemory(m)
}

// ui32 / ui64 reinterpret a signed integer as its unsigned bit
// equivalent at runtime. Used for the operands of wasm unsigned
// comparisons and shifts (i32.lt_u, i32.shr_u etc.) that may be
// constant expressions — emitting `uint32(int32(-N))` directly fails
// Go's compile-time constant rule because the negative typed constant
// isn't representable in uint32; routing through these function-call
// boundaries forces runtime conversion. An operand that is never
// constant is converted with plain uint32 / uint64 instead.
func ui32(x int32) uint32 { return uint32(x) }

func ui64(x int64) uint64 { return uint64(x) }

// b2i32 materialises a wasm comparison result — an i32 that is 0 or 1 — from
// the Go bool the comparison expression evaluates to.
//
// It exists as a named helper rather than an inline `func() int32 { ... }()`
// because the gcasm backend requires every direct call left in the compiled
// output to be either a package-local FnN or something the Go inliner removed.
// A func literal is normally inlined at its call site, but the inliner gives up
// once the ENCLOSING function grows past its budget — and a single wasm function
// can translate to tens of thousands of lines of Go, as an interpreter's
// bytecode dispatch loop does. The literal is then outlined into a real closure
// symbol (FnN.funcA.funcB), which reaches the assembler as a direct call gcasm
// cannot marshal. A named helper this small is always inlined, and if it ever
// were not, it would fail loudly at its own symbol rather than as a nested
// closure.
func b2i32(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

//go:noinline
func wasm_trap_div_zero() { panic("wasm: integer divide by zero") }

//go:noinline
func wasm_trap_int_overflow() { panic("wasm: integer overflow") }

//go:noinline
func wasm_trap_invalid_conv() { panic("wasm: invalid conversion to integer") }

//go:noinline
func wasm_trap_unreachable() { panic("wasm: unreachable") }

//go:noinline
func wasm_trap_memfill_oob() { panic(memoryOutOfBounds{}) }

//go:noinline
func wasm_trap_memcopy_oob() { panic(memoryOutOfBounds{}) }

// wasm_trap_memory_oob panics with memoryOutOfBounds: the target of the
// memory64 access checks, in generated code and in asm (directly, or
// through the asm bundle's gcasmTrapMemoryOOB).
//
//go:noinline
func wasm_trap_memory_oob() { panic(memoryOutOfBounds{}) }

func i32_div_s(x, y int32) int32 {
	if y == -1 && x == math.MinInt32 {
		wasm_trap_int_overflow()
	}
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i64_div_s(x, y int64) int64 {
	if y == -1 && x == math.MinInt64 {
		wasm_trap_int_overflow()
	}
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i32_div_u(x, y uint32) uint32 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i64_div_u(x, y uint64) uint64 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x / y
}

func i32_rem_s(x, y int32) int32 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	if y == -1 {

		return 0
	}
	return x % y
}

func i64_rem_s(x, y int64) int64 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	if y == -1 {
		return 0
	}
	return x % y
}

func i32_rem_u(x, y uint32) uint32 {
	if y == 0 {
		wasm_trap_div_zero()
	}
	return x % y
}

func i32_rotl(x, y int32) int32 { return int32(bits.RotateLeft32(uint32(x), int(y&31))) }

func i32_rotr(x, y int32) int32 { return int32(bits.RotateLeft32(uint32(x), -int(y&31))) }

func f64_abs(x float64) float64 {
	return math.Float64frombits(math.Float64bits(x) &^ (1 << 63))
}

func f64_neg(x float64) float64 {
	return math.Float64frombits(math.Float64bits(x) ^ (1 << 63))
}

func f64_copysign(x, y float64) float64 { return math.Copysign(x, y) }

func i32_trunc_sat_f64_s(x float64) int32 {
	if x != x {
		return 0
	}
	if x <= -2147483648.0 {
		return math.MinInt32
	}
	if x >= 2147483648.0 {
		return math.MaxInt32
	}
	return int32(x)
}

func i32_trunc_sat_f64_u(x float64) int32 {
	if x != x || x <= 0 {
		return 0
	}
	if x >= 4294967296.0 {
		return -1
	}
	return int32(uint32(x))
}

// memorySize returns the current size of m.memory in wasm pages (each
// page is 64 KiB).
func memorySize(m *Module) int32 {
	return int32(m.memSize.Load() >> 16)
}

// wasmMemHardCap is the implementation limit on linear-memory size:
// 65534 pages, two short of wasm32's architectural 65536. Growth past
// it fails with -1 like any resource limit (the JS API allows an
// engine to refuse any grow). Keeping memSize strictly below 2^32
// minus a 128 KiB margin is what makes the coalesced SIMD bounds check
// (simd_v128_load_rng) exact: a group whose unwrapped address range
// reaches past memSize can then never be a group whose members all
// individually landed in bounds via u32 wraparound.
//
// A function rather than a const because the helper extractor carries
// only function declarations into the output (it must stay in sync
// with codegen's wasmMemHardCapBytes).
func wasmMemHardCap() uint64 { return (1 << 32) - (1 << 17) }

// initLinearMemory returns m's linear memory, minBytes long (see
// adoptLinearMemory). It panics when the host refuses the reservation:
// running without one would leave guest accesses unconfined.
func initLinearMemory(m *Module, minBytes, capBytes uint64) []byte {
	mem, err := adoptLinearMemory(m, minBytes, capBytes)
	if err != nil {
		panic("wasm2go: " + err.Error())
	}
	return mem
}

// reservationLimit is how far m's memory may grow in the reservation the
// runtime makes for it: linearMemoryLimit, or where each instance has a
// limit of its own (linearMemoryInstanceLimit), m's limit, maxMem, which
// the generated code compares m's memory64 accesses with. The constructor
// sets maxMem before it allocates the memory.
func reservationLimit(m *Module) uint64 {
	if linearMemoryInstanceLimit {
		return min(m.maxMem, linearMemoryLimit)
	}
	return linearMemoryLimit
}

// adoptLinearMemory allocates a linear memory for m: in a guarded reservation
// where the host supports one (see newLinearMemory), recorded in m.memReserve,
// and otherwise on the heap with capBytes capacity. The reservation is not Go
// heap. Its release is tied to m.threads, which m and every wasi-threads agent
// copy of it share (and which, holding pointers, is never a tiny allocation
// whose cleanup could be held back by its neighbours), so it is released once
// none of them is reachable — and a slice of it is valid only while one is.
func adoptLinearMemory(m *Module, minBytes, capBytes uint64) ([]byte, error) {
	mem, reserve, err := newLinearMemory(minBytes, capBytes, reservationLimit(m))
	if err != nil {
		return nil, err
	}
	if reserve != nil {
		m.memReserve = reserve
		c := runtime.AddCleanup(m.threads, releaseLinearMemory, reserve)
		m.threads.memCleanup = &c
	}
	return mem, nil
}

// releaseMemory gives back now the reservation the runtime made for m's
// memory, instead of when the garbage collector finds the instance
// unreachable: a reservation is address space, which a process that makes
// instances faster than it collects them runs out of. The caller vouches
// that nothing runs the instance's code or touches its memory any more;
// the instance is left without a memory. A memory the constructor was
// handed stays its caller's to release, and heap memory the collector's.
// Once the runtime has made a reservation for m, the memory never moves
// again, so the reservation is m.memReserve.
func releaseMemory(m *Module) {
	c := m.threads.memCleanup

	if c == nil || m.memReserve == nil {
		return
	}
	c.Stop()
	m.threads.memCleanup = nil
	reserve := m.memReserve
	m.memory, m.memReserve, m.M = nil, nil, nil
	m.memSize.Store(0)
	releaseLinearMemory(reserve)
}

// adoptCallerMemory returns the memory a constructor was handed, memSize
// bytes of which are the guest's, as the instance's memory; shared tells a
// shared memory, whose slice spans the whole memory handed in.
//
// Where memory is not guarded it is taken as it is. A mapping of
// linearmem's (SharedImage.Memory, MapMemory, ForkMemory) is taken in
// place: the pages past it fault, and those past memory.size are closed
// too, so that an access there traps; memory.grow opens them again as far
// as the mapping reaches (m.memReserve) and moves the memory into a
// reservation of the instance's own past that, as it moves a Go
// allocation: a mapping of a file has no file under its reservation's
// tail. The mapping stays its caller's to release. A shared
// memory's pages stay open as far as the mapping: other agents use them as
// memSize grows. Any other memory (a Go allocation) has nothing past it to
// fault on, so its first memSize bytes are copied into a reservation of the
// instance's own, which grows as far as the memory handed in; that memory
// is then no longer the guest's.
func adoptCallerMemory(m *Module, memory []byte, memSize uint64, shared bool) []byte {
	if !guardedLinearMemory {
		return memory
	}
	if reserve, ok := linearMappingReservation(memory); ok {
		if linearMemoryInstanceLimit {

			m.maxMem = min(m.maxMem, uint64(len(reserve))-linearMemoryGuard)
		}
		if shared {
			return memory
		}
		if err := decommitLinearMemory(reserve, memSize, uint64(len(memory))); err != nil {
			panic("wasm2go: " + err.Error())
		}
		m.memReserve = reserve[:len(memory)]
		return reserve[:memSize:memSize]
	}
	if memSize > linearMemoryLimit {
		panic("wasm2go: memory size exceeds the memory's limit")
	}
	open := memSize
	if shared {
		open = min(uint64(len(memory)), linearMemoryLimit)
	}
	mem, err := adoptLinearMemory(m, open, uint64(len(memory)))
	if err != nil {
		panic("wasm2go: " + err.Error())
	}
	copy(mem, memory[:memSize])
	return mem
}

// memoryAccessTrap maps a value recovered at an export entry point: a memory
// fault inside m's guarded linear-memory reservation is a guest out-of-bounds
// access and becomes the wasm trap, any other fault is a host bug and is
// re-raised, and every other value passes through unchanged.
func memoryAccessTrap(m *Module, r any) any {
	f, ok := r.(interface{ Addr() uintptr })
	if !ok {
		return r
	}
	if guardedLinearMemory && uint64(f.Addr()-uintptr(m.M)) < reservationLimit(m)+linearMemoryGuard {
		return memoryOutOfBounds{}
	}
	panic(r)
}

// setPanicOnFault is debug.SetPanicOnFault for the generated entry points,
// which call it without importing runtime/debug next to parameters named
// after the module's imports.
func setPanicOnFault(enabled bool) bool { return debug.SetPanicOnFault(enabled) }

// memoryGrow grows m.memory by n wasm pages (64 KiB each). Returns the
// previous page count, or -1 if the new size would exceed maxMem or
// wasmMemHardCap. n may be 0, which simply returns the current size.
//
// len(m.memory) must always equal the exact wasm memory size (memory.size
// and every bounds check depend on it), but the backing array is grown
// GEOMETRICALLY: a sequence of small memory.grow calls — which a C++ heap
// does constantly during start-up — would otherwise reallocate and recopy
// the whole linear memory on every page, i.e. O(n^2) total copying. Spare
// capacity makes the common grow a zero-copy reslice and amortizes the
// reallocations to O(n).
func memoryGrow(m *Module, n int32) int32 {

	m.memMu.Lock()
	defer m.memMu.Unlock()
	cur := m.memSize.Load()
	prev := int32(cur >> 16)
	if n == 0 {
		return prev
	}
	if n < 0 {
		return -1
	}
	want := cur + uint64(n)*65536
	if m.maxMem != 0 && want > m.maxMem {
		return -1
	}
	if want > wasmMemHardCap() {
		return -1
	}
	if m.memShared {

		if want > uint64(len(m.memory)) {
			return -1
		}
		m.memSize.Store(want)
		return prev
	}
	if m.memReserve != nil && want <= uint64(len(m.memReserve)) {

		if err := commitLinearMemory(m.memReserve, cur, want); err != nil {

			println("wasm2go: memory.grow:", err.Error())
			return -1
		}
		m.memory = m.memReserve[:want:want]
		m.memSize.Store(want)
		return prev
	}
	if want <= uint64(cap(m.memory)) {

		m.memory = m.memory[:want]
		m.memSize.Store(want)
		return prev
	}

	newCap := uint64(cap(m.memory)) * 2
	if newCap < want {
		newCap = want
	}
	if m.maxMem != 0 && newCap > m.maxMem {
		newCap = m.maxMem
	}
	if newCap > wasmMemHardCap() {
		newCap = wasmMemHardCap()
	}

	grown, err := adoptLinearMemory(m, want, newCap)
	if err != nil {

		println("wasm2go: memory.grow:", err.Error())
		return -1
	}
	copy(grown, m.memory)
	m.memory = grown
	m.memSize.Store(want)

	m.M = unsafe.Pointer(unsafe.SliceData(m.memory))
	return prev
}

// accessMemory runs f with the module's current linear memory while
// holding the same lock memoryGrow takes to mutate the memory slice
// header or relocate its backing array. It is the ONE safe way to
// touch linear memory from OUTSIDE the module's execution goroutine —
// e.g. a watchdog goroutine raising CPython's eval-breaker bit while
// an evaluation is running. For the duration of f the memory can
// neither be resliced nor relocated, so f's writes land in the array
// the guest observes; a grow that raced in just before blocks until f
// returns and then copies f's writes forward with the rest of the
// contents. Determinism notes for callers:
//
//   - f MUST NOT call back into the module or into memoryGrow — that
//     would self-deadlock.
//   - f should be short: a running guest blocks inside memory.grow
//     until f returns (ordinary guest loads/stores do not block).
//   - Bytes the guest reads or writes concurrently with f (that is
//     the point of an eval-breaker-style flag) are exchanged with
//     plain single-word accesses; keep such shared words
//     word-aligned and word-sized.
func accessMemory(m *Module, f func(mem []byte)) {
	m.memMu.Lock()
	defer m.memMu.Unlock()
	f(m.memory)
}

func i32_div_u_s(x, y int32) int32 { return int32(i32_div_u(uint32(x), uint32(y))) }
func i32_rem_u_s(x, y int32) int32 { return int32(i32_rem_u(uint32(x), uint32(y))) }
func i64_div_u_s(x, y int64) int64 { return int64(i64_div_u(uint64(x), uint64(y))) }

// The explicit same-type conversions are NOT redundant: they are
// rounding points. Once these helpers inline, gc is free to fuse a
// multiply feeding an add into a single FMA — legal Go, but wasm
// requires every operation individually rounded, and a fused result
// diverges from every wasm runtime (bitwise, and observably in greedy
// sampling). A float conversion forces the intermediate rounding and
// forbids the fusion (spec: Conversions, "rounds to the precision of
// the target type"; the same rule math.FMA documents).
func f32_add(x, y float32) float32 { return float32(x + y) }

func f32_mul(x, y float32) float32 { return float32(x * y) }

func f64_add(x, y float64) float64 { return float64(x + y) }
func f64_sub(x, y float64) float64 { return float64(x - y) }
func f64_mul(x, y float64) float64 { return float64(x * y) }
func f64_div(x, y float64) float64 { return float64(x / y) }

func i32_clz(x int32) int32 { return int32(bits.LeadingZeros32(uint32(x))) }
func i32_ctz(x int32) int32 { return int32(bits.TrailingZeros32(uint32(x))) }

func i64_clz(x int64) int64 { return int64(bits.LeadingZeros64(uint64(x))) }

func f64_trunc(x float64) float64 { return math.Trunc(x) }

func f32_ge(x, y float32) int32 {
	if x >= y {
		return 1
	}
	return 0
}

func f64_eq(x, y float64) int32 {
	if x == y {
		return 1
	}
	return 0
}
func f64_ne(x, y float64) int32 {
	if x != y {
		return 1
	}
	return 0
}
func f64_lt(x, y float64) int32 {
	if x < y {
		return 1
	}
	return 0
}
func f64_gt(x, y float64) int32 {
	if x > y {
		return 1
	}
	return 0
}

func f64_ge(x, y float64) int32 {
	if x >= y {
		return 1
	}
	return 0
}

func i32_wrap_i64(x int64) int32       { return int32(x) }
func i64_extend_i32_s(x int32) int64   { return int64(x) }
func i64_extend_i32_u(x int32) int64   { return int64(uint32(x)) }
func f32_demote_f64(x float64) float32 { return float32(x) }
func f64_promote_f32(x float32) float64 {

	if math.IsNaN(float64(x)) {

		return float64(x)
	}
	return float64(x)
}

func f32_convert_i32_s(x int32) float32 { return float32(x) }

func f64_convert_i32_s(x int32) float64 { return float64(x) }
func f64_convert_i32_u(x int32) float64 { return float64(uint32(x)) }
func f64_convert_i64_s(x int64) float64 { return float64(x) }

func i64_reinterpret_f64(x float64) int64 { return int64(math.Float64bits(x)) }

func f64_reinterpret_i64(x int64) float64 { return math.Float64frombits(uint64(x)) }

func i32_extend8_s(x int32) int32  { return int32(int8(x)) }
func i32_extend16_s(x int32) int32 { return int32(int16(x)) }

// freshPagesMin is the least zero fill that fillZero hands back to the OS
// instead of writing: below it, the system call and the page faults that
// bring the pages back cost more than the writes they save. A function, as
// the helpers a module uses are taken with the functions they call.
func freshPagesMin() int { return 1 << 20 }

// fillZero writes zeros over b, a part of m's memory. Writing a zero still
// gives the page memory of its own, so a large fill over a reservation the
// runtime made for m (private, anonymous memory) replaces its whole pages
// with fresh ones instead (zeroLinearPages): they read as zero and hold no
// memory until the guest touches them again. A start function that zeroes
// a large bss, for instance, then costs nothing. A shared memory is always
// written: the other agents use its pages while they would be replaced.
func fillZero(m *Module, b []byte) {
	if len(b) >= freshPagesMin() && !m.memShared && m.threads != nil &&
		m.threads.memCleanup != nil && zeroLinearPages(b) {
		return
	}
	clear(b)
}

func memoryFill(m *Module, dst int32, val int32, n int32) {
	if n == 0 {
		return
	}
	end := uint64(uint32(dst)) + uint64(uint32(n))
	if end > m.memSize.Load() {
		wasm_trap_memfill_oob()
	}
	b := m.memory[uint32(dst):uint32(end)]
	v := byte(val)

	if v == 0 {
		fillZero(m, b)
		return
	}
	b[0] = v
	for filled := 1; filled < len(b); filled *= 2 {
		copy(b[filled:], b[:filled])
	}
}

func memoryCopy(m *Module, dst int32, src int32, n int32) {
	if n == 0 {
		return
	}
	srcEnd := uint64(uint32(src)) + uint64(uint32(n))
	dstEnd := uint64(uint32(dst)) + uint64(uint32(n))
	if size := m.memSize.Load(); srcEnd > size || dstEnd > size {
		wasm_trap_memcopy_oob()
	}
	copy(m.memory[uint32(dst):uint32(dstEnd)], m.memory[uint32(src):uint32(srcEnd)])
}

// stopAgents ends the waits of m's agents on its memory with end, the end of
// the instance (threadPool.stop). The WASI host calls it when the instance
// ends.
func stopAgents(m *Module, end any) { m.threads.stop(end) }

// onAgentEnd has ended told of each agent of m's instance whose goroutine has
// returned, with the agent's module, once it has: the WASI host forgets the
// thread then. The last call's ended is the one.
func onAgentEnd(m *Module, ended func(agent *Module)) {
	m.threads.parkMu.Lock()
	defer m.threads.parkMu.Unlock()
	m.threads.ended = ended
}

var spinAgents int32
var spinOversubscribed uint32

type threadPool struct {
	nextTID atomic.Int32
	wg      sync.WaitGroup

	parkMu sync.Mutex
	parked map[uint64][]chan struct{}
	// end is what the instance ended with once it has (stop): the waits on
	// its memory end with it. Guarded by parkMu.
	end any
	// ended is told of each agent whose goroutine has returned
	// (onAgentEnd). Guarded by parkMu.
	ended func(agent *Module)
	// parkedHook, when not nil, is told the address of each wait once it is
	// parked: a test's notice that a waiter is there to be released.
	parkedHook chan<- uint64
	// memCleanup releases the reservation the runtime made for the
	// instance's memory once neither the Module nor an agent copy of it is
	// reachable (adoptLinearMemory); releaseMemory stops it when it gives
	// the reservation back first, so that it cannot unmap a later mapping
	// at the same address. Nil when the runtime made no reservation, or
	// once it has been given back.
	memCleanup *runtime.Cleanup
}

// stop ends the waits of the agents on the memory once the instance has
// ended with end, the panic value its threads unwind with: every parked
// waiter is released, and a wait that is released or begins from then on
// panics with end. The first end is the one.
func (p *threadPool) stop(end any) {
	p.parkMu.Lock()
	defer p.parkMu.Unlock()
	if p.end != nil {
		return
	}
	p.end = end
	for _, waiters := range p.parked {
		for _, ch := range waiters {
			close(ch)
		}
	}
	p.parked = nil
}

// endIfStopped panics with the end of the instance once it has ended (stop).
func (p *threadPool) endIfStopped() {
	p.parkMu.Lock()
	end := p.end
	p.parkMu.Unlock()
	if end != nil {
		panic(end)
	}
}

// agentEnded tells the ended of onAgentEnd, if any, of agent, whose goroutine
// is returning.
func (p *threadPool) agentEnded(agent *Module) {
	p.parkMu.Lock()
	ended := p.ended
	p.parkMu.Unlock()
	if ended != nil {
		ended(agent)
	}
}

// wake releases up to count waiters on ea and reports how many it woke.
func (p *threadPool) wake(ea uint64, count int32) int32 {
	p.parkMu.Lock()
	defer p.parkMu.Unlock()
	waiters := p.parked[ea]
	n := int32(len(waiters))
	if count >= 0 && count < n {
		n = count
	}
	for _, ch := range waiters[:n] {
		close(ch)
	}
	if int(n) == len(waiters) {
		delete(p.parked, ea)
	} else {
		p.parked[ea] = waiters[n:]
	}
	return n
}

// memoryOutOfBounds is the trap value of every out-of-bounds linear-memory
// access: a wasm32 access faulting in its guard reservation, a memory64
// access past its memory, and the range checks of the bulk, atomic and SIMD
// helpers. It is an error: Inv_* entry points wrap it (%w) into the error
// they return, and direct exports and constructors panic with it. The type
// is unexported, so only code inside the generated package can name it;
// there all its values are equal and compare with == or errors.Is.
type memoryOutOfBounds struct{}

func (memoryOutOfBounds) Error() string { return "wasm: memory access out of bounds" }

// saveGlobals returns the module's mutable globals, in a form that can be handed back
// to restoreGlobals. It is how a snapshot of an instance captures the state that does not
// live in linear memory.
func saveGlobals(m *Module) []uint64 {
	g := make([]uint64, 1)
	g[0] = uint64(uint32(m.g0))
	return g
}

// restoreGlobals puts a snapshot's globals back. A snapshot from a different module (or a
// different build of the same one) has a different global count; rather than
// index out of bounds, take what fits and leave the rest at their declared
// initializers.
func restoreGlobals(m *Module, g []uint64) {
	if len(g) != 1 {
		return
	}
	m.g0 = int32(uint32(g[0]))
}

//go:embed data.bin
var wasm2goData_data_bin []byte
