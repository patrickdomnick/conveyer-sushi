package sim

import "math"

const (
	MaxNodes = 64
	MaxEdges = 96
	MaxSushi = 32
	MaxUndo  = 512

	SceneHeaderFloats    = 32 // 8 x vec4<f32>
	ScenePaletteFloats   = ThemePaletteColors * 4
	SceneNodesOffset     = SceneHeaderFloats + ScenePaletteFloats
	SceneEdgesOffset     = SceneNodesOffset + MaxNodes*8
	SceneSushiOffset     = SceneEdgesOffset + MaxEdges*8
	SceneFloats          = SceneSushiOffset + MaxSushi*8 // 1600 floats (6400 bytes)
	StateFloats          = 32
	NodeTelemetryFloats  = MaxNodes * 8
	EdgeTelemetryFloats  = MaxEdges * 8
	CustomLevelBufFloats = 256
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
)

const (
	NodeFlagSelected      = 1 << 0
	NodeFlagSatisfied     = 1 << 1
	NodeFlagIsolated      = 1 << 2
	NodeFlagError         = 1 << 3
	NodeFlagValidNeighbor = 1 << 4
)

type NodeState struct {
	Col        int
	Row        int
	Target     int
	Connected  int
	WorldX     float32
	WorldZ     float32
	PulseTimer float32
	ErrorTimer float32
	Isolated   bool
}

type EdgeState struct {
	A            int
	B            int
	Count        int // 0, 1, or 2
	IsHorizontal bool
	AnimProgress float32
	FlashTimer   float32
	StyleSeed    float32
}

type UndoEntry struct {
	EdgeIdx   int
	PrevCount int
	NewCount  int
}

type SushiState struct {
	Active   bool
	EdgeIdx  int
	Lane     int     // 0=center, -1=neg lane, +1=pos lane
	T        float32 // 0..1 along edge A->B
	Dir      float32 // +1 or -1
	Speed    float32
	Kind     int // 0=salmon, 1=tuna, 2=tamago, 3=maki
	WorldX   float32
	WorldY   float32
	WorldZ   float32
	YawAngle float32
	Scale    float32
	Glow     float32
}

// Engine owns the deterministic, zero-allocation Conveyor Sushi simulation.
type Engine struct {
	LevelID    int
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
	PlaySec    float32
	VictoryT   float32

	NodeCount int
	Nodes     [MaxNodes]NodeState

	EdgeCount int
	Edges     [MaxEdges]EdgeState

	UndoCount int
	UndoStack [MaxUndo]UndoEntry

	Sushi [MaxSushi]SushiState

	SelectedNode   int
	SatisfiedCount int
	ActiveBelts    int
	ComponentCount int

	// Run telemetry ready for future leaderboards
	Moves    int
	Undos    int
	Removals int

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

	// Scratch arrays for zero-allocation BFS
	bfsVisited [MaxNodes]bool
	bfsQueue   [MaxNodes]int
	compNodes  [MaxNodes]int

	// Linear-memory ABI buffers read by JS/WebGPU
	Scene          [SceneFloats]float32
	State          [StateFloats]float32
	NodeTelemetry  [NodeTelemetryFloats]float32
	EdgeTelemetry  [EdgeTelemetryFloats]float32
	CustomLevelBuf [CustomLevelBufFloats]float32
}

func (e *Engine) Reset() {
	e.LoadBuiltinLevel(0)
}

func (e *Engine) LoadBuiltinLevel(index int) {
	if index < 0 || index >= len(BuiltinLevels) {
		index = 0
	}
	lv := BuiltinLevels[index]
	e.loadLevelData(lv.ID, lv.Cols, lv.Rows, lv.Nodes)
}

// LoadCustomLevel loads a level staged in CustomLevelBuf:
// [id, cols, rows, nodeCount, col0, row0, target0, ...]
func (e *Engine) LoadCustomLevel(nodeCount int) bool {
	if nodeCount <= 0 || nodeCount > MaxNodes || 4+nodeCount*3 > CustomLevelBufFloats {
		return false
	}
	id := int(e.CustomLevelBuf[0])
	cols := int(e.CustomLevelBuf[1])
	rows := int(e.CustomLevelBuf[2])
	if cols < 2 || cols > 15 || rows < 2 || rows > 15 {
		return false
	}
	var nodes [MaxNodes]NodeDef
	for i := 0; i < nodeCount; i++ {
		off := 4 + i*3
		c := int(e.CustomLevelBuf[off+0])
		r := int(e.CustomLevelBuf[off+1])
		t := int(e.CustomLevelBuf[off+2])
		if c < 0 || c >= cols || r < 0 || r >= rows || t < 1 || t > 8 {
			return false
		}
		nodes[i] = NodeDef{Col: c, Row: r, Target: t}
	}
	e.loadLevelData(id, cols, rows, nodes[:nodeCount])
	return true
}

