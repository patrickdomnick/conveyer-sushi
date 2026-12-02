package sim

import "math"

const (
	MaxNodes     = 64
	MaxEdges     = 96
	MaxProps     = 32
	MaxTravelers = 40
	MaxUndo      = 512

	SceneHeaderFloats      = 32 // 8 x vec4<f32>
	ScenePaletteFloats     = ThemePaletteColors * 4
	SceneNodesOffset       = SceneHeaderFloats + ScenePaletteFloats
	SceneEdgesOffset       = SceneNodesOffset + MaxNodes*8
	ScenePropsOffset       = SceneEdgesOffset + MaxEdges*8
	SceneTravelersOffset   = ScenePropsOffset + MaxProps*8
	SceneFloats            = SceneTravelersOffset + MaxTravelers*8 // 1920 floats (7680 bytes)
	StateFloats            = 36
	NodeTelemetryFloats    = MaxNodes * 8
	EdgeTelemetryFloats    = MaxEdges * 8
	PropTelemetryFloats    = MaxProps * 8
	CustomLevelBufFloats   = 256
)

const (
	ModeCampaign = 0
	ModeDaily    = 1
	ModeRandom   = 2
	ModeCustom   = 3
)

const (
	PhasePlaying  = 0
	PhaseComplete = 1
)

const (
	AlertNone         = 0
	AlertCrossing     = 1
	AlertCapacity     = 2
	AlertDisconnected = 3
	AlertPortClosed   = 4
)

// Packed NodeItem.info.z flags (11 bits -> 100% exact integer in float32)
const (
	NodeFlagSelected      = 1 << 0
	NodeFlagSatisfied     = 1 << 1
	NodeFlagIsolated      = 1 << 2
	NodeFlagError         = 1 << 3
	NodeFlagValidNeighbor = 1 << 4
	NodeFlagLimitless     = 1 << 5
	NodeFlagDirShift      = 6 // bits 6..9: N(64), E(128), S(256), W(512)
	NodeFlagHovered       = 1 << 10
)

// Packed EdgeItem.info.w flags
const (
	EdgeFlagHovered   = 1 << 0
	EdgeFlagOverpass  = 1 << 1
	EdgeFlagPortBlock = 1 << 2
)

type NodeState struct {
	Col        int
	Row        int
	Target     int
	Limitless  bool
	DirMask    int
	Connected  int
	WorldX     float32
	WorldZ     float32
	PulseTimer float32
	ErrorTimer float32
	Isolated   bool
}

type EdgeState struct {
	A              int
	B              int
	Count          int // 0, 1, or 2
	SolutionCount  int // verified solution weight (for testing/validation only, never rendered)
	IsHorizontal   bool
	PortBlocked    bool
	HasPassthrough bool
	AnimProgress   float32
	FlashTimer     float32
	StyleSeed      float32
}

type PropState struct {
	Col      int
	Row      int
	Kind     int // PropRoadblock or PropPassthrough
	WorldX   float32
	WorldZ   float32
	HasH     bool
	HasV     bool
	Timer    float32
	Seed     float32
}

type UndoEntry struct {
	EdgeIdx   int
	PrevCount int
	NewCount  int
}

type TravelerState struct {
	Active   bool
	EdgeIdx  int
	Lane     int     // 0=center, -1=neg lane, +1=pos lane
	T        float32 // 0..1 along edge A->B
	Dir      float32 // +1 or -1
	Speed    float32
	Variant  int // 0..3 per-theme visual variety
	WorldX   float32
	WorldY   float32
	WorldZ   float32
	YawAngle float32
	Scale    float32
	Glow     float32
	Phase    float32
	LaneOff  float32 // smoothed lateral offset (world units) so lane changes glide
	LaneInit bool
	HopT     float32 // 0 = idle, 0..1 = progress of a happy hop at a satisfied station
}

// Engine owns the deterministic, zero-allocation Conveyor Sushi simulation.
type Engine struct {
	Mode       int
	LevelID    int
	WorldIdx   int
	Seed       uint32
	MechMask   uint32
	GridCols   int
	GridRows   int
	CellSize   float32
	BoardHalfW float32
	BoardHalfH float32
	BoardOffZ  float32
	ThemeIdx   int

	Phase      int
	FrameCount int
	ElapsedSec float32
	VictoryT   float32

	NodeCount int
	Nodes     [MaxNodes]NodeState

	EdgeCount int
	Edges     [MaxEdges]EdgeState

	PropCount int
	Props     [MaxProps]PropState

	UndoCount int
	UndoStack [MaxUndo]UndoEntry

	Travelers [MaxTravelers]TravelerState

	SelectedNode   int
	HoveredNode    int
	HoveredEdge    int
	SatisfiedCount int
	ActiveBelts    int
	ComponentCount int

	// Guardrail feedback
	AlertKind  int
	AlertTimer float32

	// Live drag gesture state
	DragActive    bool
	DragFromNode  int
	DragWorldX    float32
	DragWorldZ    float32
	DragTargetIdx int
	DragValid     bool

	// Audio event counters (monotonically incremented; TS shell triggers Web Audio)
	PlaceEvents    int
	DoubleEvents   int
	RemoveEvents   int
	BlockedEvents  int
	SatisfyEvents  int
	UndoEvents     int
	SelectEvents   int
	CompleteEvents int
	BounceEvents   int // travelers hopping at satisfied stations (ambient audio tick)

	// Scratch arrays for zero-allocation BFS
	bfsVisited [MaxNodes]bool
	bfsQueue   [MaxNodes]int
	compNodes  [MaxNodes]int

	// Linear-memory ABI buffers read by JS/WebGPU
	Scene          [SceneFloats]float32
	State          [StateFloats]float32
	NodeTelemetry  [NodeTelemetryFloats]float32
	EdgeTelemetry  [EdgeTelemetryFloats]float32
	PropTelemetry  [PropTelemetryFloats]float32
	CustomLevelBuf [CustomLevelBufFloats]float32
}

func (e *Engine) Reset() {
	e.LoadCampaignLevel(0)
}

func (e *Engine) LoadCampaignLevel(index int) {
	if index < 0 || index >= TotalCampaign {
		index = 0
	}
	spec := CampaignLevels[index]
	e.Mode = ModeCampaign
	e.LevelID = spec.ID
	e.WorldIdx = spec.World
	e.Seed = spec.Seed
	e.MechMask = spec.MechMask
	e.ThemeIdx = spec.Theme

	gen := generatePuzzle(spec.Cols, spec.Rows, spec.Seed, spec.MechMask, spec.Difficulty)
	e.loadLevelData(spec.Cols, spec.Rows, gen.nodes[:gen.nodeCnt], gen.props[:gen.propCnt], gen.solEdges[:gen.solCnt])
}

// LoadClassicReference loads the handcrafted 9x9, 23-station Kaiten Classic bonus puzzle.
func (e *Engine) LoadClassicReference() {
	e.Mode = ModeCampaign
	e.LevelID = TotalCampaign // ID 40 = Bonus Classic
	e.WorldIdx = ThemeWoodSushi
	e.Seed = 10000
	e.MechMask = MechNone
	e.ThemeIdx = ThemeWoodSushi
	e.loadLevelData(9, 9, ReferenceKaitenClassicNodes, nil, ReferenceKaitenClassicSolution)
}

