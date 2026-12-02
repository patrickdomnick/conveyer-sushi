package sim

// Bounded Hashiwokakero solver (generation-time & test-time ONLY — never called from Step).
//
// It mirrors the engine rules exactly (nearest-visible-station corridors, Roadblocks sever
// sightlines, closed Directional ports disable a corridor, Passthrough overpass cells permit a
// legal crossing, otherwise crossings are exclusive, Limitless stations need >=1 link, all
// stations must end up in a single connected network) and answers questions such as:
//   - "Is this puzzle solvable at all?"
//   - "Is it still solvable if this overpass were a plain cell?"   (must be NO => overpass is used)
//   - "Is there a solution that uses the corridor this roadblock / closed port prevents?"
//     (must be YES => the mechanic really removes a tempting alternative)

// solveMods tweaks the puzzle before solving.
type solveMods struct {
	skipProp  int // prop index treated as absent (-1 = none)
	openNode  int // node whose DirMask is treated as DirAll (-1 = none)
	forceA    int // when >= 0, the corridor forceA<->forceB must carry >= 1 connector
	forceB    int
	extraProp int // optional extra roadblock cell appended (col,row) via extraCol/extraRow when >= 0
	extraCol  int
	extraRow  int
}

func noMods() solveMods {
	return solveMods{skipProp: -1, openNode: -1, forceA: -1, forceB: -1, extraProp: -1}
}

// Solve result codes.
const (
	solveNo      = 0
	solveYes     = 1
	solveUnknown = 2 // budget exhausted
)

type solverState struct {
	nodeCnt   int
	target    [MaxNodes]int // 0 => limitless
	limitles  [MaxNodes]bool
	nodeEdge  [MaxNodes][4]int
	nodeEdgeN [MaxNodes]int

	edgeCnt int
	ea, eb  [MaxEdges]int
	horiz   [MaxEdges]bool
	minC    [MaxEdges]int // minimum connectors required (1 for forced corridor)
	val     [MaxEdges]int // -1 undecided, 0..2
	blocked [MaxEdges]int // number of active conflicting positive edges
	conflN  [MaxEdges]int
	conflL  [MaxEdges][12]int

	conn   [MaxNodes]int // assigned connectors per node
	budget int
	steps  int

	uf [MaxNodes]int
}

var solverScratch solverState

type solverProp struct {
	col, row, kind int
}

func (s *solverState) find(x int) int {
	for s.uf[x] != x {
		s.uf[x] = s.uf[s.uf[x]]
		x = s.uf[x]
	}
	return x
}

// buildSolver constructs the candidate corridor graph from a generated puzzle.
func (s *solverState) build(res *genResult, mods solveMods) bool {
	s.nodeCnt = res.nodeCnt
	var props [MaxProps + 1]solverProp
	pc := 0
	for i := 0; i < res.propCnt; i++ {
		if i == mods.skipProp {
			continue
		}
		props[pc] = solverProp{res.props[i].Col, res.props[i].Row, res.props[i].Kind}
		pc++
	}
	if mods.extraProp >= 0 {
		props[pc] = solverProp{mods.extraCol, mods.extraRow, PropRoadblock}
		pc++
	}
	propAt := func(c, r int) int {
		for i := 0; i < pc; i++ {
			if props[i].col == c && props[i].row == r {
				return props[i].kind
			}
		}
		return PropNone
	}

	for i := 0; i < res.nodeCnt; i++ {
		s.limitles[i] = res.nodes[i].Limitless
		s.target[i] = res.nodes[i].Target
		s.nodeEdgeN[i] = 0
		s.conn[i] = 0
	}
	s.edgeCnt = 0

	mask := func(i int) int {
		if i == mods.openNode {
			return DirAll
		}
		m := res.nodes[i].DirMask
		if m == 0 {
			return DirAll
		}
		return m
	}

	for i := 0; i < res.nodeCnt; i++ {
		ni := res.nodes[i]
		bestRight, bestRightCol := -1, 1<<30
		bestDown, bestDownRow := -1, 1<<30
		for j := 0; j < res.nodeCnt; j++ {
			if i == j {
				continue
			}
			nj := res.nodes[j]
			if nj.Row == ni.Row && nj.Col > ni.Col && nj.Col < bestRightCol {
				bestRightCol, bestRight = nj.Col, j
			}
			if nj.Col == ni.Col && nj.Row > ni.Row && nj.Row < bestDownRow {
				bestDownRow, bestDown = nj.Row, j
			}
		}
		if bestRight >= 0 {
			blocked := false
			for c := ni.Col + 1; c < bestRightCol; c++ {
				if propAt(c, ni.Row) == PropRoadblock {
					blocked = true
					break
				}
			}
			if !blocked && (mask(i)&DirE) != 0 && (mask(bestRight)&DirW) != 0 {
				if !s.addEdge(i, bestRight, true) {
					return false
				}
			}
		}
		if bestDown >= 0 {
			blocked := false
			for r := ni.Row + 1; r < bestDownRow; r++ {
				if propAt(ni.Col, r) == PropRoadblock {
					blocked = true
					break
				}
			}
			if !blocked && (mask(i)&DirS) != 0 && (mask(bestDown)&DirN) != 0 {
				if !s.addEdge(i, bestDown, false) {
					return false
				}
			}
		}
	}

	// Pairwise crossing conflicts (exclusive unless the crossing cell is an overpass).
	for a := 0; a < s.edgeCnt; a++ {
		s.conflN[a] = 0
	}
	for a := 0; a < s.edgeCnt; a++ {
		if !s.horiz[a] {
			continue
		}
		na, nb := res.nodes[s.ea[a]], res.nodes[s.eb[a]]
		cMin, cMax := na.Col, nb.Col
		if cMin > cMax {
			cMin, cMax = cMax, cMin
		}
		for b := 0; b < s.edgeCnt; b++ {
			if s.horiz[b] {
				continue
			}
			oa, ob := res.nodes[s.ea[b]], res.nodes[s.eb[b]]
			rMin, rMax := oa.Row, ob.Row
			if rMin > rMax {
				rMin, rMax = rMax, rMin
			}
			if oa.Col > cMin && oa.Col < cMax && na.Row > rMin && na.Row < rMax {
				if propAt(oa.Col, na.Row) == PropPassthrough {
					continue
				}
				if s.conflN[a] < 12 {
					s.conflL[a][s.conflN[a]] = b
					s.conflN[a]++
				}
				if s.conflN[b] < 12 {
					s.conflL[b][s.conflN[b]] = a
					s.conflN[b]++
				}
			}
		}
	}

	for e := 0; e < s.edgeCnt; e++ {
		s.val[e] = -1
		s.blocked[e] = 0
		s.minC[e] = 0
		if mods.forceA >= 0 && ((s.ea[e] == mods.forceA && s.eb[e] == mods.forceB) || (s.ea[e] == mods.forceB && s.eb[e] == mods.forceA)) {
			s.minC[e] = 1
		}
	}
	return true
}

