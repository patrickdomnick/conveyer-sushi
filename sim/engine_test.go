package sim

import "testing"

func nodeAt(t *testing.T, e *Engine, col, row int) int {
	t.Helper()
	for i := 0; i < e.NodeCount; i++ {
		if e.Nodes[i].Col == col && e.Nodes[i].Row == row {
			return i
		}
	}
	t.Fatalf("no node at (%d,%d)", col, row)
	return -1
}

func solveFromStoredSolution(t *testing.T, e *Engine) {
	t.Helper()
	for ei := 0; ei < e.EdgeCount; ei++ {
		want := e.Edges[ei].SolutionCount
		for k := 0; k < want; k++ {
			if e.Phase == PhaseComplete {
				// Loose boards (Limitless etc.) may legitimately be completed by an equivalent
				// alternative solution before every stored edge is placed.
				return
			}
			if !e.CycleEdge(ei) {
				t.Fatalf("level %d: failed placing solution edge %d (%d/%d), alert=%d", e.LevelID, ei, k+1, want, e.AlertKind)
			}
		}
	}
	if e.Phase != PhaseComplete || e.ComponentCount != 1 || e.SatisfiedCount != e.NodeCount {
		t.Fatalf("level %d did not complete: phase=%d sat=%d/%d comp=%d", e.LevelID, e.Phase, e.SatisfiedCount, e.NodeCount, e.ComponentCount)
	}
}

func countMechanics(e *Engine) (lim, rb, dir, pass int) {
	for i := 0; i < e.NodeCount; i++ {
		if e.Nodes[i].Limitless {
			lim++
		}
		if e.Nodes[i].DirMask != DirAll {
			dir++
		}
	}
	for i := 0; i < e.PropCount; i++ {
		if e.Props[i].Kind == PropRoadblock {
			rb++
		} else if e.Props[i].Kind == PropPassthrough {
			pass++
		}
	}
	return
}

func TestAll40CampaignLevelsScalingAndSolvability(t *testing.T) {
	var e Engine
	worldSig := [NumWorlds]uint32{MechLimitless, MechRoadblock, MechDirectional, MechPassthrough}

	for w := 0; w < NumWorlds; w++ {
		sig := worldSig[w]
		var prevSize int
		for lv := 0; lv < LevelsPerWorld; lv++ {
			id := w*LevelsPerWorld + lv
			e.LoadCampaignLevel(id)
			if e.GridCols < prevSize {
				t.Fatalf("world %d L%d shrank from %d to %d", w, lv+1, prevSize, e.GridCols)
			}
			prevSize = e.GridCols
			solveFromStoredSolution(t, &e)

			lim, rb, dir, pass := countMechanics(&e)
			spec := CampaignLevels[id]

			switch lv {
			case 0: // L1: 4x4 Plain Warmup, few stations & few connectors!
				if e.GridCols != 4 || spec.MechMask != MechNone {
					t.Fatalf("world %d L1 must be 4x4 plain, got %dx%d mask=%d", w, e.GridCols, e.GridRows, spec.MechMask)
				}
				if e.NodeCount > 6 || e.ActiveBelts > 8 {
					t.Fatalf("world %d L1 should be small & low-connector, got nodes=%d belts=%d", w, e.NodeCount, e.ActiveBelts)
				}
				if lim+rb+dir+pass != 0 {
					t.Fatalf("world %d L1 must have 0 special mechanics", w)
				}
			case 1: // L2: 5x5 Signature Mechanic Intro
				if e.GridCols != 5 || spec.MechMask != sig {
					t.Fatalf("world %d L2 must be 5x5 signature (%d), got %dx%d mask=%d", w, sig, e.GridCols, e.GridRows, spec.MechMask)
				}
			case 2, 3, 4: // L3-L5: Solo signature mechanic ramp
				if spec.MechMask != sig {
					t.Fatalf("world %d L%d must stay on signature mechanic %d, got %d", w, lv+1, sig, spec.MechMask)
				}
			case 9: // L10: 10x10 Max Difficulty Finale with ALL 4 special mechanics!
				if e.GridCols != 10 || spec.MechMask != MechAll {
					t.Fatalf("world %d L10 must be 10x10 MechAll, got %dx%d mask=%d", w, e.GridCols, e.GridRows, spec.MechMask)
				}
				if lim == 0 || rb == 0 || dir == 0 || pass == 0 {
					t.Fatalf("world %d L10 must contain all 4 mechanics on board, got lim=%d rb=%d dir=%d pass=%d", w, lim, rb, dir, pass)
				}
			}

			// Verify every requested mechanic bit actually appears on the generated board!
			if (spec.MechMask&MechLimitless) != 0 && lim == 0 {
				t.Fatalf("campaign id=%d missing Limitless node", id)
			}
			if (spec.MechMask&MechRoadblock) != 0 && rb == 0 {
				t.Fatalf("campaign id=%d missing Roadblock prop", id)
			}
			if (spec.MechMask&MechDirectional) != 0 && dir == 0 {
				t.Fatalf("campaign id=%d missing Directional node", id)
			}
			if (spec.MechMask&MechPassthrough) != 0 && pass == 0 {
				t.Fatalf("campaign id=%d missing Passthrough overpass", id)
			}
		}
	}
}

