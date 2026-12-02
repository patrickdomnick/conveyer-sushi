package sim

import (
	"testing"
	"time"
)

// verifyEngineMechanics proves, with the bounded solver, that every special mechanic on the
// loaded board is load-bearing (not decorative).
func verifyGenMechanics(t *testing.T, label string, res *genResult) {
	t.Helper()
	if solveHashi(res, noMods(), solverBudget*8) != solveYes {
		t.Fatalf("%s: puzzle not provably solvable", label)
	}
	for p := 0; p < res.propCnt; p++ {
		pr := res.props[p]
		if pr.Kind == PropPassthrough {
			m := noMods()
			m.skipProp = p
			if solveHashi(res, m, solverBudget*16) != solveNo {
				t.Fatalf("%s: overpass at (%d,%d) is not mandatory", label, pr.Col, pr.Row)
			}
		}
	}
	dirs := [4][3]int{{0, -1, DirN}, {1, 0, DirE}, {0, 1, DirS}, {-1, 0, DirW}}
	opp := [4]int{DirS, DirW, DirN, DirE}
	for i := 0; i < res.nodeCnt; i++ {
		if res.nodes[i].DirMask == DirAll {
			continue
		}
		faces := false
		for d := 0; d < 4; d++ {
			if (res.nodes[i].DirMask & dirs[d][2]) != 0 {
				continue
			}
			nb, sev := neighborInDir(res, i, dirs[d][0], dirs[d][1])
			if nb >= 0 && !sev && (res.nodes[nb].DirMask&opp[d]) != 0 {
				faces = true
			}
		}
		if !faces {
			t.Fatalf("%s: closed port on node %d faces no station", label, i)
		}
	}
	for p := 0; p < res.propCnt; p++ {
		pr := res.props[p]
		if pr.Kind != PropRoadblock {
			continue
		}
		l, r := roadblockNeighbors(res, pr.Col, pr.Row, true)
		u, d := roadblockNeighbors(res, pr.Col, pr.Row, false)
		hOK := l >= 0 && r >= 0 && (res.nodes[l].DirMask&DirE) != 0 && (res.nodes[r].DirMask&DirW) != 0
		vOK := u >= 0 && d >= 0 && (res.nodes[u].DirMask&DirS) != 0 && (res.nodes[d].DirMask&DirN) != 0
		if !hOK && !vOK {
			t.Fatalf("%s: roadblock at (%d,%d) does not sit between two stations with open facing ports", label, pr.Col, pr.Row)
		}
	}
}

func TestCampaignMechanicsAreLoadBearing(t *testing.T) {
	var worst time.Duration
	proven, total := 0, 0
	failed := 0
	for id := 0; id < len(CampaignLevels); id++ {
		spec := CampaignLevels[id]
		start := time.Now()
		res, ok := generatePuzzleChecked(spec.Cols, spec.Rows, spec.Seed, spec.MechMask, spec.Difficulty)
		el := time.Since(start)
		if el > 60*time.Millisecond {
			t.Logf("level %d took %v", id, el)
		}
		if el > worst {
			worst = el
		}
		if !ok {
			failed++
			t.Errorf("campaign %d (%dx%d mask=%d): generator fell back to unverified puzzle", id, spec.Cols, spec.Rows, spec.MechMask)
			continue
		}
		verifyGenMechanics(t, "campaign", &res)
		proven += res.rbProven + res.dirProven
		total += res.rbTotal + res.dirTotal
	}
	t.Logf("worst campaign generation: %v, fallbacks: %d, solver-proven roadblock/port instances %d/%d", worst, failed, proven, total)
}

// Boards >= 6x6 must ALWAYS be fully verified; tiny 4x4/5x5 custom boards that request several
// mechanics at once cannot physically host them all, so those may fall back (still solvable).
func TestCustomRandomDailyMechanicsAreLoadBearing(t *testing.T) {
	var worst time.Duration
	runs, fallbacks := 0, 0
	for _, size := range []int{4, 5, 6, 7, 8, 9, 10} {
		for mask := uint32(0); mask < 16; mask++ {
			for s := uint32(1); s <= 3; s++ {
				seed := s*7717 + mask*131 + uint32(size)*17
				diff := 0
				if size >= 5 {
					diff = size - 4
				}
				if diff > 5 {
					diff = 5
				}
				start := time.Now()
				res, ok := generatePuzzleChecked(size, size, seed, mask, diff)
				if el := time.Since(start); el > worst {
					worst = el
				}
				runs++
				if !ok {
					fallbacks++
					if size >= 6 {
						t.Errorf("size=%d mask=%d seed=%d fell back to an unverified puzzle", size, mask, seed)
					}
					continue
				}
				verifyGenMechanics(t, "custom", &res)
			}
		}
	}
	for day := uint32(0); day < 30; day++ {
		cols, rows, _, mask, seed := DailySpecForDate(20261201 + day)
		res, ok := generatePuzzleChecked(cols, rows, seed, mask, 3)
		runs++
		if !ok {
			fallbacks++
			continue
		}
		verifyGenMechanics(t, "daily", &res)
	}
	t.Logf("%d generations, %d unverified fallbacks, worst %v", runs, fallbacks, worst)
}