func (s *solverState) addEdge(a, b int, horiz bool) bool {
	if s.edgeCnt >= MaxEdges || s.nodeEdgeN[a] >= 4 || s.nodeEdgeN[b] >= 4 {
		return false
	}
	e := s.edgeCnt
	s.ea[e], s.eb[e], s.horiz[e] = a, b, horiz
	s.nodeEdge[a][s.nodeEdgeN[a]] = e
	s.nodeEdgeN[a]++
	s.nodeEdge[b][s.nodeEdgeN[b]] = e
	s.nodeEdgeN[b]++
	s.edgeCnt++
	return true
}

// nodeOK performs forward-checking for one node.
func (s *solverState) nodeOK(n int) bool {
	assigned := s.conn[n]
	avail := 0
	for k := 0; k < s.nodeEdgeN[n]; k++ {
		e := s.nodeEdge[n][k]
		if s.val[e] < 0 && s.blocked[e] == 0 {
			avail += 2
		}
	}
	// Forced corridor lower bounds keep their node feasible
	if s.limitles[n] {
		return assigned+avail >= 1
	}
	if assigned > s.target[n] {
		return false
	}
	return assigned+avail >= s.target[n]
}

// connectivityOK prunes states whose usable corridors can no longer form a single network,
// or whose saturated component is sealed off from the rest.
func (s *solverState) connectivityOK() bool {
	for i := 0; i < s.nodeCnt; i++ {
		s.uf[i] = i
	}
	for e := 0; e < s.edgeCnt; e++ {
		if s.val[e] > 0 || (s.val[e] < 0 && s.blocked[e] == 0) {
			ra, rb := s.find(s.ea[e]), s.find(s.eb[e])
			if ra != rb {
				s.uf[ra] = rb
			}
		}
	}
	root := s.find(0)
	for i := 1; i < s.nodeCnt; i++ {
		if s.find(i) != root {
			return false
		}
	}
	// Sealed component check on positive edges only.
	for i := 0; i < s.nodeCnt; i++ {
		s.uf[i] = i
	}
	for e := 0; e < s.edgeCnt; e++ {
		if s.val[e] > 0 {
			ra, rb := s.find(s.ea[e]), s.find(s.eb[e])
			if ra != rb {
				s.uf[ra] = rb
			}
		}
	}
	var open [MaxNodes]bool
	for i := 0; i < s.nodeCnt; i++ {
		if s.limitles[i] || s.conn[i] != s.target[i] {
			open[s.find(i)] = true
		}
	}
	comps := 0
	hasSealed := false
	for i := 0; i < s.nodeCnt; i++ {
		if s.find(i) == i {
			comps++
			if !open[i] {
				hasSealed = true
			}
		}
	}
	if hasSealed && comps > 1 {
		return false
	}
	return true
}

func (s *solverState) fullyConnected() bool {
	for i := 0; i < s.nodeCnt; i++ {
		s.uf[i] = i
	}
	for e := 0; e < s.edgeCnt; e++ {
		if s.val[e] > 0 {
			ra, rb := s.find(s.ea[e]), s.find(s.eb[e])
			if ra != rb {
				s.uf[ra] = rb
			}
		}
	}
	root := s.find(0)
	for i := 1; i < s.nodeCnt; i++ {
		if s.find(i) != root {
			return false
		}
	}
	return true
}