func TestReferenceKaitenClassicBonus(t *testing.T) {
	var e Engine
	e.LoadClassicReference()
	if e.GridCols != 9 || e.GridRows != 9 || e.NodeCount != 23 {
		t.Fatalf("expected 9x9 with 23 nodes, got %dx%d with %d", e.GridCols, e.GridRows, e.NodeCount)
	}
	solveFromStoredSolution(t, &e)
	if e.ActiveBelts != 29 {
		t.Fatalf("expected 29 belts on reference solution, got %d", e.ActiveBelts)
	}
}

func TestSpecialMechanicLimitlessNodes(t *testing.T) {
	var e Engine
	nodes := []NodeDef{
		{Col: 0, Row: 0, Target: 0, Limitless: true, DirMask: DirAll},
		{Col: 2, Row: 0, Target: 2, DirMask: DirAll},
		{Col: 0, Row: 2, Target: 2, DirMask: DirAll},
	}
	e.loadLevelData(4, 4, nodes, nil, nil)

	// Connect 1 belt -> Limitless node immediately satisfied, can still accept 2nd, 3rd, 4th belts!
	if !e.CycleEdgeByNodes(0, 1) {
		t.Fatal("failed 1st belt on limitless node")
	}
	if !e.nodeSatisfied(0) {
		t.Fatal("limitless node should be satisfied once Connected >= 1")
	}
	if !e.CycleEdgeByNodes(0, 1) {
		t.Fatal("limitless node must accept 2nd parallel belt")
	}
	if !e.CycleEdgeByNodes(0, 2) || !e.CycleEdgeByNodes(0, 2) {
		t.Fatal("limitless node must accept 3rd & 4th belts with no upper cap")
	}
	if e.Phase != PhaseComplete {
		t.Fatalf("expected PhaseComplete with limitless hub connected to all neighbors, phase=%d", e.Phase)
	}
}

func TestSpecialMechanicRoadblockSeversSightline(t *testing.T) {
	var e Engine
	nodes := []NodeDef{
		{Col: 0, Row: 0, Target: 1, DirMask: DirAll},
		{Col: 2, Row: 0, Target: 1, DirMask: DirAll},
	}
	props := []PropDef{
		{Col: 1, Row: 0, Kind: PropRoadblock},
	}
	e.loadLevelData(4, 4, nodes, props, nil)

	if e.FindEdge(0, 1) >= 0 {
		t.Fatal("roadblock at (1,0) must sever orthogonal candidate edge between (0,0) and (2,0)")
	}
}

func TestSpecialMechanicDirectionalPortGuardrail(t *testing.T) {
	var e Engine
	nodes := []NodeDef{
		{Col: 0, Row: 0, Target: 1, DirMask: DirS}, // Only South open; East is closed!
		{Col: 2, Row: 0, Target: 1, DirMask: DirAll},
		{Col: 0, Row: 2, Target: 1, DirMask: DirAll},
	}
	e.loadLevelData(4, 4, nodes, nil, nil)

	if e.CycleEdgeByNodes(0, 1) {
		t.Fatal("expected East closed port on node 0 to reject belt (0)-(1)")
	}
	if e.AlertKind != AlertPortClosed {
		t.Fatalf("expected AlertPortClosed (%d), got %d", AlertPortClosed, e.AlertKind)
	}
	if !e.CycleEdgeByNodes(0, 2) {
		t.Fatal("expected South open port on node 0 to accept belt (0)-(2)")
	}
}

func TestSpecialMechanicPassthroughOverpassAllowsCrossingWithoutMerging(t *testing.T) {
	var e Engine
	nodes := []NodeDef{
		{Col: 0, Row: 1, Target: 1, DirMask: DirAll},
		{Col: 2, Row: 1, Target: 1, DirMask: DirAll},
		{Col: 1, Row: 0, Target: 1, DirMask: DirAll},
		{Col: 1, Row: 2, Target: 1, DirMask: DirAll},
	}
	props := []PropDef{
		{Col: 1, Row: 1, Kind: PropPassthrough},
	}
	e.loadLevelData(3, 3, nodes, props, nil)

	if !e.CycleEdgeByNodes(0, 1) {
		t.Fatal("horizontal belt through passthrough should succeed")
	}
	if !e.CycleEdgeByNodes(2, 3) {
		t.Fatal("vertical belt crossing through passthrough overpass must be allowed")
	}
	// Crucial Rule 5 invariant: crossing over/under does NOT merge the two separate networks!
	if e.ComponentCount != 2 {
		t.Fatalf("passthrough crossing must keep 2 separate components, got %d", e.ComponentCount)
	}
	if e.Phase == PhaseComplete {
		t.Fatal("disconnected crossing components must not trigger PhaseComplete")
	}
	if !e.Props[0].HasH || !e.Props[0].HasV {
		t.Fatal("passthrough prop should track both active horizontal and vertical crossings")
	}
}