func (e *Engine) LoadDaily(dateKey uint32) {
	cols, rows, theme, mechMask, seed := DailySpecForDate(dateKey)
	e.Mode = ModeDaily
	e.LevelID = int(dateKey)
	e.WorldIdx = theme
	e.Seed = seed
	e.MechMask = mechMask
	e.ThemeIdx = theme
	diff := 3
	if cols >= 9 {
		diff = 4
	}
	gen := generatePuzzle(cols, rows, seed, mechMask, diff)
	e.loadLevelData(cols, rows, gen.nodes[:gen.nodeCnt], gen.props[:gen.propCnt], gen.solEdges[:gen.solCnt])
}

func (e *Engine) LoadRandom(seed uint32, diffTier int, themeIdx int) {
	if diffTier < 0 {
		diffTier = 0
	}
	if diffTier > 3 {
		diffTier = 3
	}
	sizes := [4]int{4, 7, 9, 10}
	diffs := [4]int{0, 3, 4, 5}
	mechs := [4]uint32{
		MechNone,
		MechLimitless | MechRoadblock,
		MechLimitless | MechRoadblock | MechDirectional,
		MechAll,
	}
	if themeIdx < 0 || themeIdx >= ThemeCount {
		themeIdx = int(seed % ThemeCount)
	}
	sz := sizes[diffTier]
	e.Mode = ModeRandom
	e.LevelID = int(seed & 0x7fffffff)
	e.WorldIdx = themeIdx
	e.Seed = seed
	e.MechMask = mechs[diffTier]
	e.ThemeIdx = themeIdx
	gen := generatePuzzle(sz, sz, seed, mechs[diffTier], diffs[diffTier])
	e.loadLevelData(sz, sz, gen.nodes[:gen.nodeCnt], gen.props[:gen.propCnt], gen.solEdges[:gen.solCnt])
}

func (e *Engine) LoadCustomGenerated(seed uint32, cols, rows, themeIdx int, mechMask uint32) {
	if cols < 4 {
		cols = 4
	}
	if cols > 10 {
		cols = 10
	}
	if rows < 4 {
		rows = 4
	}
	if rows > 10 {
		rows = 10
	}
	if themeIdx < 0 || themeIdx >= ThemeCount {
		themeIdx = 0
	}
	e.Mode = ModeCustom
	e.LevelID = int(seed & 0x7fffffff)
	e.WorldIdx = themeIdx
	e.Seed = seed
	e.MechMask = mechMask & MechAll
	e.ThemeIdx = themeIdx
	diff := 2
	if cols <= 4 && rows <= 4 {
		diff = 0
	} else if cols <= 5 && rows <= 5 {
		diff = 1
	} else if cols >= 9 || rows >= 9 {
		diff = 5
	} else if cols >= 8 || rows >= 8 {
		diff = 4
	} else if cols >= 7 || rows >= 7 {
		diff = 3
	}
	gen := generatePuzzle(cols, rows, seed, e.MechMask, diff)
	e.loadLevelData(cols, rows, gen.nodes[:gen.nodeCnt], gen.props[:gen.propCnt], gen.solEdges[:gen.solCnt])
}

func (e *Engine) loadLevelData(cols, rows int, nodes []NodeDef, props []PropDef, sol []SolEdgeDef) {
	e.GridCols = cols
	e.GridRows = rows

	maxSpan := float32(cols)
	if float32(rows) > maxSpan {
		maxSpan = float32(rows)
	}
	e.CellSize = 3.90 / maxSpan
	if e.CellSize > 0.86 {
		e.CellSize = 0.86
	}
	e.BoardHalfW = float32(cols) * e.CellSize * 0.5
	e.BoardHalfH = float32(rows) * e.CellSize * 0.5
	e.BoardOffZ = 0.04

	e.Phase = PhasePlaying
	e.FrameCount = 0
	e.ElapsedSec = 0
	e.VictoryT = 0
	e.UndoCount = 0
	e.SelectedNode = -1
	e.HoveredNode = -1
	e.HoveredEdge = -1
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.DragActive = false
	e.DragFromNode = -1
	e.DragTargetIdx = -1
	e.DragValid = false

	e.NodeCount = len(nodes)
	if e.NodeCount > MaxNodes {
		e.NodeCount = MaxNodes
	}
	for i := 0; i < MaxNodes; i++ {
		e.Nodes[i] = NodeState{}
	}
	for i := 0; i < e.NodeCount; i++ {
		nd := nodes[i]
		mask := nd.DirMask
		if mask == 0 {
			mask = DirAll
		}
		wx := (float32(nd.Col) - float32(cols-1)*0.5) * e.CellSize
		wz := (float32(nd.Row)-float32(rows-1)*0.5)*e.CellSize + e.BoardOffZ
		e.Nodes[i] = NodeState{
			Col:       nd.Col,
			Row:       nd.Row,
			Target:    nd.Target,
			Limitless: nd.Limitless,
			DirMask:   mask,
			WorldX:    wx,
			WorldZ:    wz,
		}
	}

	e.PropCount = len(props)
	if e.PropCount > MaxProps {
		e.PropCount = MaxProps
	}
	for i := 0; i < MaxProps; i++ {
		e.Props[i] = PropState{}
	}
	for i := 0; i < e.PropCount; i++ {
		pr := props[i]
		wx := (float32(pr.Col) - float32(cols-1)*0.5) * e.CellSize
		wz := (float32(pr.Row)-float32(rows-1)*0.5)*e.CellSize + e.BoardOffZ
		e.Props[i] = PropState{
			Col:    pr.Col,
			Row:    pr.Row,
			Kind:   pr.Kind,
			WorldX: wx,
			WorldZ: wz,
			Seed:   float32((pr.Col*7 + pr.Row*13 + i*5) % 7),
		}
	}

	e.buildCandidateEdges()

	// Stamp verified solution weights onto candidate edges for tests/validation
	for _, se := range sol {
		a := e.findNodeAtCell(se.C0, se.R0)
		b := e.findNodeAtCell(se.C1, se.R1)
		if ei := e.FindEdge(a, b); ei >= 0 {
			e.Edges[ei].SolutionCount = se.Count
		}
	}

	for i := 0; i < MaxTravelers; i++ {
		e.Travelers[i] = TravelerState{}
	}

	e.recomputeGraph(false)
	e.syncBuffers()
}

func (e *Engine) RestartLevel() {
	for i := 0; i < e.EdgeCount; i++ {
		e.Edges[i].Count = 0
		e.Edges[i].AnimProgress = 0
		e.Edges[i].FlashTimer = 0
	}
	for i := 0; i < e.NodeCount; i++ {
		e.Nodes[i].Connected = 0
		e.Nodes[i].PulseTimer = 0
		e.Nodes[i].ErrorTimer = 0
		e.Nodes[i].Isolated = false
	}
	for i := 0; i < MaxTravelers; i++ {
		e.Travelers[i] = TravelerState{}
	}
	e.Phase = PhasePlaying
	e.VictoryT = 0
	e.UndoCount = 0
	e.SelectedNode = -1
	e.HoveredNode = -1
	e.HoveredEdge = -1
	e.AlertKind = AlertNone
	e.AlertTimer = 0
	e.DragActive = false
	e.DragFromNode = -1
	e.DragTargetIdx = -1
	e.DragValid = false
	e.recomputeGraph(false)
	e.syncBuffers()
}

func (e *Engine) SetTheme(idx int) {
	if idx < 0 || idx >= ThemeCount {
		idx = 0
	}
	e.ThemeIdx = idx
	e.syncBuffers()
}

func (e *Engine) findNodeAtCell(col, row int) int {
	for i := 0; i < e.NodeCount; i++ {
		if e.Nodes[i].Col == col && e.Nodes[i].Row == row {
			return i
		}
	}
	return -1
}

