package sim

// Deterministic xorshift32 PRNG (zero heap allocations, identical across Go & TinyGo WASM)
type rng32 struct {
	state uint32
}

func newRng(seed uint32) rng32 {
	if seed == 0 {
		seed = 0x9e3779b9
	}
	r := rng32{state: seed}
	r.next()
	r.next()
	return r
}

func (r *rng32) next() uint32 {
	x := r.state
	x ^= x << 13
	x ^= x >> 17
	x ^= x << 5
	if x == 0 {
		x = 0x6d2b79f5
	}
	r.state = x
	return x
}

func (r *rng32) intn(n int) int {
	if n <= 1 {
		return 0
	}
	return int(r.next() % uint32(n))
}

const maxGenGrid = 12

type genResult struct {
	nodes    [MaxNodes]NodeDef
	nodeCnt  int
	props    [MaxProps]PropDef
	propCnt  int
	solEdges [MaxEdges]SolEdgeDef
	solCnt   int
}

type genProfile struct {
	targetNodes int
	maxNodeDeg  int
	doublePct   int
	maxLoops    int
	rbQuota     int
	dirQuota    int
	limQuota    int
	passQuota   int
}

func profileFor(cols, rows, difficulty int) genProfile {
	area := cols * rows
	if difficulty < 0 {
		difficulty = 0
	}
	if difficulty > 5 {
		difficulty = 5
	}

	switch difficulty {
	case 0: // L1: Ultra-chill plain warmup (4x4, 4-5 stations, pure tree, very few connectors)
		nodes := area * 28 / 100
		if nodes < 4 {
			nodes = 4
		}
		if nodes > 5 {
			nodes = 5
		}
		return genProfile{
			targetNodes: nodes,
			maxNodeDeg:  3,
			doublePct:   10,
			maxLoops:    0,
			rbQuota:     1,
			dirQuota:    1,
			limQuota:    1,
			passQuota:   1,
		}
	case 1: // L2: Gentle signature mechanic intro (5x5, 6-7 stations, 0-1 loop, low connectors)
		nodes := area * 26 / 100
		if nodes < 6 {
			nodes = 6
		}
		if nodes > 7 {
			nodes = 7
		}
		return genProfile{
			targetNodes: nodes,
			maxNodeDeg:  4,
			doublePct:   16,
			maxLoops:    1,
			rbQuota:     1,
			dirQuota:    1,
			limQuota:    1,
			passQuota:   1,
		}
	case 2: // L3-L4: Easy-Medium solo mastery (5x5-6x6, 8-11 stations)
		nodes := area*28/100 + 1
		if nodes < 8 {
			nodes = 8
		}
		if nodes > 12 {
			nodes = 12
		}
		maxDeg := 4
		loops := 1
		dbl := 22
		if cols >= 6 || rows >= 6 {
			maxDeg = 5
			loops = 2
			dbl = 28
		}
		return genProfile{
			targetNodes: nodes,
			maxNodeDeg:  maxDeg,
			doublePct:   dbl,
			maxLoops:    loops,
			rbQuota:     2,
			dirQuota:    2,
			limQuota:    1,
			passQuota:   1,
		}
	case 3: // L5-L6: Track Peak & Cross-Mix I (7x7, 13-16 stations)
		nodes := area * 29 / 100
		if nodes < 12 {
			nodes = 12
		}
		if nodes > 16 {
			nodes = 16
		}
		return genProfile{
			targetNodes: nodes,
			maxNodeDeg:  6,
			doublePct:   35,
			maxLoops:    3,
			rbQuota:     2,
			dirQuota:    3,
			limQuota:    2,
			passQuota:   2,
		}
	case 4: // L7-L8: Cross-Mix II & Triple Mix I (8x8, 17-20 stations)
		nodes := area * 30 / 100
		if nodes < 16 {
			nodes = 16
		}
		if nodes > 21 {
			nodes = 21
		}
		return genProfile{
			targetNodes: nodes,
			maxNodeDeg:  7,
			doublePct:   39,
			maxLoops:    5,
			rbQuota:     3,
			dirQuota:    4,
			limQuota:    2,
			passQuota:   2,
		}
	default: // L9-L10: Pre-Finale (9x9) & Max Difficulty Finale (10x10, all 4 mechanics!)
		nodes := area * 29 / 100
		if cols >= 10 || rows >= 10 {
			nodes = 28
		}
		if nodes < 20 {
			nodes = 20
		}
		if nodes > 32 {
			nodes = 32
		}
		loops := 6
		dbl := 42
		if cols >= 10 || rows >= 10 {
			loops = 7
			dbl = 46
		}
		return genProfile{
			targetNodes: nodes,
			maxNodeDeg:  8,
			doublePct:   dbl,
			maxLoops:    loops,
			rbQuota:     4,
			dirQuota:    5,
			limQuota:    3,
			passQuota:   3,
		}
	}
}