func TestDailyRandomAndCustomModes(t *testing.T) {
	var e1, e2 Engine
	e1.LoadDaily(20261201)
	e2.LoadDaily(20261201)
	if e1.NodeCount != e2.NodeCount || e1.ThemeIdx != e2.ThemeIdx || e1.GridCols != e2.GridCols {
		t.Fatal("daily puzzle must be deterministic for same YYYYMMDD")
	}
	solveFromStoredSolution(t, &e1)

	for diff := 0; diff < 4; diff++ {
		e1.LoadRandom(424242+uint32(diff), diff, diff)
		solveFromStoredSolution(t, &e1)
	}

	e1.LoadCustomGenerated(998877, 10, 10, ThemeFactory, MechAll)
	solveFromStoredSolution(t, &e1)
}

func TestPCHoverCorridorAndRightClick(t *testing.T) {
	var e Engine
	e.LoadClassicReference()
	n00 := nodeAt(t, &e, 0, 0)
	n20 := nodeAt(t, &e, 2, 0)
	midX := (e.Nodes[n00].WorldX + e.Nodes[n20].WorldX) * 0.5
	midZ := e.Nodes[n00].WorldZ

	if e.HoverWorld(midX, midZ) == 0 || e.HoveredEdge < 0 {
		t.Fatal("hovering empty orthogonal corridor should highlight candidate edge")
	}
	if !e.TapWorld(midX, midZ, true) || e.ActiveBelts != 1 {
		t.Fatal("left-clicking empty corridor should place 1 belt")
	}
	if !e.TapWorld(midX, midZ, true) || e.ActiveBelts != 2 {
		t.Fatal("second left-click should upgrade to twin belt")
	}
	if !e.RightClickWorld(midX, midZ) || e.ActiveBelts != 1 {
		t.Fatal("right-click should decrement belt 2 -> 1")
	}
	if !e.RightClickWorld(midX, midZ) || e.ActiveBelts != 0 {
		t.Fatal("second right-click should remove belt 1 -> 0")
	}
}

func TestZeroAllocStep(t *testing.T) {
	var e Engine
	e.LoadCampaignLevel(39) // 10x10 multi-mechanic finale
	if e.EdgeCount > 0 {
		e.CycleEdge(0)
	}
	allocs := testing.AllocsPerRun(100, func() {
		e.Step(1.0 / 60.0)
	})
	if allocs > 0 {
		t.Fatalf("Step hot path allocated %.2f times per call; must be 0", allocs)
	}
}

func TestDoubleEdgeTravelersUseOppositeLanes(t *testing.T) {
	var e Engine
	e.LoadCampaignLevel(2)
	// Find an edge whose solution weight is 2 (or any edge whose endpoints allow a double).
	target := -1
	for ei := 0; ei < e.EdgeCount; ei++ {
		if e.Edges[ei].SolutionCount == 2 {
			target = ei
			break
		}
	}
	if target < 0 {
		t.Skip("no double-weight solution edge on this level")
	}
	if !e.CycleEdge(target) { // single connector -> spawns Lane 0 traveler
		t.Fatal("could not place first connector")
	}
	for i := 0; i < 20; i++ {
		e.Step(1.0 / 60)
	}
	if !e.CycleEdge(target) { // double connector
		t.Fatal("could not place second connector")
	}
	for i := 0; i < 60; i++ {
		e.Step(1.0 / 60)
	}
	var lanes []int
	var offs []float32
	for i := 0; i < MaxTravelers; i++ {
		tr := e.Travelers[i]
		if tr.Active && tr.EdgeIdx == target {
			lanes = append(lanes, tr.Lane)
			offs = append(offs, tr.LaneOff)
		}
	}
	if len(lanes) != 2 {
		t.Fatalf("double edge must have exactly 2 travelers, got %d", len(lanes))
	}
	if lanes[0] == lanes[1] || offs[0]*offs[1] >= 0 {
		t.Fatalf("both travelers share a lane: lanes=%v offsets=%v", lanes, offs)
	}
}

func TestSatisfiedStationsEmitBounceEvents(t *testing.T) {
	var e Engine
	e.LoadCampaignLevel(0)
	for ei := 0; ei < e.EdgeCount; ei++ {
		for k := 0; k < e.Edges[ei].SolutionCount; k++ {
			e.CycleEdge(ei)
		}
	}
	before := e.BounceEvents
	for i := 0; i < 60*12; i++ {
		e.Step(1.0 / 60)
	}
	if e.BounceEvents <= before {
		t.Fatalf("expected bounce events from travelers at satisfied stations, got %d", e.BounceEvents-before)
	}
}
