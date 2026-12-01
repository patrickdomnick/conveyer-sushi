# Spec 02 — Autonomous AI E2E Verification & Playtest Contract (v2.0)

- **Status**: `Locked`
- **Last Updated**: 2026-12-01

---

## 1. Browser Execution Profiles

Playwright runs headless **Chromium** (`channel: "chromium"`) with SwiftShader Vulkan WebGPU flags across **2 projects**:
1. **iPhone 16 Portrait** (`393×852 @3x`, `hasTouch: true`, `isMobile: true`)
2. **PC Desktop Landscape** (`1280×800 @1x`, mouse + keyboard)

---

## 2. Required Test Bridge (`window.__GAME_TEST__`)

Exposes:
- `ready(): Promise<void>`
- `getState()` — returns:
  - `screen` (`'menu' | 'playing'`), `mode` (`'campaign' | 'daily' | 'random' | 'custom'`)
  - `levelId`, `levelName`, `worldIndex`, `seed`, `gridCols`, `gridRows`, `themeIndex`, `themeName`
  - `phase` (`'playing' | 'complete'`), `undoDepth`, `frameCount`
  - `satisfiedCount`, `totalNodes`, `activeBelts`, `componentCount`, `selectedNodeIdx`, `hoveredNodeIdx`, `hoveredEdgeIdx`, `alertKind`
  - `nodes[]` (index, col, row, target, limitless, dirMask, connected, remaining, satisfied, screenX, screenY)
  - `edges[]` (index, a, b, count, orientation, midScreenX, midScreenY)
  - `props[]` (index, col, row, kind: `'roadblock' | 'passthrough'`, screenX, screenY)
  - `solutionEdges[]` (edge indices & counts for autonomous verification of generated levels)
  - `progress` (`completedCampaignIds`, `completedDailyKeys`)
  - `audio`, `renderer`
- `stepTicks(ticks: number): Promise<void>`
- `openMenu()`, `loadCampaign(idx)`, `loadDaily(dateKey?)`, `loadRandom(seed, diff, theme)`, `loadCustom(opts)`, `setTheme(idx)`
- `cycleEdge(nodeA, nodeB)`, `tapNode(idx)`, `undo()`, `reset()`

---

## 3. Mandatory E2E Verification Gates

1. **Start Menu & Navigation**:
   - Boots onto live 3D raytraced Start Menu (`screen === 'menu'`), captures `test-results/v1-menu.png`.
   - Opens Campaign Level Select (4 worlds × 10 levels = 40 levels).
2. **4 Visual Themes & Pixel Audits**:
   - Renders and captures all 4 themes (`v1-theme-sushi.png`, `v1-theme-water.png`, `v1-theme-roads.png`, `v1-theme-factory.png`), verifying 0 WebGPU validation errors and rich luminance contrast & chromatic saturation on every theme.
3. **Modes & 4 Special Mechanics**:
   - Loads **Map of the Day**, **Random Studio**, and **Custom Sandbox** with all 4 special mechanics enabled.
   - Verifies **Limitless (`∞`)** satisfaction & uncapped cycling, **Roadblock** sightline obstruction, **Directional** closed-port rejection, and **Passthrough Overpass** legal crossing without merging components.
4. **Chill Victory & Persistence**:
   - Autonomously solves Campaign Level 0 (`5×5`) and verifies calm Victory sheet (no points/timers/leaderboard) + persistent completion checkmark across `page.reload()`.
5. **PC Desktop Ergonomics (`1280×800`)**:
   - Verifies aspect-aware zoomed board framing (`v1-desktop.png`), mouse hover state, direct corridor left-click placement, right-click removal, and `Z` Undo keyboard shortcut.
6. **Zero Errors & PWA Hygiene**:
   - Zero console errors, zero page errors, zero WebGPU validation errors, zero HTTP >= 400 responses, zero viewport overflow.
