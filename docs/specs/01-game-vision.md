# Spec 01 — Conveyor Sushi v1.0 Game Vision (100% Chill Edition)

- **Status**: `Locked (v1.0)`
- **Owner**: Patrick Domnick
- **Last Updated**: 2026-12-01

---

## 1. Core Philosophy: 100% Chill

**Conveyor Sushi** is a calm, tactile, hardware-raytraced *Hashiwokakero* (*Fließbänder*) puzzle for both **iPhone 16** and **PC desktop**:
- **Zero Pressure**: No leaderboards, no points, no timers, no move-count penalties, no star ratings.
- **Local Completion Checkmarks**: Campaign levels and Daily Maps record calm green checkmarks in `localStorage`.
- **Unlimited Undo & Reset**: Experiment freely with zero penalty.

---

## 2. Four Raytraced Themes (4 Worlds)

Every theme transforms the 3D raytraced environment, surface materials, tracks, props, and animated 3D travelers (linear-space PBR):

| ID | World Name | Theme | Surface & Track | Animated 3D Travelers |
| :-: | :--- | :--- | :--- | :--- |
| `0` | **Hinoki Kitchen** | **Wood + Sushi** | Oiled hinoki cypress counter, smoked walnut frame, slatted steel conveyor belts | Salmon nigiri, ruby tuna, golden tamago, emerald maki |
| `1` | **Koi Lagoon** | **Water + Fish** | Sparkling animated turquoise lagoon with caustics, stone pier frame, wooden canal walkways | Swimming 3D koi & goldfish with tail-sway motion |
| `2` | **Metro Loops** | **Roads + Cars** | Architectural city plaza, dark asphalt lanes with dashed road markings, concrete roundabouts | Miniature painted 3D cars & taxis with headlights/taillights |
| `3` | **Parcel Works** | **Factory + Packages** | Brushed industrial workshop deck, hazard-striped frame, steel roller conveyors | Kraft parcels & ribbon-wrapped gift boxes (honoring original *Fließbänder*) |

Players can also override the active visual theme anytime in **Settings** to play any campaign/daily/custom board in their favorite look.

---

## 3. Core Rules & 4 Special Mechanics

### Classic 5 Rules + Strict Guardrails
1. **Orthogonal Only** (no intermediate station blocking sightline).
2. **No Crossings** (except through a **Passthrough Overpass**!).
3. **Exact Capacity** (except **Limitless `∞`** nodes!).
4. **Up to Twin Tracks** (`0`, `1`, or `2` parallel tracks between visible stations).
5. **Single Connected Network** (all stations reachable in one unified network).

Strict guardrails block illegal crossings, over-capacity placements, and closed directional ports immediately with tactile recoil, crimson highlight pulse, and gentle audio feedback. Cycling an existing single track when upgrading to 2 would exceed capacity cleanly removes it (`1 → 0`).

### 4 Special Mechanics
1. **Limitless Nodes (`∞`)**:
   - Accept any number of tracks (`>= 1` to satisfy and join the network; no upper capacity cap).
   - Visual: Continuous golden-prismatic outer halo + crisp SDF `∞` symbol (glows matcha-jade once connected).
2. **Roadblocks**:
   - Impassable 3D obstacles placed on empty grid cells (themed: bonsai rock, lagoon reef boulder, traffic barrier, industrial cargo crate).
   - Tracks cannot pass through a Roadblock cell, severing orthogonal sightlines across it.
3. **Directional Nodes (Limited Ports)**:
   - Each station carries a 4-bit `AllowedDirMask` (`N=1, E=2, S=4, W=8`; standard stations allow all 4 = `15`).
   - Closed sides render solid dark armored bumper arcs on the station rim; open sides remain recessed for tracks.
   - Attempting to connect into a closed port triggers a directional guardrail bump.
4. **Passthrough Nodes (Overpass Crossing Bridges)**:
   - Elevated 3D bridge/arch placed on an empty grid cell.
   - Explicitly permits one horizontal track and one vertical track to **cross over/under each other at that cell** without merging their connected components.

---

## 4. Game Menu & Modes

Floating glassmorphic **4-Row Start Menu** rendered over the live raytraced 3D scene:
1. **Continue Campaign** (Primary Hero CTA): Next uncompleted level across **4 Tracks/Worlds × 10 Levels = 40 Levels** plus the handcrafted **Original 9×9 Classic** bonus card. Every Track follows the same intuitive 10-level curve:
   - **L1 (`4×4`, Plain Warmup)**: 4–5 stations, 0 loops, few connectors, no special mechanics.
   - **L2 (`5×5`, Signature Intro)**: Gently introduces that Track's signature mechanic (`Wood + Sushi → ∞ Limitless`, `Water + Fish → 🧱 Roadblocks`, `Roads + Cars → 🧭 Directional Ports`, `Factory + Packages → 🌉 Passthrough Overpass`).
   - **L3–L5 (`5×5` → `7×7`, Track Mastery)**: Scales board size, loops, and twin tracks up to the Track's solo-mechanic peak at L5.
   - **L6–L9 (`7×7` → `9×9`, Cross-Track Mix)**: Introduces mechanics from the other categories (`2` mechanics on L6–L7 → `3` mechanics on L8–L9).
   - **L10 (`10×10`, Max Finale)**: Maximum difficulty combining **all 4 special mechanics**.
   - **Bonus — Original 9×9 Classic**: The exact handcrafted 9×9, 23-station *Fließbänder* puzzle from the reference card, 1 tap away in the Campaign Worlds sheet.
2. **Map of the Day + Daily Archive**: Deterministic date-seeded (`YYYYMMDD`) daily puzzle with rotating theme & mechanics, plus a chill archive of completed past days.
3. **Random Studio + Custom Sandbox**:
   - *Random Studio*: Pick difficulty (`Chill 5×5`, `Cozy 7×7`, `Classic 9×9`, `Grand 10×10`), theme, and shareable seed.
   - *Custom Sandbox*: Pick exact grid size (`5×5`–`10×10`), theme, toggle any combination of the 4 Special Mechanics, and seed.
4. **Campaign Level Select + Settings / Rules**: Browse all 4 worlds with completion checkmarks, toggle Sound/Haptics/Theme Override, and view concise Rules + Controls guide.

---

## 5. Dual Mobile (iPhone 16) + PC Desktop Ergonomics

- **Mobile Touch**: Swipe/drag station → neighbor, tap station → tap neighbor, tap active track to cycle/remove, native iOS Taptic switch feedback.
- **PC Desktop**:
  - **Responsive Aspect-Aware Camera**: Zooms closer on landscape viewports so the 3D board fills ~76% of screen height.
  - **Hover Feedback**: Live hover glow on stations, tracks, and valid empty orthogonal corridors (`cursor: pointer`).
  - **Direct Corridor Click**: Left-click an empty orthogonal corridor between two visible stations to lay/cycle tracks immediately (alongside drag and click-to-click).
  - **Right-Click Remove**: Right-click any track or corridor to immediately decrement/clear it.
  - **Keyboard Shortcuts**: `Z` / `Ctrl+Z` / `Cmd+Z` (Undo), `R` (Reset), `Esc` (Deselect / Menu), `M` (Mute).