func (e *Engine) propKindAt(col, row int) int {
	for i := 0; i < e.PropCount; i++ {
		if e.Props[i].Col == col && e.Props[i].Row == row {
			return e.Props[i].Kind
		}
	}
	return PropNone
}

// buildCandidateEdges discovers orthogonally visible station pairs, respecting Roadblocks (Special Mechanic 2)
// and recording closed Directional Ports (Special Mechanic 3) & Passthrough cells (Special Mechanic 4).
func (e *Engine) buildCandidateEdges() {
	e.EdgeCount = 0
	for i := 0; i < MaxEdges; i++ {
		e.Edges[i] = EdgeState{}
	}

	for i := 0; i < e.NodeCount; i++ {
		ni := e.Nodes[i]

		// Nearest right neighbor on same row
		bestRight := -1
		bestRightCol := e.GridCols + 1
		// Nearest down neighbor on same col
		bestDown := -1
		bestDownRow := e.GridRows + 1

		for j := 0; j < e.NodeCount; j++ {
			if i == j {
				continue
			}
			nj := e.Nodes[j]
			if nj.Row == ni.Row && nj.Col > ni.Col && nj.Col < bestRightCol {
				bestRightCol = nj.Col
				bestRight = j
			}
			if nj.Col == ni.Col && nj.Row > ni.Row && nj.Row < bestDownRow {
				bestDownRow = nj.Row
				bestDown = j
			}
		}

		if bestRight >= 0 && e.EdgeCount < MaxEdges {
			blockedByRoadblock := false
			hasPass := false
			for c := ni.Col + 1; c < bestRightCol; c++ {
				pk := e.propKindAt(c, ni.Row)
				if pk == PropRoadblock {
					blockedByRoadblock = true
					break
				}
				if pk == PropPassthrough {
					hasPass = true
				}
			}
			if !blockedByRoadblock {
				nj := e.Nodes[bestRight]
				portBlocked := (ni.DirMask&DirE) == 0 || (nj.DirMask&DirW) == 0
				e.Edges[e.EdgeCount] = EdgeState{
					A:              i,
					B:              bestRight,
					IsHorizontal:   true,
					PortBlocked:    portBlocked,
					HasPassthrough: hasPass,
					StyleSeed:      float32((i*7 + bestRight*13) % 4),
				}
				e.EdgeCount++
			}
		}

		if bestDown >= 0 && e.EdgeCount < MaxEdges {
			blockedByRoadblock := false
			hasPass := false
			for r := ni.Row + 1; r < bestDownRow; r++ {
				pk := e.propKindAt(ni.Col, r)
				if pk == PropRoadblock {
					blockedByRoadblock = true
					break
				}
				if pk == PropPassthrough {
					hasPass = true
				}
			}
			if !blockedByRoadblock {
				nj := e.Nodes[bestDown]
				portBlocked := (ni.DirMask&DirS) == 0 || (nj.DirMask&DirN) == 0
				e.Edges[e.EdgeCount] = EdgeState{
					A:              i,
					B:              bestDown,
					IsHorizontal:   false,
					PortBlocked:    portBlocked,
					HasPassthrough: hasPass,
					StyleSeed:      float32((i*11 + bestDown*5 + 1) % 4),
				}
				e.EdgeCount++
			}
		}
	}
}

func (e *Engine) FindEdge(a, b int) int {
	if a < 0 || b < 0 || a >= e.NodeCount || b >= e.NodeCount || a == b {
		return -1
	}
	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		if (ed.A == a && ed.B == b) || (ed.A == b && ed.B == a) {
			return i
		}
	}
	return -1
}

// findCrossingEdge checks Rule 2 with Special Mechanic 4 (Passthrough Overpass allows legal crossing at its cell!).
func (e *Engine) findCrossingEdge(edgeIdx int) int {
	ed := e.Edges[edgeIdx]
	na := e.Nodes[ed.A]
	nb := e.Nodes[ed.B]

	for i := 0; i < e.EdgeCount; i++ {
		if i == edgeIdx || e.Edges[i].Count == 0 {
			continue
		}
		other := e.Edges[i]
		if other.IsHorizontal == ed.IsHorizontal {
			continue
		}
		oa := e.Nodes[other.A]
		ob := e.Nodes[other.B]

		if ed.IsHorizontal {
			cMin, cMax := na.Col, nb.Col
			if cMin > cMax {
				cMin, cMax = cMax, cMin
			}
			rMin, rMax := oa.Row, ob.Row
			if rMin > rMax {
				rMin, rMax = rMax, rMin
			}
			if oa.Col > cMin && oa.Col < cMax && na.Row > rMin && na.Row < rMax {
				if e.propKindAt(oa.Col, na.Row) == PropPassthrough {
					continue // Legal overpass crossing!
				}
				return i
			}
		} else {
			rMin, rMax := na.Row, nb.Row
			if rMin > rMax {
				rMin, rMax = rMax, rMin
			}
			cMin, cMax := oa.Col, ob.Col
			if cMin > cMax {
				cMin, cMax = cMax, cMin
			}
			if na.Col > cMin && na.Col < cMax && oa.Row > rMin && oa.Row < rMax {
				if e.propKindAt(na.Col, oa.Row) == PropPassthrough {
					continue // Legal overpass crossing!
				}
				return i
			}
		}
	}
	return -1
}

func (e *Engine) nodeCanAdd(idx int) bool {
	nd := e.Nodes[idx]
	if nd.Limitless {
		return true
	}
	return nd.Connected < nd.Target
}

func (e *Engine) nodeSatisfied(idx int) bool {
	nd := e.Nodes[idx]
	if nd.Limitless {
		return nd.Connected >= 1
	}
	return nd.Connected == nd.Target
}

func (e *Engine) CycleEdgeByNodes(nodeA, nodeB int) bool {
	idx := e.FindEdge(nodeA, nodeB)
	if idx < 0 {
		return false
	}
	return e.CycleEdge(idx)
}

// CycleEdge enforces strict guardrails (Crossing, Directional Port, Capacity) and cycles 0 -> 1 -> 2 -> 0.
func (e *Engine) CycleEdge(edgeIdx int) bool {
	if e.Phase == PhaseComplete || edgeIdx < 0 || edgeIdx >= e.EdgeCount {
		return false
	}

	ed := &e.Edges[edgeIdx]
	a := ed.A
	b := ed.B
	prev := ed.Count

	if ed.PortBlocked {
		e.Nodes[a].ErrorTimer = 0.50
		e.Nodes[b].ErrorTimer = 0.50
		e.AlertKind = AlertPortClosed
		e.AlertTimer = 1.0
		e.BlockedEvents++
		e.syncBuffers()
		return false
	}

	var next int
	switch prev {
	case 0:
		if blocker := e.findCrossingEdge(edgeIdx); blocker >= 0 {
			e.Edges[blocker].FlashTimer = 0.72
			e.Nodes[a].ErrorTimer = 0.45
			e.Nodes[b].ErrorTimer = 0.45
			e.AlertKind = AlertCrossing
			e.AlertTimer = 0.90
			e.BlockedEvents++
			e.syncBuffers()
			return false
		}
		fullA := !e.nodeCanAdd(a)
		fullB := !e.nodeCanAdd(b)
		if fullA || fullB {
			if fullA {
				e.Nodes[a].ErrorTimer = 0.55
			}
			if fullB {
				e.Nodes[b].ErrorTimer = 0.55
			}
			e.AlertKind = AlertCapacity
			e.AlertTimer = 0.90
			e.BlockedEvents++
			e.syncBuffers()
			return false
		}
		next = 1
	case 1:
		if e.nodeCanAdd(a) && e.nodeCanAdd(b) {
			next = 2
		} else {
			next = 0
		}
	default:
		next = 0
	}

	ed.Count = next
	if next == 1 {
		ed.AnimProgress = 0.05
		e.PlaceEvents++
	} else if next == 2 {
		ed.AnimProgress = 0.35
		e.DoubleEvents++
	} else {
		ed.AnimProgress = 0.0
		e.RemoveEvents++
	}

	e.pushUndo(edgeIdx, prev, next)
	e.SelectedNode = -1

	e.recomputeGraph(true)
	e.syncTravelersPool()
	e.syncBuffers()
	return true
}

