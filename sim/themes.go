package sim

const (
	ThemeCount         = 2
	ThemePaletteColors = 8
)

// ThemePalette holds 8 sRGB [0..1] colors uploaded into SceneData.pal[8]
// and converted to linear space in raytrace.wgsl via toLinear().
// Adding future themes (Gift Factory, Neon Izakaya, Midnight Ramen, etc.)
// simply appends an entry here without touching game rules or shader layout.
type ThemePalette [ThemePaletteColors][4]float32

var ThemePalettes = [ThemeCount]ThemePalette{
	// Theme 0: Hinoki Kaiten (Signature Conveyor Sushi)
	{
		{0.82, 0.67, 0.47, 1.0}, // 0: Warm oiled hinoki counter wood
		{0.22, 0.14, 0.09, 1.0}, // 1: Smoked walnut border frame
		{0.96, 0.94, 0.89, 1.0}, // 2: Glazed ivory porcelain plate
		{0.92, 0.36, 0.22, 1.0}, // 3: Salmon-vermilion lacquer active ring
		{0.18, 0.76, 0.50, 1.0}, // 4: Matcha-jade satisfied ring & checkmark
		{0.20, 0.22, 0.26, 1.0}, // 5: Charcoal conveyor belt & steel slate
		{0.96, 0.76, 0.28, 1.0}, // 6: Warm brass gold selection & guide
		{0.92, 0.18, 0.22, 1.0}, // 7: Guardrail crimson warning pulse
	},
	// Theme 1: Gift Factory Blueprint (Seam proving future theme extensibility)
	{
		{0.88, 0.85, 0.78, 1.0}, // 0: Warm parchment grid tabletop
		{0.11, 0.20, 0.24, 1.0}, // 1: Deep midnight teal frame
		{0.97, 0.96, 0.92, 1.0}, // 2: Crisp cream workstation badge
		{0.82, 0.22, 0.20, 1.0}, // 3: Classic red belt accent
		{0.22, 0.64, 0.42, 1.0}, // 4: Pine green completed state
		{0.25, 0.28, 0.31, 1.0}, // 5: Slate conveyor rail
		{0.90, 0.68, 0.24, 1.0}, // 6: Starlight gold highlight
		{0.94, 0.16, 0.20, 1.0}, // 7: Crimson alert
	},
}
