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

func TestReferencePuzzleSolutionAndRules(t *testing.T) {
	var e Engine
	e.Reset()

	if e.GridCols != 9 || e.GridRows != 9 || e.NodeCount != 23 {
		t.Fatalf("expected 9x9 with 23 nodes, got %dx%d with %d nodes", e.GridCols, e.GridRows, e.NodeCount)
	}

	// Exact 22 edges (29 belt segments) from the reference Fliessbänder solution photo
	type solEdge struct {
		c0, r0, c1, r1, count int
	}
	solution := []solEdge{
		{0, 0, 2, 0, 1},
		{2, 0, 6, 0, 2},
		{0, 0, 0, 1, 1},
		{0, 1, 0, 3, 2},
		{1, 1, 1, 6, 1},
		{2, 0, 2, 3, 2},
		{4, 1, 4, 3, 1},
		{8, 1, 8, 3, 2},
		{0, 3, 0, 5, 2},
		{2, 3, 4, 3, 2},
		{4, 3, 6, 3, 1},
		{6, 3, 8, 3, 1},
		{2, 3, 2, 5, 2},
		{2, 5, 4, 5, 1},
		{1, 6, 6, 6, 1},
		{6, 3, 6, 6, 1},
		{8, 3, 8, 7, 1},
		{2, 7, 4, 7, 1},
		{4, 7, 7, 7, 1},
		{7, 7, 8, 7, 1},
		{8, 7, 8, 8, 1},
		{6, 8, 8, 8, 1},
	}

	for _, s := range solution {
		a := nodeAt(t, &e, s.c0, s.r0)
		b := nodeAt(t, &e, s.c1, s.r1)
		for k := 0; k < s.count; k++ {
			if !e.CycleEdgeByNodes(a, b) {
				t.Fatalf("failed placing belt %d/%d between (%d,%d)-(%d,%d), alert=%d", k+1, s.count, s.c0, s.r0, s.c1, s.r1, e.AlertKind)
			}
		}
	}

	if e.Phase != PhaseComplete {
		t.Fatalf("expected PhaseComplete, got %d (satisfied=%d/%d, components=%d)", e.Phase, e.SatisfiedCount, e.NodeCount, e.ComponentCount)
	}
	if e.SatisfiedCount != 23 || e.ComponentCount != 1 || e.ActiveBelts != 29 {
		t.Fatalf("unexpected win metrics: sat=%d comp=%d belts=%d", e.SatisfiedCount, e.ComponentCount, e.ActiveBelts)
	}
}

func TestStrictGuardrailsCrossingAndCapacity(t *testing.T) {
	var e Engine
	e.Reset()

	// Lay vertical belt (1,1)-(1,6)
	n11 := nodeAt(t, &e, 1, 1)
	n16 := nodeAt(t, &e, 1, 6)
	if !e.CycleEdgeByNodes(n11, n16) {
		t.Fatal("expected (1,1)-(1,6) belt to succeed")
	}

	// Attempt crossing horizontal belt (0,3)-(2,3) -> must be blocked!
	n03 := nodeAt(t, &e, 0, 3)
	n23 := nodeAt(t, &e, 2, 3)
	if e.CycleEdgeByNodes(n03, n23) {
		t.Fatal("expected crossing belt (0,3)-(2,3) across (1,1)-(1,6) to be blocked")
	}
	if e.AlertKind != AlertCrossing {
		t.Fatalf("expected AlertCrossing (%d), got %d", AlertCrossing, e.AlertKind)
	}

	// Capacity guardrail: (1,1) has target=1 and is now full.
	// Attempting (0,1)-(1,1) must be blocked!
	n01 := nodeAt(t, &e, 0, 1)
	if e.CycleEdgeByNodes(n01, n11) {
		t.Fatal("expected over-capacity belt (0,1)-(1,1) to be blocked")
	}
	if e.AlertKind != AlertCapacity {
		t.Fatalf("expected AlertCapacity (%d), got %d", AlertCapacity, e.AlertKind)
	}

	// Effortless removal on cycle: cycling (1,1)-(1,6) when (1,1) is full must cleanly cycle 1 -> 0!
	if !e.CycleEdgeByNodes(n11, n16) {
		t.Fatal("expected cycling existing belt on full node to cleanly remove (1->0)")
	}
	if e.ActiveBelts != 0 {
		t.Fatalf("expected 0 active belts after 1->0 cycle, got %d", e.ActiveBelts)
	}

	// Undo must restore the removed belt
	if !e.Undo() || e.ActiveBelts != 1 {
		t.Fatalf("expected Undo to restore belt, activeBelts=%d", e.ActiveBelts)
	}
}

func TestZeroAllocStep(t *testing.T) {
	var e Engine
	e.Reset()
	n00 := nodeAt(t, &e, 0, 0)
	n20 := nodeAt(t, &e, 2, 0)
	e.CycleEdgeByNodes(n00, n20)

	allocs := testing.AllocsPerRun(100, func() {
		e.Step(1.0 / 60.0)
	})
	if allocs > 0 {
		t.Fatalf("Step hot path allocated %.2f times per call; must be 0", allocs)
	}
}