// DecrementEdge removes 1 track (2 -> 1 -> 0) for instant PC right-click ergonomics.
func (e *Engine) DecrementEdge(edgeIdx int) bool {
	if e.Phase == PhaseComplete || edgeIdx < 0 || edgeIdx >= e.EdgeCount {
		return false
	}
	ed := &e.Edges[edgeIdx]
	if ed.Count <= 0 {
		return false
	}
	prev := ed.Count
	next := prev - 1
	ed.Count = next
	if next == 0 {
		ed.AnimProgress = 0.0
	}
	e.RemoveEvents++
	e.pushUndo(edgeIdx, prev, next)
	e.SelectedNode = -1
	e.recomputeGraph(true)
	e.syncTravelersPool()
	e.syncBuffers()
	return true
}

func (e *Engine) pushUndo(edgeIdx, prev, next int) {
	if e.UndoCount >= MaxUndo {
		for i := 1; i < MaxUndo; i++ {
			e.UndoStack[i-1] = e.UndoStack[i]
		}
		e.UndoCount = MaxUndo - 1
	}
	e.UndoStack[e.UndoCount] = UndoEntry{
		EdgeIdx:   edgeIdx,
		PrevCount: prev,
		NewCount:  next,
	}
	e.UndoCount++
}

func (e *Engine) Undo() bool {
	if e.UndoCount <= 0 {
		return false
	}
	if e.Phase == PhaseComplete {
		e.Phase = PhasePlaying
		e.VictoryT = 0
	}
	e.UndoCount--
	entry := e.UndoStack[e.UndoCount]
	e.Edges[entry.EdgeIdx].Count = entry.PrevCount
	if entry.PrevCount > 0 {
		e.Edges[entry.EdgeIdx].AnimProgress = 1.0
	} else {
		e.Edges[entry.EdgeIdx].AnimProgress = 0.0
	}
	e.UndoEvents++
	e.SelectedNode = -1
	e.recomputeGraph(false)
	e.syncTravelersPool()
	e.syncBuffers()
	return true
}

func (e *Engine) TapNode(idx int) bool {
	if e.Phase == PhaseComplete || idx < 0 || idx >= e.NodeCount {
		return false
	}
	if e.SelectedNode < 0 {
		e.SelectedNode = idx
		e.SelectEvents++
		e.syncBuffers()
		return true
	}
	if e.SelectedNode == idx {
		e.SelectedNode = -1
		e.syncBuffers()
		return true
	}
	if edgeIdx := e.FindEdge(e.SelectedNode, idx); edgeIdx >= 0 {
		return e.CycleEdge(edgeIdx)
	}
	e.SelectedNode = idx
	e.SelectEvents++
	e.syncBuffers()
	return true
}

// TapWorld handles tapping a station, an active track, or (on desktop/mobile) a valid empty orthogonal corridor.
func (e *Engine) TapWorld(wx, wz float32, allowEmptyCorridor bool) bool {
	if e.Phase == PhaseComplete {
		return false
	}
	if nodeIdx := e.findNodeNear(wx, wz, e.CellSize*0.48); nodeIdx >= 0 {
		return e.TapNode(nodeIdx)
	}
	if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.30, true); edgeIdx >= 0 {
		e.SelectedNode = -1
		return e.CycleEdge(edgeIdx)
	}
	if allowEmptyCorridor {
		if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.28, false); edgeIdx >= 0 {
			e.SelectedNode = -1
			return e.CycleEdge(edgeIdx)
		}
	}
	if e.SelectedNode >= 0 {
		e.SelectedNode = -1
		e.syncBuffers()
	}
	return false
}

// RightClickWorld lets PC mouse players immediately decrement/clear an active track.
func (e *Engine) RightClickWorld(wx, wz float32) bool {
	if e.Phase == PhaseComplete {
		return false
	}
	if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.34, true); edgeIdx >= 0 {
		return e.DecrementEdge(edgeIdx)
	}
	if e.SelectedNode >= 0 {
		e.SelectedNode = -1
		e.syncBuffers()
	}
	return false
}

// HoverWorld updates live PC mouse hover highlights over stations, active tracks, and valid empty corridors.
// Returns 1 if hovering an interactive target (cursor: pointer), else 0.
func (e *Engine) HoverWorld(wx, wz float32) int {
	if e.Phase == PhaseComplete {
		if e.HoveredNode != -1 || e.HoveredEdge != -1 {
			e.HoveredNode = -1
			e.HoveredEdge = -1
			e.syncBuffers()
		}
		return 0
	}
	prevN, prevE := e.HoveredNode, e.HoveredEdge
	e.HoveredNode = -1
	e.HoveredEdge = -1

	if nodeIdx := e.findNodeNear(wx, wz, e.CellSize*0.46); nodeIdx >= 0 {
		e.HoveredNode = nodeIdx
	} else if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.30, true); edgeIdx >= 0 {
		e.HoveredEdge = edgeIdx
	} else if edgeIdx := e.findEdgeNear(wx, wz, e.CellSize*0.26, false); edgeIdx >= 0 {
		if !e.Edges[edgeIdx].PortBlocked {
			e.HoveredEdge = edgeIdx
		}
	}

	if e.HoveredNode != prevN || e.HoveredEdge != prevE {
		e.syncBuffers()
	}
	if e.HoveredNode >= 0 || e.HoveredEdge >= 0 {
		return 1
	}
	return 0
}

func (e *Engine) BeginDrag(wx, wz float32) int {
	if e.Phase == PhaseComplete {
		return -1
	}
	nodeIdx := e.findNodeNear(wx, wz, e.CellSize*0.48)
	if nodeIdx < 0 {
		e.DragActive = false
		e.DragFromNode = -1
		return -1
	}
	e.DragActive = true
	e.DragFromNode = nodeIdx
	e.DragWorldX = wx
	e.DragWorldZ = wz
	e.DragTargetIdx = -1
	e.DragValid = false
	e.syncBuffers()
	return nodeIdx
}