// generatePuzzle constructs a 100% guaranteed-connected, zero-illegal-crossing Hashiwokakero
// puzzle on cols x rows (4..10) with optional Limitless, Roadblock, Directional, and Passthrough mechanics.
func generatePuzzle(cols, rows int, seed uint32, mechMask uint32, difficulty int) genResult {
	var best genResult
	for attempt := uint32(0); attempt < 64; attempt++ {
		cand := generatePuzzleOnce(cols, rows, seed+attempt*7919, mechMask, difficulty)
		best = cand
		if hasRequestedMechanics(&cand, mechMask) {
			return cand
		}
	}
	return best
}

func hasRequestedMechanics(res *genResult, mechMask uint32) bool {
	if (mechMask & MechLimitless) != 0 {
		ok := false
		for i := 0; i < res.nodeCnt; i++ {
			if res.nodes[i].Limitless {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if (mechMask & MechRoadblock) != 0 {
		ok := false
		for i := 0; i < res.propCnt; i++ {
			if res.props[i].Kind == PropRoadblock {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if (mechMask & MechDirectional) != 0 {
		ok := false
		for i := 0; i < res.nodeCnt; i++ {
			if res.nodes[i].DirMask != DirAll {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	if (mechMask & MechPassthrough) != 0 {
		ok := false
		for i := 0; i < res.propCnt; i++ {
			if res.props[i].Kind == PropPassthrough {
				ok = true
				break
			}
		}
		if !ok {
			return false
		}
	}
	return true
}

func generatePuzzleOnce(cols, rows int, seed uint32, mechMask uint32, difficulty int) genResult {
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

	r := newRng(seed ^ (uint32(cols) * 73856093) ^ (uint32(rows) * 19349663) ^ (mechMask * 83492791) ^ (uint32(difficulty) * 2654435761))
	prof := profileFor(cols, rows, difficulty)

	var res genResult

	var nodeGrid [maxGenGrid][maxGenGrid]int
	var hTrack [maxGenGrid][maxGenGrid]bool
	var vTrack [maxGenGrid][maxGenGrid]bool
	var propGrid [maxGenGrid][maxGenGrid]int
	var deg [MaxNodes]int
	var usedDirs [MaxNodes]int

	for y := 0; y < rows; y++ {
		for x := 0; x < cols; x++ {
			nodeGrid[y][x] = -1
		}
	}

	addNode := func(c, row int) int {
		idx := res.nodeCnt
		res.nodes[idx] = NodeDef{Col: c, Row: row, Target: 0, DirMask: DirAll}
		nodeGrid[row][c] = idx
		res.nodeCnt++
		return idx
	}

	addProp := func(c, row, kind int) bool {
		if res.propCnt >= MaxProps || nodeGrid[row][c] >= 0 || propGrid[row][c] != PropNone {
			return false
		}
		propGrid[row][c] = kind
		res.props[res.propCnt] = PropDef{Col: c, Row: row, Kind: kind}
		res.propCnt++
		return true
	}

	maxPassthroughs := 0
	if (mechMask & MechPassthrough) != 0 {
		maxPassthroughs = prof.passQuota
	}
	passthroughCount := 0

	dirs := [4][3]int{
		{0, -1, DirN},
		{1, 0, DirE},
		{0, 1, DirS},
		{-1, 0, DirW},
	}
	oppDir := [4]int{DirS, DirW, DirN, DirE}

	canLaySegment := func(c0, r0, c1, r1 int, allowNewPass bool) (bool, int, int) {
		isHoriz := r0 == r1
		crossC, crossR := -1, -1
		if isHoriz {
			lo, hi := c0, c1
			if lo > hi {
				lo, hi = hi, lo
			}
			for c := lo + 1; c < hi; c++ {
				if nodeGrid[r0][c] >= 0 || hTrack[r0][c] || propGrid[r0][c] == PropRoadblock {
					return false, -1, -1
				}
				if vTrack[r0][c] {
					if propGrid[r0][c] == PropPassthrough {
						continue
					}
					if allowNewPass && passthroughCount < maxPassthroughs && crossC < 0 {
						crossC, crossR = c, r0
					} else {
						return false, -1, -1
					}
				}
			}
		} else {
			lo, hi := r0, r1
			if lo > hi {
				lo, hi = hi, lo
			}
			for y := lo + 1; y < hi; y++ {
				if nodeGrid[y][c0] >= 0 || vTrack[y][c0] || propGrid[y][c0] == PropRoadblock {
					return false, -1, -1
				}
				if hTrack[y][c0] {
					if propGrid[y][c0] == PropPassthrough {
						continue
					}
					if allowNewPass && passthroughCount < maxPassthroughs && crossC < 0 {
						crossC, crossR = c0, y
					} else {
						return false, -1, -1
					}
				}
			}
		}
		return true, crossC, crossR
	}

	commitEdge := func(u, v, dirIdx, weight, crossC, crossR int) {
		if res.solCnt >= MaxEdges {
			return
		}
		nu := res.nodes[u]
		nv := res.nodes[v]
		if crossC >= 0 && crossR >= 0 {
			if addProp(crossC, crossR, PropPassthrough) {
				passthroughCount++
			}
		}
		if nu.Row == nv.Row {
			lo, hi := nu.Col, nv.Col
			if lo > hi {
				lo, hi = hi, lo
			}
			for c := lo + 1; c < hi; c++ {
				hTrack[nu.Row][c] = true
			}
		} else {
			lo, hi := nu.Row, nv.Row
			if lo > hi {
				lo, hi = hi, lo
			}
			for y := lo + 1; y < hi; y++ {
				vTrack[y][nu.Col] = true
			}
		}
		res.solEdges[res.solCnt] = SolEdgeDef{
			C0: nu.Col, R0: nu.Row,
			C1: nv.Col, R1: nv.Row,
			Count: weight,
		}
		res.solCnt++
		deg[u] += weight
		deg[v] += weight
		usedDirs[u] |= dirs[dirIdx][2]
		usedDirs[v] |= oppDir[dirIdx]
	}

	// Anchor station(s): when MechPassthrough is requested on >=5x5, seed a clean connected overpass motif!
	if (mechMask&MechPassthrough) != 0 && cols >= 5 && rows >= 5 {
		mc := 1 + r.intn(cols-2)
		mr := 1 + r.intn(rows-2)
		cL := mc - 1 - r.intn(mc)
		cR := mc + 1 + r.intn(cols-1-mc)
		rT := mr - 1 - r.intn(mr)
		rB := mr + 1 + r.intn(rows-1-mr)

		nL := addNode(cL, mr)
		nR := addNode(cR, mr)
		nT := addNode(mc, rT)
		nB := addNode(mc, rB)
		// Corner node linking the horizontal & vertical branches so the whole graph starts 100% connected!
		cornerMode := r.intn(4)
		var nC int
		wH := 1
		if r.intn(100) < prof.doublePct {
			wH = 2
		}
		wV := 1
		if r.intn(100) < prof.doublePct {
			wV = 2
		}
		commitEdge(nL, nR, 1, wH, -1, -1)       // East: nL -> nR
		commitEdge(nT, nB, 2, wV, mc, mr)       // South: nT -> nB across overpass (mc, mr)
		switch cornerMode {
		case 0:
			nC = addNode(cL, rT)
			commitEdge(nC, nT, 1, 1, -1, -1)
			commitEdge(nC, nL, 2, 1, -1, -1)
		case 1:
			nC = addNode(cR, rT)
			commitEdge(nT, nC, 1, 1, -1, -1)
			commitEdge(nC, nR, 2, 1, -1, -1)
		case 2:
			nC = addNode(cL, rB)
			commitEdge(nL, nC, 2, 1, -1, -1)
			commitEdge(nC, nB, 1, 1, -1, -1)
		default:
			nC = addNode(cR, rB)
			commitEdge(nR, nC, 2, 1, -1, -1)
			commitEdge(nB, nC, 1, 1, -1, -1)
		}
	} else {
		startC := 1 + r.intn(cols-2)
		startR := 1 + r.intn(rows-2)
		addNode(startC, startR)
	}

	// Phase 1: Grow connected spanning tree of stations
	for attempts := 0; attempts < 550 && res.nodeCnt < prof.targetNodes; attempts++ {
		u := r.intn(res.nodeCnt)
		if deg[u] >= prof.maxNodeDeg {
			continue
		}
		dIdx := r.intn(4)
		if (usedDirs[u] & dirs[dIdx][2]) != 0 {
			continue
		}
		dc, dr := dirs[dIdx][0], dirs[dIdx][1]

		maxDist := 0
		for step := 1; step < cols+rows; step++ {
			nc := res.nodes[u].Col + dc*step
			nr := res.nodes[u].Row + dr*step
			if nc < 0 || nc >= cols || nr < 0 || nr >= rows {
				break
			}
			if nodeGrid[nr][nc] >= 0 {
				break
			}
			maxDist = step
		}
		if maxDist < 1 {
			continue
		}

		dist := 1
		if maxDist >= 2 {
			minD := 2
			span := maxDist - minD + 1
			if span > 3 {
				span = 3
			}
			dist = minD + r.intn(span)
			if dist > maxDist {
				dist = maxDist
			}
		}
		nc := res.nodes[u].Col + dc*dist
		nr := res.nodes[u].Row + dr*dist

		if nodeGrid[nr][nc] >= 0 || hTrack[nr][nc] || vTrack[nr][nc] || propGrid[nr][nc] != PropNone {
			continue
		}

		allowPass := (mechMask&MechPassthrough) != 0 && res.nodeCnt >= 3
		ok, cc, cr := canLaySegment(res.nodes[u].Col, res.nodes[u].Row, nc, nr, allowPass)
		if !ok {
			continue
		}

		v := addNode(nc, nr)
		w := 1
		if r.intn(100) < prof.doublePct && deg[u]+2 <= prof.maxNodeDeg {
			w = 2
		}
		commitEdge(u, v, dIdx, w, cc, cr)
	}

	// Phase 2: Add non-trivial loops (0 on L1 Plain Warmup! Guaranteed crossing attempt when Passthrough enabled)
	maxExtra := prof.maxLoops
	if (mechMask&MechPassthrough) != 0 && passthroughCount == 0 && maxExtra < 1 {
		maxExtra = 1
	}
	extraAdded := 0
	for attempts := 0; attempts < 260 && extraAdded < maxExtra; attempts++ {
		u := r.intn(res.nodeCnt)
		if deg[u] >= prof.maxNodeDeg {
			continue
		}
		dIdx := r.intn(4)
		if (usedDirs[u] & dirs[dIdx][2]) != 0 {
			continue
		}
		dc, dr := dirs[dIdx][0], dirs[dIdx][1]

		v := -1
		for step := 1; step < cols+rows; step++ {
			nc := res.nodes[u].Col + dc*step
			nr := res.nodes[u].Row + dr*step
			if nc < 0 || nc >= cols || nr < 0 || nr >= rows {
				break
			}
			if nodeGrid[nr][nc] >= 0 {
				v = nodeGrid[nr][nc]
				break
			}
		}
		if v < 0 || deg[v] >= prof.maxNodeDeg || (usedDirs[v]&oppDir[dIdx]) != 0 {
			continue
		}
		allowPass := (mechMask & MechPassthrough) != 0
		ok, cc, cr := canLaySegment(res.nodes[u].Col, res.nodes[u].Row, res.nodes[v].Col, res.nodes[v].Row, allowPass)
		if !ok {
			continue
		}
		if (mechMask&MechPassthrough) != 0 && passthroughCount == 0 && cc < 0 && attempts < 180 {
			continue
		}
		w := 1
		if r.intn(100) < prof.doublePct && deg[u]+2 <= prof.maxNodeDeg && deg[v]+2 <= prof.maxNodeDeg {
			w = 2
		}
		commitEdge(u, v, dIdx, w, cc, cr)
		extraAdded++
	}

	// Assign exact Targets from solution degrees
	for i := 0; i < res.nodeCnt; i++ {
		res.nodes[i].Target = deg[i]
		if res.nodes[i].Target < 1 {
			res.nodes[i].Target = 1
		}
	}

	// Phase 3: Apply Special Mechanic — Roadblocks on empty cells between non-connected visible stations
	if (mechMask & MechRoadblock) != 0 {
		rbQuota := prof.rbQuota
		rbPlaced := 0
		for pass := 0; pass < 2 && rbPlaced < rbQuota; pass++ {
			for tries := 0; tries < 120 && rbPlaced < rbQuota; tries++ {
				c := r.intn(cols)
				row := r.intn(rows)
				if nodeGrid[row][c] >= 0 || hTrack[row][c] || vTrack[row][c] || propGrid[row][c] != PropNone {
					continue
				}
				if pass == 0 {
					blocksSight := false
					hasLeft, hasRight := false, false
					for x := c - 1; x >= 0; x-- {
						if nodeGrid[row][x] >= 0 {
							hasLeft = true
							break
						}
					}
					for x := c + 1; x < cols; x++ {
						if nodeGrid[row][x] >= 0 {
							hasRight = true
							break
						}
					}
					if hasLeft && hasRight {
						blocksSight = true
					}
					hasUp, hasDown := false, false
					for y := row - 1; y >= 0; y-- {
						if nodeGrid[y][c] >= 0 {
							hasUp = true
							break
						}
					}
					for y := row + 1; y < rows; y++ {
						if nodeGrid[y][c] >= 0 {
							hasDown = true
							break
						}
					}
					if hasUp && hasDown {
						blocksSight = true
					}
					if !blocksSight {
						continue
					}
				}
				if addProp(c, row, PropRoadblock) {
					rbPlaced++
				}
			}
		}
	}

	// Phase 4: Apply Special Mechanic — Directional Ports
	if (mechMask & MechDirectional) != 0 {
		dirQuota := prof.dirQuota
		dirApplied := 0
		startOff := r.intn(res.nodeCnt)
		for k := 0; k < res.nodeCnt && dirApplied < dirQuota; k++ {
			i := (startOff + k) % res.nodeCnt
			used := usedDirs[i]
			usedBits := 0
			for b := 0; b < 4; b++ {
				if (used & (1 << uint(b))) != 0 {
					usedBits++
				}
			}
			if usedBits == 0 || usedBits >= 4 {
				continue
			}
			mask := used
			if usedBits == 1 && r.intn(2) == 0 {
				for b := 0; b < 4; b++ {
					bit := 1 << uint(b)
					if (mask & bit) == 0 {
						mask |= bit
						break
					}
				}
			}
			if mask != DirAll {
				res.nodes[i].DirMask = mask
				dirApplied++
			}
		}
	}

	// Phase 5: Apply Special Mechanic — Limitless Nodes (∞ wildcard capacity)
	if (mechMask & MechLimitless) != 0 {
		limQuota := prof.limQuota
		limApplied := 0
		startOff := r.intn(res.nodeCnt)
		for k := 0; k < res.nodeCnt && limApplied < limQuota; k++ {
			i := (startOff + k) % res.nodeCnt
			if res.nodes[i].Target >= 2 && res.nodes[i].DirMask == DirAll {
				res.nodes[i].Limitless = true
				res.nodes[i].Target = 0
				limApplied++
			}
		}
	}

	return res
}

// DailySpecForDate derives a deterministic daily puzzle spec from YYYYMMDD.
func DailySpecForDate(dateKey uint32) (cols, rows, theme int, mechMask uint32, seed uint32) {
	if dateKey == 0 {
		dateKey = 20261201
	}
	h := dateKey ^ 0x5a17c3d1
	h ^= h >> 15
	h *= 0x85ebca6b
	h ^= h >> 13

	theme = int(h % ThemeCount)
	sizes := [4]int{6, 7, 8, 9}
	sz := sizes[(h>>4)%4]
	cols, rows = sz, sz

	mechChoices := [6]uint32{
		MechNone,
		MechLimitless,
		MechRoadblock,
		MechDirectional,
		MechPassthrough,
		MechLimitless | MechRoadblock,
	}
	mechMask = mechChoices[(h>>8)%6]
	seed = (h ^ (dateKey * 2654435761)) | 1
	return
}
