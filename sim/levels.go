package sim

// NodeDef defines one sushi station (workstation) on the puzzle grid.
type NodeDef struct {
	Col    int
	Row    int
	Target int
}

// LevelDef defines a Hashiwokakero / Conveyor Sushi puzzle.
type LevelDef struct {
	ID    int
	Name  string
	Cols  int
	Rows  int
	Nodes []NodeDef
}

// BuiltinLevels holds built-in fallback puzzles mirroring public/levels.json.
// Level 0 is the exact 9x9, 23-node puzzle from the reference Fliessbänder card.
var BuiltinLevels = []LevelDef{
	{
		ID:   0,
		Name: "Kaiten Classic",
		Cols: 9,
		Rows: 9,
		Nodes: []NodeDef{
			// Row 0
			{Col: 0, Row: 0, Target: 2},
			{Col: 2, Row: 0, Target: 5},
			{Col: 6, Row: 0, Target: 2},
			// Row 1
			{Col: 0, Row: 1, Target: 3},
			{Col: 1, Row: 1, Target: 1},
			{Col: 4, Row: 1, Target: 1},
			{Col: 8, Row: 1, Target: 2},
			// Row 3
			{Col: 0, Row: 3, Target: 4},
			{Col: 2, Row: 3, Target: 6},
			{Col: 4, Row: 3, Target: 4},
			{Col: 6, Row: 3, Target: 3},
			{Col: 8, Row: 3, Target: 4},
			// Row 5
			{Col: 0, Row: 5, Target: 2},
			{Col: 2, Row: 5, Target: 3},
			{Col: 4, Row: 5, Target: 1},
			// Row 6
			{Col: 1, Row: 6, Target: 2},
			{Col: 6, Row: 6, Target: 2},
			// Row 7
			{Col: 2, Row: 7, Target: 1},
			{Col: 4, Row: 7, Target: 2},
			{Col: 7, Row: 7, Target: 2},
			{Col: 8, Row: 7, Target: 3},
			// Row 8
			{Col: 6, Row: 8, Target: 1},
			{Col: 8, Row: 8, Target: 2},
		},
	},
}