func (e *Engine) UpdateDrag(wx, wz float32) int {
	if !e.DragActive || e.DragFromNode < 0 {
		return -1
	}
	e.DragWorldX = wx
	e.DragWorldZ = wz
	from := e.Nodes[e.DragFromNode]
	dx := wx - from.WorldX
	dz := wz - from.WorldZ
	dist := float32(math.Sqrt(float64(dx*dx + dz*dz)))
	thresh := e.CellSize * 0.28

	e.DragTargetIdx = -1
	e.DragValid = false
	if dist >= thresh {
		var dirCol, dirRow int
		if math.Abs(float64(dx)) >= math.Abs(float64(dz)) {
			if dx > 0 {
				dirCol = 1
			} else {
				dirCol = -1
			}
		} else {
			if dz > 0 {
				dirRow = 1
			} else {
				dirRow = -1
			}
		}
		target := e.findNeighborInDir(e.DragFromNode, dirCol, dirRow)
		if target >= 0 {
			e.DragTargetIdx = target
			edgeIdx := e.FindEdge(e.DragFromNode, target)
			if edgeIdx >= 0 {
				ed := e.Edges[edgeIdx]
				if ed.PortBlocked {
					e.DragValid = false
				} else if ed.Count > 0 {
					e.DragValid = true
				} else {
					crossed := e.findCrossingEdge(edgeIdx) >= 0
					full := !e.nodeCanAdd(e.DragFromNode) || !e.nodeCanAdd(target)
					e.DragValid = !crossed && !full
				}
			}
		}
	}
	e.syncBuffers()
	return e.DragTargetIdx
}

func (e *Engine) EndDrag(wx, wz float32) bool {
	if !e.DragActive || e.DragFromNode < 0 {
		return e.TapWorld(wx, wz, true)
	}
	fromIdx := e.DragFromNode
	e.UpdateDrag(wx, wz)
	targetIdx := e.DragTargetIdx

	from := e.Nodes[fromIdx]
	dx := wx - from.WorldX
	dz := wz - from.WorldZ
	dist := float32(math.Sqrt(float64(dx*dx + dz*dz)))

	e.DragActive = false
	e.DragFromNode = -1
	e.DragTargetIdx = -1
	e.DragValid = false

	if dist >= e.CellSize*0.28 {
		if targetIdx >= 0 {
			return e.CycleEdgeByNodes(fromIdx, targetIdx)
		}
		e.syncBuffers()
		return false
	}

	return e.TapNode(fromIdx)
}

func (e *Engine) findNodeNear(wx, wz, radius float32) int {
	best := -1
	bestD2 := radius * radius
	for i := 0; i < e.NodeCount; i++ {
		dx := wx - e.Nodes[i].WorldX
		dz := wz - e.Nodes[i].WorldZ
		d2 := dx*dx + dz*dz
		if d2 <= bestD2 {
			bestD2 = d2
			best = i
		}
	}
	return best
}

func (e *Engine) findEdgeNear(wx, wz, radius float32, activeOnly bool) int {
	best := -1
	bestD2 := radius * radius
	margin := e.CellSize * 0.36

	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		if activeOnly && ed.Count == 0 {
			continue
		}
		if !activeOnly && ed.Count > 0 {
			continue
		}
		na := e.Nodes[ed.A]
		nb := e.Nodes[ed.B]
		var d2 float32
		if ed.IsHorizontal {
			minX, maxX := na.WorldX, nb.WorldX
			if minX > maxX {
				minX, maxX = maxX, minX
			}
			if wx < minX+margin || wx > maxX-margin {
				continue
			}
			dz := wz - na.WorldZ
			d2 = dz * dz
		} else {
			minZ, maxZ := na.WorldZ, nb.WorldZ
			if minZ > maxZ {
				minZ, maxZ = maxZ, minZ
			}
			if wz < minZ+margin || wz > maxZ-margin {
				continue
			}
			dx := wx - na.WorldX
			d2 = dx * dx
		}
		if d2 <= bestD2 {
			bestD2 = d2
			best = i
		}
	}
	return best
}

func (e *Engine) findNeighborInDir(nodeIdx, dirCol, dirRow int) int {
	n := e.Nodes[nodeIdx]
	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		other := -1
		if ed.A == nodeIdx {
			other = ed.B
		} else if ed.B == nodeIdx {
			other = ed.A
		}
		if other < 0 {
			continue
		}
		o := e.Nodes[other]
		if dirCol > 0 && o.Row == n.Row && o.Col > n.Col {
			return other
		}
		if dirCol < 0 && o.Row == n.Row && o.Col < n.Col {
			return other
		}
		if dirRow > 0 && o.Col == n.Col && o.Row > n.Row {
			return other
		}
		if dirRow < 0 && o.Col == n.Col && o.Row < n.Row {
			return other
		}
	}
	return -1
}

// recomputeGraph updates degrees, Passthrough bridge states, connected components (Rule 5), and win state.
func (e *Engine) recomputeGraph(emitEvents bool) {
	var prevSat [MaxNodes]bool
	for i := 0; i < e.NodeCount; i++ {
		prevSat[i] = e.nodeSatisfied(i)
		e.Nodes[i].Connected = 0
		e.Nodes[i].Isolated = false
	}
	for i := 0; i < e.PropCount; i++ {
		e.Props[i].HasH = false
		e.Props[i].HasV = false
	}

	e.ActiveBelts = 0
	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		c := ed.Count
		if c > 0 {
			e.Nodes[ed.A].Connected += c
			e.Nodes[ed.B].Connected += c
			e.ActiveBelts += c

			// Mark active Passthrough overpasses crossed by this edge
			if ed.HasPassthrough {
				na := e.Nodes[ed.A]
				nb := e.Nodes[ed.B]
				for pi := 0; pi < e.PropCount; pi++ {
					pr := &e.Props[pi]
					if pr.Kind != PropPassthrough {
						continue
					}
					if ed.IsHorizontal && pr.Row == na.Row && pr.Col > na.Col && pr.Col < nb.Col {
						pr.HasH = true
					} else if !ed.IsHorizontal && pr.Col == na.Col && pr.Row > na.Row && pr.Row < nb.Row {
						pr.HasV = true
					}
				}
			}
		}
	}

	e.SatisfiedCount = 0
	for i := 0; i < e.NodeCount; i++ {
		sat := e.nodeSatisfied(i)
		if sat {
			e.SatisfiedCount++
			if emitEvents && !prevSat[i] {
				e.Nodes[i].PulseTimer = 0.55
				e.SatisfyEvents++
			}
		}
	}

	// Zero-allocation BFS across active edges (Passthrough crossings do NOT merge components!)
	for i := 0; i < e.NodeCount; i++ {
		e.bfsVisited[i] = false
	}
	e.ComponentCount = 0
	sealedIsolatedFound := false

	for start := 0; start < e.NodeCount; start++ {
		if e.bfsVisited[start] {
			continue
		}
		e.ComponentCount++
		head, tail := 0, 0
		e.bfsQueue[tail] = start
		tail++
		e.bfsVisited[start] = true

		compLen := 0
		allSealed := true
		for head < tail {
			u := e.bfsQueue[head]
			head++
			e.compNodes[compLen] = u
			compLen++
			// A Limitless node isn't sealed unless it has no open capacity; standard nodes are sealed at target
			if e.Nodes[u].Limitless || e.Nodes[u].Connected != e.Nodes[u].Target {
				allSealed = false
			}
			for ei := 0; ei < e.EdgeCount; ei++ {
				ed := e.Edges[ei]
				if ed.Count == 0 {
					continue
				}
				v := -1
				if ed.A == u {
					v = ed.B
				} else if ed.B == u {
					v = ed.A
				}
				if v >= 0 && !e.bfsVisited[v] {
					e.bfsVisited[v] = true
					e.bfsQueue[tail] = v
					tail++
				}
			}
		}

		if allSealed && compLen >= 2 && compLen < e.NodeCount {
			sealedIsolatedFound = true
			for k := 0; k < compLen; k++ {
				e.Nodes[e.compNodes[k]].Isolated = true
			}
		}
	}

	if e.NodeCount > 0 && e.SatisfiedCount == e.NodeCount && e.ComponentCount == 1 {
		if e.Phase != PhaseComplete {
			e.Phase = PhaseComplete
			e.VictoryT = 0
			e.AlertKind = AlertNone
			e.AlertTimer = 0
			e.SelectedNode = -1
			e.HoveredNode = -1
			e.HoveredEdge = -1
			e.CompleteEvents++
		}
	} else if e.SatisfiedCount == e.NodeCount && e.ComponentCount > 1 {
		e.AlertKind = AlertDisconnected
		e.AlertTimer = 2.5
	} else if sealedIsolatedFound && e.AlertTimer <= 0 {
		e.AlertKind = AlertDisconnected
		e.AlertTimer = 1.4
	} else if !sealedIsolatedFound && e.AlertKind == AlertDisconnected {
		e.AlertKind = AlertNone
		e.AlertTimer = 0
	}
}

