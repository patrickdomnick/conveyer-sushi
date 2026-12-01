# Spec 02 — Autonomous AI E2E Verification & Playtest Contract (v1.0)

- **Status**: `Locked`
- **Last Updated**: 2026-12-01

---

## 1. Browser Execution Profile

Playwright runs **Chromium** (`channel: "chromium"`) emulating **iPhone 16** (`393×852 @3x`, `hasTouch: true`, `isMobile: true`) on `http://localhost:4173` with SwiftShader Vulkan WebGPU flags (`--enable-unsafe-webgpu --use-gl=angle --use-angle=swiftshader --enable-unsafe-swiftshader --enable-features=Vulkan --use-vulkan=swiftshader --ignore-gpu-blocklist`).

---

## 2. Required Test Bridge (`window.__GAME_TEST__`)

Exposes:
- `ready(): Promise<void>`
- `getState()` — returns:
  - `levelId`, `levelName`, `gridCols`, `gridRows`, `themeIndex`, `themeName`
  - `phase` (`'playing' | 'complete'`), `moves`, `undos`, `removals`, `undoDepth`, `elapsedSec`, `frameCount`
  - `satisfiedCount`, `totalNodes`, `activeBelts`, `componentCount`, `selectedNodeIdx`, `alertKind`
  - `nodes[]` (index, col, row, target, connected, remaining, satisfied, worldX, worldZ, screenX, screenY)
  - `edges[]` (index, a, b, count, orientation, midScreenX, midScreenY)
  - `audio` (`notesScheduled`, `muted`)
  - `renderer` (`backend`, `width`, `height`, `dpr`, `renderedFrames`, `validationErrors`, `isIdleThrottled`)
- `stepTicks(ticks: number): Promise<void>`
- `cycleEdge(nodeA: number, nodeB: number): boolean`
- `tapNode(nodeIdx: number): boolean`
- `undo(): boolean`
- `reset(): void`

---

## 3. Mandatory E2E Verification Gates

1. **Direct-to-Board Boot & Visual Quality Audit**:
   - Boots directly onto playable `9×9` Level 0 (*Kaiten Classic*, 23 stations) with 0 console/page/HTTP/WebGPU validation errors.
   - Captures `test-results/poc-initial.png`.
   - Automated canvas pixel audit verifies rich luminance contrast and warm chromatic saturation (catching washed-out double-gamma or blank renders).
2. **Hybrid Controls & Strict Guardrails**:
   - Verifies drag/swipe gesture between two stations lays 1 belt, upgrades to 2, and removes on 3rd cycle.
   - Verifies tap-to-tap (including directly adjacent nodes) lays belts cleanly.
   - Verifies **Crossing Guardrail**: attempting to cross an active perpendicular belt is rejected (`alertKind === 'crossing'`), keeping board valid.
   - Verifies **Capacity Guardrail**: attempting to connect to a full station is rejected (`alertKind === 'capacity'`).
   - Verifies **Undo** and **Reset** restore exact prior/initial state.
3. **Autonomous Full Puzzle Solve & Victory Parade**:
   - Solves the complete 9×9, 23-station puzzle via real pointer gestures until `phase === 'complete'`, `satisfiedCount === 23`, `componentCount === 1`, and victory overlay appears.
   - Captures `test-results/poc-midgame.png` and `test-results/poc-victory.png` for visual inspection.
4. **PWA & Mobile Shell Hygiene**:
   - Manifest & Apple mobile web app meta tags present, zero viewport overflow (`scrollWidth <= innerWidth`, `scrollHeight <= innerHeight`), zero runtime errors.