func (e *Engine) loadLevelData(id, cols, rows int, nodes []NodeDef) {
	e.LevelID = id
	e.GridCols = cols
	e.GridRows = rows

	// Frame the grid cleanly inside portrait iPhone 16 view (~3.90 world units wide so walnut frame & brass pins have breathing room)
	maxSpan := float32(cols)
	if float32(rows) > maxSpan {
		maxSpan = float32(rows)
	}
	e.CellSize = 3.90 / maxSpan
	if e.CellSize > 0.62 {
		e.CellSize = 0.62
	}
	e.BoardHalfW = float32(cols) * e.CellSize * 0.5
	e.BoardHalfH = float32(rows) * e.CellSize * 0.5
	e.BoardOffZ = 0.04

	e.Phase = PhasePlaying
	e.FrameCount = 0
	e.ElapsedSec = 0
	e.PlaySec = 0
	e.VictoryT = 0
	e.UndoCount = 0
	e.SelectedNode = -1
	e.Moves = 0
	e.Undos = 0
	e.Removals = 0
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
		wx := (float32(nd.Col) - float32(cols-1)*0.5) * e.CellSize
		wz := (float32(nd.Row)-float32(rows-1)*0.5)*e.CellSize + e.BoardOffZ
		e.Nodes[i] = NodeState{
			Col:    nd.Col,
			Row:    nd.Row,
			Target: nd.Target,
			WorldX: wx,
			WorldZ: wz,
		}
	}

	e.buildCandidateEdges()
	for i := 0; i < MaxSushi; i++ {
		e.Sushi[i] = SushiState{}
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
	for i := 0; i < MaxSushi; i++ {
		e.Sushi[i] = SushiState{}
	}
	e.Phase = PhasePlaying
	e.PlaySec = 0
	e.VictoryT = 0
	e.UndoCount = 0
	e.SelectedNode = -1
	e.Moves = 0
	e.Undos = 0
	e.Removals = 0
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

// buildCandidateEdges discovers every orthogonally visible pair of stations (Rule 1).
func (e *Engine) buildCandidateEdges() {
	e.EdgeCount = 0
	for i := 0; i < MaxEdges; i++ {
		e.Edges[i] = EdgeState{}
	}

	for i := 0; i < e.NodeCount; i++ {
		ni := e.Nodes[i]
		// Nearest right neighbor on the same row
		bestRight := -1
		bestRightCol := e.GridCols + 1
		// Nearest down neighbor on the same column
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
			e.Edges[e.EdgeCount] = EdgeState{
				A:            i,
				B:            bestRight,
				IsHorizontal: true,
				StyleSeed:    float32((i*7 + bestRight*13) % 4),
			}
			e.EdgeCount++
		}
		if bestDown >= 0 && e.EdgeCount < MaxEdges {
			e.Edges[e.EdgeCount] = EdgeState{
				A:            i,
				B:            bestDown,
				IsHorizontal: false,
				StyleSeed:    float32((i*11 + bestDown*5 + 1) % 4),
			}
			e.EdgeCount++
		}
	}
}

// FindEdge returns the candidate edge index connecting node a and node b, or -1.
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

// findCrossingEdge checks Rule 2: returns index of an active perpendicular edge crossing edgeIdx, or -1.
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
			// ed is horizontal (row = na.Row, col in na.Col..nb.Col)
			// other is vertical (col = oa.Col, row in oa.Row..ob.Row)
			cMin, cMax := na.Col, nb.Col
			if cMin > cMax {
				cMin, cMax = cMax, cMin
			}
			rMin, rMax := oa.Row, ob.Row
			if rMin > rMax {
				rMin, rMax = rMax, rMin
			}
			if oa.Col > cMin && oa.Col < cMax && na.Row > rMin && na.Row < rMax {
				return i
			}
		} else {
			// ed is vertical (col = na.Col, row in na.Row..nb.Row)
			// other is horizontal (row = oa.Row, col in oa.Col..ob.Col)
			rMin, rMax := na.Row, nb.Row
			if rMin > rMax {
				rMin, rMax = rMax, rMin
			}
			cMin, cMax := oa.Col, ob.Col
			if cMin > cMax {
				cMin, cMax = cMax, cMin
			}
			if na.Col > cMin && na.Col < cMax && oa.Row > rMin && oa.Row < rMax {
				return i
			}
		}
	}
	return -1
}