func (e *Engine) syncTravelersPool() {
	var edgeHas [MaxEdges][2]bool
	for i := 0; i < MaxTravelers; i++ {
		if !e.Travelers[i].Active {
			continue
		}
		ei := e.Travelers[i].EdgeIdx
		if ei < 0 || ei >= e.EdgeCount || e.Edges[ei].Count == 0 {
			e.Travelers[i].Active = false
			continue
		}
		if e.Edges[ei].Count == 1 && e.Travelers[i].Lane != 0 {
			e.Travelers[i].Lane = 0
		}
		// A traveler that was alone on the edge (Lane 0) moves to the NEGATIVE lane when the edge
		// becomes a double so the new Lane +1 traveler gets its own lane.
		if e.Edges[ei].Count == 2 && e.Travelers[i].Lane == 0 {
			e.Travelers[i].Lane = -1
		}
		slot := 0
		if e.Travelers[i].Lane > 0 {
			slot = 1
		}
		if edgeHas[ei][slot] {
			e.Travelers[i].Active = false
		} else {
			edgeHas[ei][slot] = true
		}
	}

	for ei := 0; ei < e.EdgeCount; ei++ {
		ed := e.Edges[ei]
		if ed.Count == 0 {
			continue
		}
		if ed.Count == 1 {
			if !edgeHas[ei][0] {
				e.spawnTraveler(ei, 0, 1.0, (ei*3)%4)
			}
		} else {
			if !edgeHas[ei][0] {
				e.spawnTraveler(ei, -1, 1.0, (ei*3)%4)
			}
			if !edgeHas[ei][1] {
				e.spawnTraveler(ei, 1, -1.0, (ei*3+2)%4)
			}
		}
	}
	e.updateTravelers(0)
}

func (e *Engine) spawnTraveler(edgeIdx, lane int, dir float32, variant int) {
	for i := 0; i < MaxTravelers; i++ {
		if !e.Travelers[i].Active {
			t := float32(0.25 + float32((edgeIdx*37+i*19)%50)*0.01)
			e.Travelers[i] = TravelerState{
				Active:  true,
				EdgeIdx: edgeIdx,
				Lane:    lane,
				T:       t,
				Dir:     dir,
				Speed:   0.32 + float32((edgeIdx+i)%3)*0.05,
				Variant: variant,
				Scale:   1.0,
				Phase:   float32(i) * 1.13,
			}
			return
		}
	}
}

func (e *Engine) updateTravelers(dt float32) {
	speedMul := float32(1.0)
	if e.Phase == PhaseComplete {
		speedMul = 1.65
	}
	laneOffset := e.CellSize * 0.115

	for i := 0; i < MaxTravelers; i++ {
		tr := &e.Travelers[i]
		if !tr.Active {
			continue
		}
		ed := e.Edges[tr.EdgeIdx]
		if ed.Count == 0 {
			tr.Active = false
			continue
		}
		na := e.Nodes[ed.A]
		nb := e.Nodes[ed.B]
		dx := nb.WorldX - na.WorldX
		dz := nb.WorldZ - na.WorldZ
		length := float32(math.Sqrt(float64(dx*dx + dz*dz)))
		if length < 1e-4 {
			continue
		}

		plateMargin := e.CellSize * 0.42
		if length <= plateMargin*2.05 {
			tr.T += tr.Dir * dt * 0.45 * speedMul
			if tr.T > 0.72 {
				tr.T = 0.72
				tr.Dir = -1.0
				e.travelerTurned(tr, ed.B, dt)
			} else if tr.T < 0.28 {
				tr.T = 0.28
				tr.Dir = 1.0
				e.travelerTurned(tr, ed.A, dt)
			}
			tr.Scale = 0.72
		} else {
			tMin := plateMargin / length
			tMax := 1.0 - tMin
			tr.T += tr.Dir * (dt * tr.Speed * speedMul / length)
			if tr.T > tMax {
				tr.T = tMax
				tr.Dir = -1.0
				e.travelerTurned(tr, ed.B, dt)
			} else if tr.T < tMin {
				tr.T = tMin
				tr.Dir = 1.0
				e.travelerTurned(tr, ed.A, dt)
			}
			tr.Scale = 1.0
		}

		ux := dx / length
		uz := dz / length
		px := -uz
		pz := ux

		targetOff := float32(0.0)
		if ed.Count == 2 {
			if tr.Lane < 0 {
				targetOff = -laneOffset
			} else {
				targetOff = laneOffset
			}
		}
		if !tr.LaneInit {
			tr.LaneInit = true
			tr.LaneOff = targetOff
		} else {
			k := dt * 9.0
			if k > 1 {
				k = 1
			}
			tr.LaneOff += (targetOff - tr.LaneOff) * k
		}
		off := tr.LaneOff

		tr.WorldX = na.WorldX + dx*tr.T + px*off
		tr.WorldZ = na.WorldZ + dz*tr.T + pz*off
		tr.WorldY = 0.068
		if tr.HopT > 0 {
			tr.HopT += dt * 3.6
			if tr.HopT >= 1 {
				tr.HopT = 0
			} else {
				tr.WorldY += 0.058 * float32(math.Sin(float64(tr.HopT*3.1415927)))
			}
		}
		// Gently lift horizontal travelers over Passthrough overpasses!
		if ed.HasPassthrough && ed.IsHorizontal {
			for pi := 0; pi < e.PropCount; pi++ {
				pr := e.Props[pi]
				if pr.Kind == PropPassthrough && math.Abs(float64(tr.WorldX-pr.WorldX)) < float64(e.CellSize*0.65) && math.Abs(float64(tr.WorldZ-pr.WorldZ)) < float64(e.CellSize*0.45) {
					d := float32(math.Abs(float64(tr.WorldX-pr.WorldX))) / (e.CellSize * 0.65)
					arch := float32(math.Cos(float64(d * 1.5707963)))
					tr.WorldY += 0.055 * arch
				}
			}
		}

		if ed.IsHorizontal {
			if tr.Dir >= 0 {
				tr.YawAngle = 0.0
			} else {
				tr.YawAngle = 3.1415926
			}
		} else {
			if tr.Dir >= 0 {
				tr.YawAngle = 1.5707963
			} else {
				tr.YawAngle = -1.5707963
			}
		}
		tr.Phase += dt * 6.5 * speedMul
		if e.Phase == PhaseComplete {
			tr.Glow = 0.45 + 0.35*float32(math.Sin(float64(e.ElapsedSec*4.0+float32(i)*0.8)))
		} else {
			tr.Glow = 0.0
		}
	}
}

