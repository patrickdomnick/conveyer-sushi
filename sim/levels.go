package sim

const (
	NumWorlds       = 4
	LevelsPerWorld  = 10
	TotalCampaign   = NumWorlds * LevelsPerWorld // 40 levels
)

// Special mechanic bitmask flags used by campaign, daily, random, and custom levels.
const (
	MechNone        uint32 = 0
	MechLimitless   uint32 = 1 << 0 // ∞ wildcard capacity nodes
	MechRoadblock   uint32 = 1 << 1 // Impassable grid obstacle cells
	MechDirectional uint32 = 1 << 2 // Limited N/E/S/W docking ports on stations
	MechPassthrough uint32 = 1 << 3 // Overpass crossing bridge cells
	MechAll         uint32 = MechLimitless | MechRoadblock | MechDirectional | MechPassthrough
)

// Directional port bitmask for stations (all 4 open = 15).
const (
	DirN   = 1 << 0
	DirE   = 1 << 1
	DirS   = 1 << 2
	DirW   = 1 << 3
	DirAll = DirN | DirE | DirS | DirW
)

// Prop kinds on non-station grid cells.
const (
	PropNone        = 0
	PropRoadblock   = 1
	PropPassthrough = 2
)

// NodeDef defines one station on the puzzle grid.
type NodeDef struct {
	Col       int
	Row       int
	Target    int  // 1..8 (ignored if Limitless)
	Limitless bool // ∞ node: satisfied when Connected >= 1, no upper cap
	DirMask   int  // 4-bit N/E/S/W allowed ports (0 defaults to DirAll)
}

// PropDef defines a non-station cell feature (Roadblock or Passthrough Overpass).
type PropDef struct {
	Col  int
	Row  int
	Kind int // PropRoadblock or PropPassthrough
}

// SolEdgeDef stores a verified solution edge for autonomous testing & verification.
type SolEdgeDef struct {
	C0, R0 int
	C1, R1 int
	Count  int
}

// CampaignSpec describes one level in the 4-world, 40-level chill campaign.
type CampaignSpec struct {
	ID         int
	World      int
	Theme      int
	Cols       int
	Rows       int
	Seed       uint32
	MechMask   uint32
	Density    int // 0=chill, 1=cozy, 2=classic, 3=grand
	Handcrafted bool
}