// CycleEdgeByNodes cycles the conveyor belt between nodeA and nodeB under strict guardrails.
func (e *Engine) CycleEdgeByNodes(nodeA, nodeB int) bool {
	idx := e.FindEdge(nodeA, nodeB)
	if idx < 0 {
		return false
	}
	return e.CycleEdge(idx)
}

// CycleEdge enforces strict guardrails (Rules 1-4) and updates edge count (0 -> 1 -> 2 -> 0).
// If edge is at 1 and upgrading to 2 would exceed either station's capacity, it cleanly cycles 1 -> 0.
func (e *Engine) CycleEdge(edgeIdx int) bool {
	if e.Phase == PhaseComplete || edgeIdx < 0 || edgeIdx >= e.EdgeCount {
		return false
	}

	ed := &e.Edges[edgeIdx]
	a := ed.A
	b := ed.B
	prev := ed.Count

	var next int
	switch prev {
	case 0:
		// Guardrail 1: Block crossing perpendicular active belt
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
		// Guardrail 2: Block exceeding either station's capacity
		fullA := e.Nodes[a].Connected >= e.Nodes[a].Target
		fullB := e.Nodes[b].Connected >= e.Nodes[b].Target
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
		// If both endpoints still have capacity, upgrade to twin belt (2); otherwise cleanly remove (0)
		if e.Nodes[a].Connected < e.Nodes[a].Target && e.Nodes[b].Connected < e.Nodes[b].Target {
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
		e.Removals++
		e.RemoveEvents++
	}

	e.Moves++
	e.pushUndo(edgeIdx, prev, next)
	e.SelectedNode = -1

	e.recomputeGraph(true)
	e.syncSushiPool()
	e.syncBuffers()
	return true
}

func (e *Engine) pushUndo(edgeIdx, prev, next int) {
	if e.UndoCount >= MaxUndo {
		// Shift oldest out (zero allocation)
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
	e.Undos++
	e.UndoEvents++
	e.SelectedNode = -1
	e.recomputeGraph(false)
	e.syncSushiPool()
	e.syncBuffers()
	return true
}

// TapNode implements tap-station -> tap-neighbor fallback (handles adjacent & distant nodes).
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
	// Not orthogonal neighbor -> switch selection cleanly
	e.SelectedNode = idx
	e.SelectEvents++
	e.syncBuffers()
	return true
}

// TapWorld handles tapping a station or directly tapping an active conveyor belt segment.
func (e *Engine) TapWorld(wx, wz float32) bool {
	if e.Phase == PhaseComplete {
		return false
	}
	if nodeIdx := e.findNodeNear(wx, wz, e.CellSize*0.48); nodeIdx >= 0 {
		return e.TapNode(nodeIdx)
	}
	if edgeIdx := e.findActiveEdgeNear(wx, wz, e.CellSize*0.30); edgeIdx >= 0 {
		e.SelectedNode = -1
		return e.CycleEdge(edgeIdx)
	}
	if e.SelectedNode >= 0 {
		e.SelectedNode = -1
		e.syncBuffers()
	}
	return false
}

// BeginDrag starts a swipe/drag gesture if pressed on a station.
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

// UpdateDrag tracks swipe direction and snaps a live rubber-band conveyor preview to the neighbor.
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
				if ed.Count > 0 {
					e.DragValid = true
				} else {
					crossed := e.findCrossingEdge(edgeIdx) >= 0
					full := e.Nodes[e.DragFromNode].Connected >= e.Nodes[e.DragFromNode].Target ||
						e.Nodes[target].Connected >= e.Nodes[target].Target
					e.DragValid = !crossed && !full
				}
			}
		}
	}
	e.syncBuffers()
	return e.DragTargetIdx
}

