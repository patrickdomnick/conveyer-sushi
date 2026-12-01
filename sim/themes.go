package sim

const (
	ThemeCount         = 4
	ThemePaletteColors = 8
)

const (
	ThemeWoodSushi = 0
	ThemeWaterFish = 1
	ThemeRoadsCars = 2
	ThemeFactory   = 3
)

// ThemePalette holds 8 sRGB [0..1] colors uploaded into SceneData.pal[8]
// and converted to linear space in raytrace.wgsl via toLinear().
type ThemePalette [ThemePaletteColors][4]float32

var ThemePalettes = [ThemeCount]ThemePalette{
	// Theme 0: Hinoki Wood + Sushi (Kaiten-Zushi)
	{
		{0.82, 0.67, 0.47, 1.0}, // 0: Warm oiled hinoki counter wood
		{0.22, 0.14, 0.09, 1.0}, // 1: Smoked walnut border frame
		{0.96, 0.94, 0.89, 1.0}, // 2: Glazed ivory porcelain plate
		{0.92, 0.36, 0.22, 1.0}, // 3: Salmon-vermilion active ring
		{0.18, 0.76, 0.50, 1.0}, // 4: Matcha-jade satisfied ring
		{0.20, 0.22, 0.26, 1.0}, // 5: Charcoal conveyor belt base
		{0.96, 0.76, 0.28, 1.0}, // 6: Warm brass gold highlight / infinity
		{0.92, 0.18, 0.22, 1.0}, // 7: Guardrail crimson alert
	},
	// Theme 1: Water + Fish (Koi Lagoon)
	{
		{0.14, 0.56, 0.68, 1.0}, // 0: Sparkling turquoise lagoon water
		{0.10, 0.20, 0.27, 1.0}, // 1: Deep slate harbor stone border
		{0.91, 0.90, 0.85, 1.0}, // 2: Pale river-stone stepping island
		{0.96, 0.46, 0.20, 1.0}, // 3: Koi tangerine active ring
		{0.16, 0.80, 0.58, 1.0}, // 4: Seafoam emerald satisfied ring
		{0.10, 0.34, 0.46, 1.0}, // 5: Deep canal waterway lane
		{0.98, 0.82, 0.34, 1.0}, // 6: Sunlit ripple gold / infinity
		{0.94, 0.22, 0.28, 1.0}, // 7: Guardrail coral-crimson alert
	},
	// Theme 2: Roads + Cars (Metro Loops)
	{
		{0.44, 0.48, 0.52, 1.0}, // 0: Architectural city plaza concrete
		{0.14, 0.16, 0.20, 1.0}, // 1: Dark graphite city curb frame
		{0.92, 0.93, 0.94, 1.0}, // 2: Crisp concrete roundabout hub
		{0.96, 0.62, 0.14, 1.0}, // 3: Signal amber active ring
		{0.20, 0.80, 0.48, 1.0}, // 4: Green-light satisfied ring
		{0.17, 0.19, 0.23, 1.0}, // 5: Matte charcoal asphalt road
		{0.98, 0.84, 0.24, 1.0}, // 6: Taxi yellow / gold highlight
		{0.94, 0.20, 0.24, 1.0}, // 7: Brake-light crimson alert
	},
	// Theme 3: Factory + Packages (Parcel Works)
	{
		{0.58, 0.56, 0.51, 1.0}, // 0: Brushed industrial steel-stone workshop floor
		{0.18, 0.21, 0.24, 1.0}, // 1: Dark forged-iron factory frame
		{0.94, 0.92, 0.86, 1.0}, // 2: Industrial steel-white turntable hub
		{0.90, 0.34, 0.18, 1.0}, // 3: Safety persimmon active ring
		{0.22, 0.78, 0.46, 1.0}, // 4: Workshop green satisfied ring
		{0.23, 0.25, 0.28, 1.0}, // 5: Heavy ribbed factory conveyor belt
		{0.95, 0.75, 0.22, 1.0}, // 6: Hazard amber-gold highlight
		{0.94, 0.18, 0.22, 1.0}, // 7: Emergency stop crimson alert
	},
}