func (s *solverState) assign(e, v int) bool {
	s.val[e] = v
	s.conn[s.ea[e]] += v
	s.conn[s.eb[e]] += v
	if v > 0 {
		for k := 0; k < s.conflN[e]; k++ {
			s.blocked[s.conflL[e][k]]++
		}
	}
	ok := s.nodeOK(s.ea[e]) && s.nodeOK(s.eb[e])
	if ok && v > 0 {
		for k := 0; k < s.conflN[e] && ok; k++ {
			c := s.conflL[e][k]
			ok = s.nodeOK(s.ea[c]) && s.nodeOK(s.eb[c])
		}
	}
	return ok
}

func (s *solverState) unassign(e, v int) {
	s.val[e] = -1
	s.conn[s.ea[e]] -= v
	s.conn[s.eb[e]] -= v
	if v > 0 {
		for k := 0; k < s.conflN[e]; k++ {
			s.blocked[s.conflL[e][k]]--
		}
	}
}

// pickEdge chooses the undecided edge attached to the tightest node.
func (s *solverState) pickEdge() int {
	best, bestSlack := -1, 1<<30
	for n := 0; n < s.nodeCnt; n++ {
		avail := 0
		und := -1
		for k := 0; k < s.nodeEdgeN[n]; k++ {
			e := s.nodeEdge[n][k]
			if s.val[e] < 0 {
				if und < 0 {
					und = e
				}
				if s.blocked[e] == 0 {
					avail += 2
				}
			}
		}
		if und < 0 {
			continue
		}
		need := s.target[n] - s.conn[n]
		if s.limitles[n] {
			need = 1 - s.conn[n]
			if need < 0 {
				need = 0
			}
			need = 3 // limitless nodes branch late
		}
		slack := avail - need
		if slack < bestSlack {
			bestSlack, best = slack, und
		}
	}
	if best < 0 {
		for e := 0; e < s.edgeCnt; e++ {
			if s.val[e] < 0 {
				return e
			}
		}
	}
	return best
}

func (s *solverState) dfs() int {
	s.steps++
	if s.steps > s.budget {
		return solveUnknown
	}
	if !s.connectivityOK() {
		return solveNo
	}
	e := s.pickEdge()
	if e < 0 {
		// leaf: verify node sums & connectivity
		for n := 0; n < s.nodeCnt; n++ {
			if s.limitles[n] {
				if s.conn[n] < 1 {
					return solveNo
				}
			} else if s.conn[n] != s.target[n] {
				return solveNo
			}
		}
		if s.fullyConnected() {
			return solveYes
		}
		return solveNo
	}
	unknown := false
	for v := 2; v >= s.minC[e]; v-- {
		if v > 0 && s.blocked[e] != 0 {
			continue
		}
		ok := s.assign(e, v)
		if ok {
			r := s.dfs()
			if r == solveYes {
				s.unassign(e, v)
				return solveYes
			}
			if r == solveUnknown {
				unknown = true
			}
		}
		s.unassign(e, v)
		if unknown && s.steps > s.budget {
			return solveUnknown
		}
	}
	if unknown {
		return solveUnknown
	}
	return solveNo
}

// solveHashi returns solveYes/solveNo/solveUnknown for the puzzle under mods.
func solveHashi(res *genResult, mods solveMods, budget int) int {
	s := &solverScratch
	if !s.build(res, mods) {
		return solveUnknown
	}
	if s.nodeCnt == 0 {
		return solveNo
	}
	s.budget = budget
	s.steps = 0
	// A forced corridor that does not exist cannot be satisfied.
	if mods.forceA >= 0 {
		found := false
		for e := 0; e < s.edgeCnt; e++ {
			if s.minC[e] > 0 {
				found = true
			}
		}
		if !found {
			return solveNo
		}
	}
	for n := 0; n < s.nodeCnt; n++ {
		if !s.nodeOK(n) {
			return solveNo
		}
	}
	return s.dfs()
}

// neighborInDir returns the first station along (dc,dr) from node i, or -1, plus whether a
// roadblock severs that line of sight before reaching it.
func neighborInDir(res *genResult, i, dc, dr int) (nb int, severed bool) {
	c, r := res.nodes[i].Col, res.nodes[i].Row
	for step := 1; step < maxGenGrid; step++ {
		cc, rr := c+dc*step, r+dr*step
		if cc < 0 || rr < 0 || cc >= maxGenGrid || rr >= maxGenGrid {
			return -1, severed
		}
		for n := 0; n < res.nodeCnt; n++ {
			if res.nodes[n].Col == cc && res.nodes[n].Row == rr {
				return n, severed
			}
		}
		for p := 0; p < res.propCnt; p++ {
			if res.props[p].Col == cc && res.props[p].Row == rr && res.props[p].Kind == PropRoadblock {
				severed = true
			}
		}
	}
	return -1, severed
}