// EndDrag commits a swipe belt cycle if dragged past threshold, or falls back to TapWorld.
func (e *Engine) EndDrag(wx, wz float32) bool {
	if !e.DragActive || e.DragFromNode < 0 {
		return e.TapWorld(wx, wz)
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

	// Short press without drag -> treat as clean station tap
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

func (e *Engine) findActiveEdgeNear(wx, wz, radius float32) int {
	best := -1
	bestD2 := radius * radius
	margin := e.CellSize * 0.34

	for i := 0; i < e.EdgeCount; i++ {
		ed := e.Edges[i]
		if ed.Count == 0 {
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

// recomputeGraph updates degrees, connected components (Rule 5), isolated warnings, and win state.
func (e *Engine) recomputeGraph(emitEvents bool) {
	var prevSat [MaxNodes]bool
	for i := 0; i < e.NodeCount; i++ {
		prevSat[i] = e.Nodes[i].Connected == e.Nodes[i].Target
		e.Nodes[i].Connected = 0
		e.Nodes[i].Isolated = false
	}

	e.ActiveBelts = 0
	for i := 0; i < e.EdgeCount; i++ {
		c := e.Edges[i].Count
		if c > 0 {
			e.Nodes[e.Edges[i].A].Connected += c
			e.Nodes[e.Edges[i].B].Connected += c
			e.ActiveBelts += c
		}
	}

	e.SatisfiedCount = 0
	for i := 0; i < e.NodeCount; i++ {
		sat := e.Nodes[i].Connected == e.Nodes[i].Target
		if sat {
			e.SatisfiedCount++
			if emitEvents && !prevSat[i] {
				e.Nodes[i].PulseTimer = 0.55
				e.SatisfyEvents++
			}
		}
	}

	// Zero-allocation BFS to count connected components and identify sealed isolated sub-networks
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
		allSat := true
		for head < tail {
			u := e.bfsQueue[head]
			head++
			e.compNodes[compLen] = u
			compLen++
			if e.Nodes[u].Connected != e.Nodes[u].Target {
				allSat = false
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

		// If a connected group of >=2 stations is completely sealed off yet < NodeCount, flag isolated!
		if allSat && compLen >= 2 && compLen < e.NodeCount {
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

// syncSushiPool assigns gliding miniature 3D sushi plates across active conveyor belts.
func (e *Engine) syncSushiPool() {
	// Keep existing sushi on still-active edges; clear stale ones
	var edgeHas [MaxEdges][2]bool
	for i := 0; i < MaxSushi; i++ {
		if !e.Sushi[i].Active {
			continue
		}
		ei := e.Sushi[i].EdgeIdx
		if ei < 0 || ei >= e.EdgeCount || e.Edges[ei].Count == 0 {
			e.Sushi[i].Active = false
			continue
		}
		if e.Edges[ei].Count == 1 && e.Sushi[i].Lane != 0 {
			e.Sushi[i].Lane = 0
		}
		slot := 0
		if e.Sushi[i].Lane > 0 {
			slot = 1
		}
		if edgeHas[ei][slot] {
			e.Sushi[i].Active = false
		} else {
			edgeHas[ei][slot] = true
		}
	}

	// Spawn 1 sushi plate per active edge (2 on twin belts if pool has capacity)
	for ei := 0; ei < e.EdgeCount; ei++ {
		ed := e.Edges[ei]
		if ed.Count == 0 {
			continue
		}
		if ed.Count == 1 {
			if !edgeHas[ei][0] {
				e.spawnSushi(ei, 0, 1.0, (ei*3)%4)
			}
		} else {
			if !edgeHas[ei][0] {
				e.spawnSushi(ei, -1, 1.0, (ei*3)%4)
			}
			if !edgeHas[ei][1] {
				e.spawnSushi(ei, 1, -1.0, (ei*3+2)%4)
			}
		}
	}
	e.updateSushiPositions(0)
}

func (e *Engine) spawnSushi(edgeIdx, lane int, dir float32, kind int) {
	for i := 0; i < MaxSushi; i++ {
		if !e.Sushi[i].Active {
			t := float32(0.25 + float32((edgeIdx*37+i*19)%50)*0.01)
			e.Sushi[i] = SushiState{
				Active:  true,
				EdgeIdx: edgeIdx,
				Lane:    lane,
				T:       t,
				Dir:     dir,
				Speed:   0.32 + float32((edgeIdx+i)%3)*0.05,
				Kind:    kind,
				Scale:   1.0,
				Glow:    0.0,
			}
			return
		}
	}
}

func (e *Engine) updateSushiPositions(dt float32) {
	speedMul := float32(1.0)
	if e.Phase == PhaseComplete {
		speedMul = 1.65
	}
	laneOffset := e.CellSize * 0.115

	for i := 0; i < MaxSushi; i++ {
		s := &e.Sushi[i]
		if !s.Active {
			continue
		}
		ed := e.Edges[s.EdgeIdx]
		if ed.Count == 0 {
			s.Active = false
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

		// Keep sushi neatly between the two station plate rims
		plateMargin := e.CellSize * 0.42
		if length <= plateMargin*2.05 {
			// Directly adjacent stations: tiny sushi rides gently across the short bridge
			s.T += s.Dir * dt * 0.45 * speedMul
			if s.T > 0.72 {
				s.T = 0.72
				s.Dir = -1.0
			} else if s.T < 0.28 {
				s.T = 0.28
				s.Dir = 1.0
			}
			s.Scale = 0.72
		} else {
			tMin := plateMargin / length
			tMax := 1.0 - tMin
			span := tMax - tMin
			if span < 0.05 {
				span = 0.05
			}
			s.T += s.Dir * (dt * s.Speed * speedMul / length)
			if s.T > tMax {
				s.T = tMax
				s.Dir = -1.0
			} else if s.T < tMin {
				s.T = tMin
				s.Dir = 1.0
			}
			s.Scale = 1.0
		}

		ux := dx / length
		uz := dz / length
		px := -uz
		pz := ux

		off := float32(0.0)
		if ed.Count == 2 {
			if s.Lane < 0 {
				off = -laneOffset
			} else {
				off = laneOffset
			}
		}

		s.WorldX = na.WorldX + dx*s.T + px*off
		s.WorldZ = na.WorldZ + dz*s.T + pz*off
		s.WorldY = 0.068
		if ed.IsHorizontal {
			s.YawAngle = 0.0
		} else {
			s.YawAngle = 1.5707963
		}
		if e.Phase == PhaseComplete {
			s.Glow = 0.45 + 0.35*float32(math.Sin(float64(e.ElapsedSec*4.0+float32(i)*0.8)))
		} else {
			s.Glow = 0.0
		}
	}
}

// Step advances deterministic animations (zero heap allocations).
func (e *Engine) Step(dt float32) {
	if dt < 0 {
		dt = 0
	}
	if dt > 0.1 {
		dt = 0.1
	}
	e.FrameCount++
	e.ElapsedSec += dt
	if e.Phase == PhasePlaying {
		e.PlaySec += dt
	} else if e.Phase == PhaseComplete {
		e.VictoryT += dt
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

	e.updateSushiPositions(dt)
	e.syncBuffers()
}

// IsAnimating returns true if any visual motion, pulse, or active conveyor sushi is running.
func (e *Engine) IsAnimating() bool {
	if e.ActiveBelts > 0 || e.DragActive || e.AlertTimer > 0 || e.Phase == PhaseComplete {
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
	// --- 1. Header (32 floats = 8 x vec4) ---
	sushiActive := 0
	for i := 0; i < MaxSushi; i++ {
		if e.Sushi[i].Active {
			sushiActive++
		}
	}

	// h0
	e.Scene[0] = e.ElapsedSec
	e.Scene[1] = float32(e.GridCols)
	e.Scene[2] = float32(e.GridRows)
	e.Scene[3] = e.CellSize
	// h1
	e.Scene[4] = 0.0
	e.Scene[5] = e.BoardOffZ
	e.Scene[6] = float32(e.NodeCount)
	e.Scene[7] = float32(e.EdgeCount)
	// h2
	e.Scene[8] = float32(e.SelectedNode)
	e.Scene[9] = float32(e.Phase)
	e.Scene[10] = float32(e.ThemeIdx)
	e.Scene[11] = e.VictoryT
	// h3 (warm Japanese overhead key light direction)
	e.Scene[12] = -0.32
	e.Scene[13] = 0.88
	e.Scene[14] = 0.35
	e.Scene[15] = 1.0
	// h4 (drag rubber-band)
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
		e.Scene[16] = 0.0
		e.Scene[17] = 0.0
		e.Scene[18] = 0.0
		e.Scene[19] = 0.0
		e.Scene[20] = 0.0
	}
	// h5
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
	// h6
	e.Scene[24] = float32(e.AlertKind)
	e.Scene[25] = e.AlertTimer
	if e.AlertKind == AlertDisconnected {
		e.Scene[26] = 1.0
	} else {
		e.Scene[26] = 0.0
	}
	e.Scene[27] = float32(e.Moves)
	// h7
	e.Scene[28] = e.BoardHalfW
	e.Scene[29] = e.BoardHalfH
	e.Scene[30] = float32(sushiActive)
	e.Scene[31] = 0.0

	// --- 2. Theme Palette (32 floats = 8 x vec4) ---
	pal := ThemePalettes[e.ThemeIdx]
	for c := 0; c < ThemePaletteColors; c++ {
		off := SceneHeaderFloats + c*4
		e.Scene[off+0] = pal[c][0]
		e.Scene[off+1] = pal[c][1]
		e.Scene[off+2] = pal[c][2]
		e.Scene[off+3] = pal[c][3]
	}

	// --- 3. Nodes (MaxNodes * 8 floats) ---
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
		flags := 0
		if i == e.SelectedNode {
			flags |= NodeFlagSelected
		}
		if nd.Connected == nd.Target {
			flags |= NodeFlagSatisfied
		}
		if nd.Isolated {
			flags |= NodeFlagIsolated
		}
		if nd.ErrorTimer > 0 {
			flags |= NodeFlagError
		}
		if e.SelectedNode >= 0 && e.SelectedNode != i && e.FindEdge(e.SelectedNode, i) >= 0 {
			flags |= NodeFlagValidNeighbor
		}

		// Subtle lift when selected or pulsing
		lift := float32(0.0)
		if i == e.SelectedNode {
			lift = 0.025
		} else if nd.PulseTimer > 0 {
			lift = 0.022 * float32(math.Sin(float64(nd.PulseTimer*12.0)))
			if lift < 0 {
				lift = 0
			}
		}

		// Subtle horizontal shake when error guardrail triggers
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

		// Mirror to NodeTelemetry
		toff := i * 8
		e.NodeTelemetry[toff+0] = float32(nd.Col)
		e.NodeTelemetry[toff+1] = float32(nd.Row)
		e.NodeTelemetry[toff+2] = float32(nd.Target)
		e.NodeTelemetry[toff+3] = float32(nd.Connected)
		e.NodeTelemetry[toff+4] = nd.WorldX
		e.NodeTelemetry[toff+5] = nd.WorldZ
		e.NodeTelemetry[toff+6] = float32(flags)
		e.NodeTelemetry[toff+7] = float32(i)
	}

	// --- 4. Edges (MaxEdges * 8 floats) ---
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
		e.Scene[off+0] = na.WorldX
		e.Scene[off+1] = na.WorldZ
		e.Scene[off+2] = nb.WorldX
		e.Scene[off+3] = nb.WorldZ
		e.Scene[off+4] = float32(ed.Count)
		e.Scene[off+5] = ed.AnimProgress
		e.Scene[off+6] = ed.FlashTimer
		e.Scene[off+7] = ed.StyleSeed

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
		e.EdgeTelemetry[toff+6] = ed.FlashTimer
		e.EdgeTelemetry[toff+7] = float32(i)
	}

	// --- 5. Animated Sushi (MaxSushi * 8 floats) ---
	for i := 0; i < MaxSushi; i++ {
		off := SceneSushiOffset + i*8
		s := e.Sushi[i]
		if !s.Active {
			for k := 0; k < 8; k++ {
				e.Scene[off+k] = 0
			}
			continue
		}
		e.Scene[off+0] = s.WorldX
		e.Scene[off+1] = s.WorldY
		e.Scene[off+2] = s.WorldZ
		e.Scene[off+3] = s.YawAngle
		e.Scene[off+4] = float32(s.Kind)
		e.Scene[off+5] = s.Scale
		e.Scene[off+6] = s.Glow
		e.Scene[off+7] = float32(s.EdgeIdx)
	}

	// --- 6. Scalar State Snapshot (StateFloats = 32) ---
	e.State[0] = float32(e.FrameCount)
	e.State[1] = e.PlaySec
	e.State[2] = float32(e.LevelID)
	e.State[3] = float32(e.Phase)
	e.State[4] = float32(e.ThemeIdx)
	if e.IsAnimating() {
		e.State[5] = 1
	} else {
		e.State[5] = 0
	}
	e.State[6] = float32(e.Moves)
	e.State[7] = float32(e.Undos)
	e.State[8] = float32(e.Removals)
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
	e.State[19] = e.CellSize
	// Audio event counters (20..27)
	e.State[20] = float32(e.PlaceEvents)
	e.State[21] = float32(e.DoubleEvents)
	e.State[22] = float32(e.RemoveEvents)
	e.State[23] = float32(e.BlockedEvents)
	e.State[24] = float32(e.SatisfyEvents)
	e.State[25] = float32(e.UndoEvents)
	e.State[26] = float32(e.SelectEvents)
	e.State[27] = float32(e.CompleteEvents)
}