// CampaignLevels defines 4 worlds x 10 levels = 40 levels scaling 5x5 -> 10x10.
// World 0: Hinoki Kitchen (Wood + Sushi) — Classic warmup -> Limitless (∞) -> Iconic 9x9 Kaiten Classic
// World 1: Koi Lagoon (Water + Fish) — Introduces Roadblocks + combines Limitless
// World 2: Metro Loops (Roads + Cars) — Introduces Directional Ports + combines Roadblocks
// World 3: Parcel Works (Factory + Packages) — Introduces Passthrough Overpasses + 10x10 multi-mechanic finale
var CampaignLevels = [TotalCampaign]CampaignSpec{
	// --- World 0: Hinoki Kitchen (Wood + Sushi) ---
	{ID: 0, World: 0, Theme: ThemeWoodSushi, Cols: 5, Rows: 5, Seed: 10101, MechMask: MechNone, Density: 0},
	{ID: 1, World: 0, Theme: ThemeWoodSushi, Cols: 5, Rows: 5, Seed: 10207, MechMask: MechNone, Density: 0},
	{ID: 2, World: 0, Theme: ThemeWoodSushi, Cols: 6, Rows: 6, Seed: 10313, MechMask: MechNone, Density: 1},
	{ID: 3, World: 0, Theme: ThemeWoodSushi, Cols: 6, Rows: 6, Seed: 10429, MechMask: MechNone, Density: 1},
	{ID: 4, World: 0, Theme: ThemeWoodSushi, Cols: 6, Rows: 6, Seed: 10531, MechMask: MechLimitless, Density: 1}, // Intro: Limitless ∞
	{ID: 5, World: 0, Theme: ThemeWoodSushi, Cols: 7, Rows: 7, Seed: 10639, MechMask: MechLimitless, Density: 1},
	{ID: 6, World: 0, Theme: ThemeWoodSushi, Cols: 7, Rows: 7, Seed: 10753, MechMask: MechNone, Density: 2},
	{ID: 7, World: 0, Theme: ThemeWoodSushi, Cols: 8, Rows: 8, Seed: 10867, MechMask: MechLimitless, Density: 2},
	{ID: 8, World: 0, Theme: ThemeWoodSushi, Cols: 8, Rows: 8, Seed: 10979, MechMask: MechNone, Density: 2},
	{ID: 9, World: 0, Theme: ThemeWoodSushi, Cols: 9, Rows: 9, Seed: 10000, MechMask: MechNone, Density: 2, Handcrafted: true}, // Reference 9x9 Kaiten Classic

	// --- World 1: Koi Lagoon (Water + Fish) ---
	{ID: 10, World: 1, Theme: ThemeWaterFish, Cols: 6, Rows: 6, Seed: 20113, MechMask: MechRoadblock, Density: 1}, // Intro: Roadblocks
	{ID: 11, World: 1, Theme: ThemeWaterFish, Cols: 6, Rows: 6, Seed: 20231, MechMask: MechRoadblock, Density: 1},
	{ID: 12, World: 1, Theme: ThemeWaterFish, Cols: 7, Rows: 7, Seed: 20347, MechMask: MechRoadblock, Density: 1},
	{ID: 13, World: 1, Theme: ThemeWaterFish, Cols: 7, Rows: 7, Seed: 20477, MechMask: MechRoadblock | MechLimitless, Density: 2},
	{ID: 14, World: 1, Theme: ThemeWaterFish, Cols: 7, Rows: 7, Seed: 20593, MechMask: MechRoadblock, Density: 2},
	{ID: 15, World: 1, Theme: ThemeWaterFish, Cols: 8, Rows: 8, Seed: 20707, MechMask: MechRoadblock | MechLimitless, Density: 2},
	{ID: 16, World: 1, Theme: ThemeWaterFish, Cols: 8, Rows: 8, Seed: 20809, MechMask: MechRoadblock, Density: 2},
	{ID: 17, World: 1, Theme: ThemeWaterFish, Cols: 8, Rows: 8, Seed: 20929, MechMask: MechRoadblock | MechLimitless, Density: 2},
	{ID: 18, World: 1, Theme: ThemeWaterFish, Cols: 9, Rows: 9, Seed: 21059, MechMask: MechRoadblock, Density: 2},
	{ID: 19, World: 1, Theme: ThemeWaterFish, Cols: 9, Rows: 9, Seed: 21179, MechMask: MechRoadblock | MechLimitless, Density: 3},

	// --- World 2: Metro Loops (Roads + Cars) ---
	{ID: 20, World: 2, Theme: ThemeRoadsCars, Cols: 6, Rows: 6, Seed: 30103, MechMask: MechDirectional, Density: 1}, // Intro: Directional Ports
	{ID: 21, World: 2, Theme: ThemeRoadsCars, Cols: 6, Rows: 6, Seed: 30223, MechMask: MechDirectional, Density: 1},
	{ID: 22, World: 2, Theme: ThemeRoadsCars, Cols: 7, Rows: 7, Seed: 30341, MechMask: MechDirectional, Density: 1},
	{ID: 23, World: 2, Theme: ThemeRoadsCars, Cols: 7, Rows: 7, Seed: 30467, MechMask: MechDirectional | MechRoadblock, Density: 2},
	{ID: 24, World: 2, Theme: ThemeRoadsCars, Cols: 7, Rows: 7, Seed: 30577, MechMask: MechDirectional | MechLimitless, Density: 2},
	{ID: 25, World: 2, Theme: ThemeRoadsCars, Cols: 8, Rows: 8, Seed: 30689, MechMask: MechDirectional | MechRoadblock, Density: 2},
	{ID: 26, World: 2, Theme: ThemeRoadsCars, Cols: 8, Rows: 8, Seed: 30799, MechMask: MechDirectional, Density: 2},
	{ID: 27, World: 2, Theme: ThemeRoadsCars, Cols: 8, Rows: 8, Seed: 30911, MechMask: MechDirectional | MechRoadblock | MechLimitless, Density: 2},
	{ID: 28, World: 2, Theme: ThemeRoadsCars, Cols: 9, Rows: 9, Seed: 31033, MechMask: MechDirectional | MechRoadblock, Density: 2},
	{ID: 29, World: 2, Theme: ThemeRoadsCars, Cols: 9, Rows: 9, Seed: 31151, MechMask: MechDirectional | MechRoadblock | MechLimitless, Density: 3},

	// --- World 3: Parcel Works (Factory + Packages) ---
	{ID: 30, World: 3, Theme: ThemeFactory, Cols: 6, Rows: 6, Seed: 40111, MechMask: MechPassthrough, Density: 1}, // Intro: Passthrough Overpasses
	{ID: 31, World: 3, Theme: ThemeFactory, Cols: 7, Rows: 7, Seed: 40237, MechMask: MechPassthrough, Density: 1},
	{ID: 32, World: 3, Theme: ThemeFactory, Cols: 7, Rows: 7, Seed: 40351, MechMask: MechPassthrough | MechRoadblock, Density: 2},
	{ID: 33, World: 3, Theme: ThemeFactory, Cols: 8, Rows: 8, Seed: 40471, MechMask: MechPassthrough | MechLimitless, Density: 2},
	{ID: 34, World: 3, Theme: ThemeFactory, Cols: 8, Rows: 8, Seed: 40591, MechMask: MechPassthrough | MechDirectional, Density: 2},
	{ID: 35, World: 3, Theme: ThemeFactory, Cols: 9, Rows: 9, Seed: 40709, MechMask: MechPassthrough | MechRoadblock, Density: 2},
	{ID: 36, World: 3, Theme: ThemeFactory, Cols: 9, Rows: 9, Seed: 40823, MechMask: MechAll, Density: 2},
	{ID: 37, World: 3, Theme: ThemeFactory, Cols: 10, Rows: 10, Seed: 40939, MechMask: MechPassthrough | MechRoadblock, Density: 3},
	{ID: 38, World: 3, Theme: ThemeFactory, Cols: 10, Rows: 10, Seed: 41051, MechMask: MechPassthrough | MechDirectional | MechLimitless, Density: 3},
	{ID: 39, World: 3, Theme: ThemeFactory, Cols: 10, Rows: 10, Seed: 41177, MechMask: MechAll, Density: 3},
}

