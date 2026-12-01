# Spec 01 — Conveyor Sushi (*Kaiten-Zushi*) Game Vision & POC Design

- **Status**: `Locked (POC v0.1)`
- **Owner**: Patrick Domnick
- **Last Updated**: 2026-12-01

---

## 1. Core Fantasy & Aesthetic

**Conveyor Sushi** reimagines the classic *Hashiwokakero* ("Fließbänder" / Bridges) logic puzzle as a sunlit, tactile 3D **Kaiten-Zushi (conveyor belt sushi)** counter rendered in real-time WebGPU raytracing.

- **Signature Theme (`themeIndex = 0`: *Hinoki Kaiten*)**:
  - Warm oiled hinoki cypress counter with smoked walnut frame rails, recessed grid channels, glazed ivory ceramic sushi stations, brushed stainless-steel conveyor tracks with animated slatted belts, and glossy miniature 3D sushi plates (salmon nigiri, tuna maguro, golden tamago, emerald maki) gliding along connected belts.
  - **Future Theme Seam**: All palette colors live in `sim/themes.go` and upload via `SceneData.pal[8]` into `raytrace.wgsl` so additional themes (e.g., *Gift Factory*, *Neon Izakaya*, *Midnight Ramen*) plug in cleanly without changing rules or shaders.

---

## 2. Core Rules (5 Classic *Fließbänder* / Hashiwokakero Rules)

1. **Orthogonal Only**: Conveyor belts connect two stations strictly horizontally or vertically, with no intermediate station between them.
2. **No Crossings**: Conveyor belts may never cross one another.
3. **Exact Capacity**: Each station requires an exact total number of connected conveyor belts (`target ∈ 1..8`).
4. **Up to Twin Belts**: Between any two orthogonally visible stations, there may be `0`, `1` (single), or `2` (parallel twin) conveyor belts.
5. **Single Connected Network**: Every station in the restaurant must be reachable from every other station in one unified conveyor network.

### Strict Guardrails (Zero Illegal States)
- **Crossing Block**: Attempting to place a belt across an existing perpendicular belt is rejected immediately with a tactile recoil on the station, a crimson highlight pulse on the blocking belt, and a muted wood thud.
- **Capacity Block**: Attempting to add a belt when either endpoint has `0` remaining capacity is rejected immediately with a tactile recoil and crimson flash on the full station(s).
- **Effortless Removal on Cycle**: Cycling an existing `1`-belt edge attempts `1 → 2`; if upgrading to `2` would exceed either endpoint's capacity, it cleanly cycles `1 → 0` (removing the belt) instead of dead-ending the gesture.
- **Disconnected Kitchen Cue**: If all stations reach `0` remaining capacity while split into `> 1` disconnected components, a gentle non-spoiler notice prompts the player to unify the network and pulses the isolated sub-network(s).

---

## 3. Station Readability (Dashed Capacity Ring + Countdown)

Each 3D porcelain station communicates both total capacity and remaining demand at a glance:
- **Outer Segmented/Dashed Capacity Ring**: Divided into `target` equal curved segments around the plate rim (`1..8`). Connected belts light up segments in vibrant persimmon-vermilion (shifting to matcha-jade when fully satisfied); remaining needed belts appear as dark recessed dashes.
- **Center Countdown Numeral**: Crisp procedural SDF digit rendered directly on the raytraced ceramic face showing **remaining belts needed** (`target - connected`). When remaining reaches `0`, the digit transforms into a crisp matcha-jade checkmark emblem.

---

## 4. Hybrid Mobile Touch Controls (`9×9` on iPhone 16)

Because `9×9` boards include directly adjacent stations (e.g. `(0,0)–(0,1)`, `(7,7)–(8,7)`), three complementary gestures are supported:
1. **Drag / Swipe from Station**: Press a station and drag toward an orthogonal neighbor (live rubber-band belt preview snaps to the target neighbor); releasing cycles belts (`0 → 1 → 2 → 0`, respecting capacity guardrail).
2. **Tap Station → Tap Neighbor**: Tap a station to select it (soft brass rim glow + subtle geometric neighbor dots, zero solution spoiler), then tap any orthogonal neighbor to cycle belts.
3. **Tap Belt Segment**: Tap directly on any existing belt segment between two stations to cycle/remove it.

---

## 5. POC Level & Future Extension Seams

- **Level 0 — *Kaiten Classic* (`9×9`, 23 stations)**: Exact reproduction of the reference *Fließbänder* puzzle, loaded via data-driven `public/levels.json` (with identical fallback built into `sim/levels.go`).
- **Ultra-Minimal POC HUD**: Boots straight into the playable 9×9 board.
  - Top bar (respecting Dynamic Island safe area): Compact title + station counter (`satisfied / 23`) + move counter + audio mute button.
  - Bottom dock (respecting Home Indicator safe area): **Undo** and **Reset** pills.
  - Victory sheet: Displays clean run stats (Moves, Undos, Elapsed Time) over the live 3D sushi victory parade, with **Play Again**.
- **Future Library / Theme / Leaderboard Seams**:
  - `public/levels.json` defines a versioned catalog schema ready for chapters, packs, and procedural seeds.
  - `sim.Engine` tracks deterministic run telemetry (`Moves`, `Undos`, `Removals`, `ElapsedSec`, `CleanSolve`) ready for Cloudflare Worker / D1 leaderboards.