// travelerTurned is called when a traveler reaches a station plate and reverses. If that station
// is satisfied, the traveler hops, the station gives a tiny pulse and one ambient bounce tick is
// emitted (deterministic, zero-allocation).
func (e *Engine) travelerTurned(tr *TravelerState, node int, dt float32) {
	if dt <= 0 || tr.HopT > 0 || node < 0 || node >= e.NodeCount {
		return
	}
	if !e.nodeSatisfied(node) {
		return
	}
	tr.HopT = 0.0001
	if e.Nodes[node].PulseTimer < 0.28 {
		e.Nodes[node].PulseTimer = 0.28
	}
	e.BounceEvents++
}

func (e *Engine) Step(dt float32) {
	if dt < 0 {
		dt = 0
	}
	if dt > 0.1 {
		dt = 0.1
	}
	e.FrameCount++
	e.ElapsedSec += dt
	if e.Phase == PhaseComplete {
		e.VictoryT += dt * 0.75
		if e.VictoryT > 1.0 {
			e.VictoryT = 1.0
		}
	}

	if e.AlertTimer > 0 {
		e.AlertTimer -= dt
		if e.AlertTimer <= 0 {
			e.AlertTimer = 0
			if e.AlertKind != AlertDisconnected || e.SatisfiedCount < e.NodeCount {
				e.AlertKind = AlertNone
			}
		}
	}

	for i := 0; i < e.NodeCount; i++ {
		if e.Nodes[i].PulseTimer > 0 {
			e.Nodes[i].PulseTimer -= dt
			if e.Nodes[i].PulseTimer < 0 {
				e.Nodes[i].PulseTimer = 0
			}
		}
		if e.Nodes[i].ErrorTimer > 0 {
			e.Nodes[i].ErrorTimer -= dt
			if e.Nodes[i].ErrorTimer < 0 {
				e.Nodes[i].ErrorTimer = 0
			}
		}
	}

	for i := 0; i < e.EdgeCount; i++ {
		if e.Edges[i].Count > 0 && e.Edges[i].AnimProgress < 1.0 {
			e.Edges[i].AnimProgress += dt * 6.5
			if e.Edges[i].AnimProgress > 1.0 {
				e.Edges[i].AnimProgress = 1.0
			}
		}
		if e.Edges[i].FlashTimer > 0 {
			e.Edges[i].FlashTimer -= dt
			if e.Edges[i].FlashTimer < 0 {
				e.Edges[i].FlashTimer = 0
			}
		}
	}

	e.updateTravelers(dt)
	e.syncBuffers()
}

func (e *Engine) IsAnimating() bool {
	// Water theme has continuous gentle ripples; active tracks always animate travelers!
	if e.ThemeIdx == ThemeWaterFish || e.ActiveBelts > 0 || e.DragActive || e.AlertTimer > 0 || e.Phase == PhaseComplete {
		return true
	}
	for i := 0; i < e.NodeCount; i++ {
		if e.Nodes[i].PulseTimer > 0 || e.Nodes[i].ErrorTimer > 0 {
			return true
		}
	}
	for i := 0; i < e.EdgeCount; i++ {
		if e.Edges[i].FlashTimer > 0 {
			return true
		}
	}
	return false
}