// ReferenceKaitenClassicNodes is the exact 9x9, 23-node reference Fliessbänder puzzle.
var ReferenceKaitenClassicNodes = []NodeDef{
	{Col: 0, Row: 0, Target: 2, DirMask: DirAll},
	{Col: 2, Row: 0, Target: 5, DirMask: DirAll},
	{Col: 6, Row: 0, Target: 2, DirMask: DirAll},
	{Col: 0, Row: 1, Target: 3, DirMask: DirAll},
	{Col: 1, Row: 1, Target: 1, DirMask: DirAll},
	{Col: 4, Row: 1, Target: 1, DirMask: DirAll},
	{Col: 8, Row: 1, Target: 2, DirMask: DirAll},
	{Col: 0, Row: 3, Target: 4, DirMask: DirAll},
	{Col: 2, Row: 3, Target: 6, DirMask: DirAll},
	{Col: 4, Row: 3, Target: 4, DirMask: DirAll},
	{Col: 6, Row: 3, Target: 3, DirMask: DirAll},
	{Col: 8, Row: 3, Target: 4, DirMask: DirAll},
	{Col: 0, Row: 5, Target: 2, DirMask: DirAll},
	{Col: 2, Row: 5, Target: 3, DirMask: DirAll},
	{Col: 4, Row: 5, Target: 1, DirMask: DirAll},
	{Col: 1, Row: 6, Target: 2, DirMask: DirAll},
	{Col: 6, Row: 6, Target: 2, DirMask: DirAll},
	{Col: 2, Row: 7, Target: 1, DirMask: DirAll},
	{Col: 4, Row: 7, Target: 2, DirMask: DirAll},
	{Col: 7, Row: 7, Target: 2, DirMask: DirAll},
	{Col: 8, Row: 7, Target: 3, DirMask: DirAll},
	{Col: 6, Row: 8, Target: 1, DirMask: DirAll},
	{Col: 8, Row: 8, Target: 2, DirMask: DirAll},
}

var ReferenceKaitenClassicSolution = []SolEdgeDef{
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