func (e *Engine) syncBuffers() {
	travelerActive := 0
	for i := 0; i < MaxTravelers; i++ {
		if e.Travelers[i].Active {
			travelerActive++
		}
	}

	// --- 1. Header (32 floats = 8 x vec4) ---
	e.Scene[0] = e.ElapsedSec
	e.Scene[1] = float32(e.GridCols)
	e.Scene[2] = float32(e.GridRows)
	e.Scene[3] = e.CellSize

	e.Scene[4] = 0.0
	e.Scene[5] = e.BoardOffZ
	e.Scene[6] = float32(e.NodeCount)
	e.Scene[7] = float32(e.EdgeCount)

	e.Scene[8] = float32(e.SelectedNode)
	e.Scene[9] = float32(e.Phase)
	e.Scene[10] = float32(e.ThemeIdx)
	e.Scene[11] = e.VictoryT

	e.Scene[12] = -0.32
	e.Scene[13] = 0.88
	e.Scene[14] = 0.35
	e.Scene[15] = e.VictoryT * 4.8 // expanding radial completion wave radius

	if e.DragActive && e.DragFromNode >= 0 {
		e.Scene[16] = 1.0
		e.Scene[17] = e.Nodes[e.DragFromNode].WorldX
		e.Scene[18] = e.Nodes[e.DragFromNode].WorldZ
		if e.DragTargetIdx >= 0 {
			e.Scene[19] = e.Nodes[e.DragTargetIdx].WorldX
			e.Scene[20] = e.Nodes[e.DragTargetIdx].WorldZ
		} else {
			e.Scene[19] = e.DragWorldX
			e.Scene[20] = e.DragWorldZ
		}
	} else {
		e.Scene[16] = 0
		e.Scene[17] = 0
		e.Scene[18] = 0
		e.Scene[19] = 0
		e.Scene[20] = 0
	}

	if e.DragValid {
		e.Scene[21] = 1.0
	} else {
		e.Scene[21] = 0.0
	}
	e.Scene[22] = float32(e.DragTargetIdx)
	if e.NodeCount > 0 {
		e.Scene[23] = float32(e.SatisfiedCount) / float32(e.NodeCount)
	} else {
		e.Scene[23] = 0
	}

	e.Scene[24] = float32(e.AlertKind)
	e.Scene[25] = e.AlertTimer
	e.Scene[26] = float32(e.PropCount)
	e.Scene[27] = float32(travelerActive)

	e.Scene[28] = e.BoardHalfW
	e.Scene[29] = e.BoardHalfH
	e.Scene[30] = float32(e.HoveredNode)
	e.Scene[31] = float32(e.HoveredEdge)

	// --- 2. Theme Palette (32 floats) ---
	pal := ThemePalettes[e.ThemeIdx]
	for c := 0; c < ThemePaletteColors; c++ {
		off := SceneHeaderFloats + c*4
		e.Scene[off+0] = pal[c][0]
		e.Scene[off+1] = pal[c][1]
		e.Scene[off+2] = pal[c][2]
		e.Scene[off+3] = pal[c][3]
	}

	// --- 3. Nodes (MaxNodes * 8) ---
	plateRadius := e.CellSize * 0.415
	for i := 0; i < MaxNodes; i++ {
		off := SceneNodesOffset + i*8
		if i >= e.NodeCount {
			for k := 0; k < 8; k++ {
				e.Scene[off+k] = 0
			}
			continue
		}
		nd := e.Nodes[i]
		flags := (nd.DirMask & DirAll) << NodeFlagDirShift
		if i == e.SelectedNode {
			flags |= NodeFlagSelected
		}
		if e.nodeSatisfied(i) {
			flags |= NodeFlagSatisfied
		}
		if nd.Isolated {
			flags |= NodeFlagIsolated
		}
		if nd.ErrorTimer > 0 {
			flags |= NodeFlagError
		}
		if nd.Limitless {
			flags |= NodeFlagLimitless
		}
		if i == e.HoveredNode {
			flags |= NodeFlagHovered
		}
		if e.SelectedNode >= 0 && e.SelectedNode != i {
			if ei := e.FindEdge(e.SelectedNode, i); ei >= 0 && !e.Edges[ei].PortBlocked {
				flags |= NodeFlagValidNeighbor
			}
		}

		lift := float32(0.0)
		if i == e.SelectedNode {
			lift = 0.025
		} else if i == e.HoveredNode {
			lift = 0.014
		} else if nd.PulseTimer > 0 {
			lift = 0.022 * float32(math.Sin(float64(nd.PulseTimer*12.0)))
			if lift < 0 {
				lift = 0
			}
		}

		shakeX := float32(0.0)
		if nd.ErrorTimer > 0 {
			shakeX = 0.028 * nd.ErrorTimer * float32(math.Sin(float64(nd.ErrorTimer*55.0)))
		}

		e.Scene[off+0] = nd.WorldX + shakeX
		e.Scene[off+1] = lift
		e.Scene[off+2] = nd.WorldZ
		e.Scene[off+3] = plateRadius
		e.Scene[off+4] = float32(nd.Target)
		e.Scene[off+5] = float32(nd.Connected)
		e.Scene[off+6] = float32(flags)
		if nd.ErrorTimer > 0 {
			e.Scene[off+7] = nd.ErrorTimer
		} else {
			e.Scene[off+7] = nd.PulseTimer
		}

		toff := i * 8
		e.NodeTelemetry[toff+0] = float32(nd.Col)
		e.NodeTelemetry[toff+1] = float32(nd.Row)
		e.NodeTelemetry[toff+2] = float32(nd.Target)
		e.NodeTelemetry[toff+3] = float32(nd.Connected)
		e.NodeTelemetry[toff+4] = nd.WorldX
		e.NodeTelemetry[toff+5] = nd.WorldZ
		e.NodeTelemetry[toff+6] = float32(flags)
		e.NodeTelemetry[toff+7] = float32(nd.DirMask)
	}

	// --- 4. Edges (MaxEdges * 8) ---
	for i := 0; i < MaxEdges; i++ {
		off := SceneEdgesOffset + i*8
		if i >= e.EdgeCount {
			for k := 0; k < 8; k++ {
				e.Scene[off+k] = 0
			}
			continue
		}
		ed := e.Edges[i]
		na := e.Nodes[ed.A]
		nb := e.Nodes[ed.B]
		eflags := 0
		if i == e.HoveredEdge {
			eflags |= EdgeFlagHovered
		}
		if ed.HasPassthrough {
			eflags |= EdgeFlagOverpass
		}
		if ed.PortBlocked {
			eflags |= EdgeFlagPortBlock
		}

		e.Scene[off+0] = na.WorldX
		e.Scene[off+1] = na.WorldZ
		e.Scene[off+2] = nb.WorldX
		e.Scene[off+3] = nb.WorldZ
		e.Scene[off+4] = float32(ed.Count)
		e.Scene[off+5] = ed.AnimProgress
		e.Scene[off+6] = ed.FlashTimer
		e.Scene[off+7] = float32(eflags)

		toff := i * 8
		e.EdgeTelemetry[toff+0] = float32(ed.A)
		e.EdgeTelemetry[toff+1] = float32(ed.B)
		e.EdgeTelemetry[toff+2] = float32(ed.Count)
		if ed.IsHorizontal {
			e.EdgeTelemetry[toff+3] = 0
		} else {
			e.EdgeTelemetry[toff+3] = 1
		}
		e.EdgeTelemetry[toff+4] = (na.WorldX + nb.WorldX) * 0.5
		e.EdgeTelemetry[toff+5] = (na.WorldZ + nb.WorldZ) * 0.5
		e.EdgeTelemetry[toff+6] = float32(ed.SolutionCount)
		e.EdgeTelemetry[toff+7] = float32(eflags)
	}

	// --- 5. Props: Roadblocks & Passthrough Overpasses (MaxProps * 8) ---
	for i := 0; i < MaxProps; i++ {
		off := ScenePropsOffset + i*8
		if i >= e.PropCount {
			for k := 0; k < 8; k++ {
				e.Scene[off+k] = 0
			}
			continue
		}
		pr := e.Props[i]
		pflags := 0
		if pr.HasH {
			pflags |= 1
		}
		if pr.HasV {
			pflags |= 2
		}
		e.Scene[off+0] = pr.WorldX
		e.Scene[off+1] = 0.0
		e.Scene[off+2] = pr.WorldZ
		e.Scene[off+3] = e.CellSize
		e.Scene[off+4] = float32(pr.Kind)
		e.Scene[off+5] = float32(pflags)
		e.Scene[off+6] = pr.Timer
		e.Scene[off+7] = pr.Seed

		toff := i * 8
		e.PropTelemetry[toff+0] = float32(pr.Col)
		e.PropTelemetry[toff+1] = float32(pr.Row)
		e.PropTelemetry[toff+2] = float32(pr.Kind)
		e.PropTelemetry[toff+3] = float32(pflags)
		e.PropTelemetry[toff+4] = pr.WorldX
		e.PropTelemetry[toff+5] = pr.WorldZ
		e.PropTelemetry[toff+6] = 0
		e.PropTelemetry[toff+7] = float32(i)
	}

	// --- 6. Animated 3D Travelers (Packed contiguously 0..travelerActive-1 for GPU speed!) ---
	outIdx := 0
	for i := 0; i < MaxTravelers; i++ {
		tr := e.Travelers[i]
		if !tr.Active {
			continue
		}
		off := SceneTravelersOffset + outIdx*8
		e.Scene[off+0] = tr.WorldX
		e.Scene[off+1] = tr.WorldY
		e.Scene[off+2] = tr.WorldZ
		e.Scene[off+3] = tr.YawAngle
		e.Scene[off+4] = float32(tr.Variant)
		e.Scene[off+5] = tr.Scale
		e.Scene[off+6] = tr.Glow
		e.Scene[off+7] = tr.Phase
		outIdx++
	}
	for i := outIdx; i < MaxTravelers; i++ {
		off := SceneTravelersOffset + i*8
		for k := 0; k < 8; k++ {
			e.Scene[off+k] = 0
		}
	}

	// --- 7. Scalar State Snapshot (StateFloats = 32) ---
	e.State[0] = float32(e.FrameCount)
	e.State[1] = e.ElapsedSec
	e.State[2] = float32(e.LevelID)
	e.State[3] = float32(e.Phase)
	e.State[4] = float32(e.ThemeIdx)
	if e.IsAnimating() {
		e.State[5] = 1
	} else {
		e.State[5] = 0
	}
	e.State[6] = float32(e.Mode)
	e.State[7] = float32(e.WorldIdx)
	e.State[8] = float32(e.MechMask)
	e.State[9] = float32(e.UndoCount)
	e.State[10] = float32(e.SatisfiedCount)
	e.State[11] = float32(e.NodeCount)
	e.State[12] = float32(e.EdgeCount)
	e.State[13] = float32(e.ActiveBelts)
	e.State[14] = float32(e.ComponentCount)
	e.State[15] = float32(e.SelectedNode)
	e.State[16] = float32(e.AlertKind)
	e.State[17] = float32(e.GridCols)
	e.State[18] = float32(e.GridRows)
	e.State[19] = float32(e.PropCount)
	// Audio event counters (20..27)
	e.State[20] = float32(e.PlaceEvents)
	e.State[21] = float32(e.DoubleEvents)
	e.State[22] = float32(e.RemoveEvents)
	e.State[23] = float32(e.BlockedEvents)
	e.State[24] = float32(e.SatisfyEvents)
	e.State[25] = float32(e.UndoEvents)
	e.State[26] = float32(e.SelectEvents)
	e.State[27] = float32(e.CompleteEvents)
	e.State[28] = float32(e.HoveredNode)
	e.State[29] = float32(e.HoveredEdge)
	e.State[30] = float32(e.Seed & 0xffff)
	e.State[31] = float32((e.Seed >> 16) & 0xffff)
	e.State[32] = float32(e.BounceEvents)
}
