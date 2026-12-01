# AGENTS.md — Agentic Workflow & Project Rules

This repository builds **Conveyor Sushi**, a **100% chill** (no points, no timers, no leaderboards), single-screen, hardware-accelerated raytraced Hashiwokakero puzzle targeting **iPhone 16 (Safari 26+ standalone PWA)** and **PC desktop browsers**, powered by **TinyGo WebAssembly** and **WebGPU (WGSL)**.

Every agent operating in this repo MUST follow these rules.

---

## 1. Non-Negotiable Architecture & Platform Constraints

- **Target Devices & Browsers**:
  - **Primary Mobile**: iPhone 16 (`393×852` CSS px, `3×` DPR, portrait single-screen, Dynamic Island top safe area, Home Indicator bottom safe area) running **iOS Safari 26+** as an **installable standalone PWA** (`Add to Home Screen`).
  - **Desktop PC**: Responsive landscape camera zoom (`src/camera.ts` ↔ `src/renderer/raytrace.wgsl`), live mouse hover glow/cursor, click-on-corridor placement, right-click instant remove, and keyboard shortcuts (`Z`/`Ctrl+Z`, `R`, `Esc`, `M`).
- **No Scrolling / No Browser Chrome Bleed**: Single-screen full-bleed viewport (`100dvh`, `viewport-fit=cover`, `touch-action: none`, `overscroll-behavior: none`, `user-select: none`). All interactive HUD elements must respect `env(safe-area-inset-*)`.
- **100% Chill Philosophy**: No leaderboards, no points, no scores, no countdown timers, no star pressure. Only calm local completion checkmarks (`localStorage`) for Campaign & Map of the Day.
- **Compute / Render Split**:
  - **`sim/` (TinyGo → WebAssembly)**: Owns deterministic game simulation, Hashiwokakero rules & strict guardrails, 4 special mechanics (*Limitless `∞`*, *Roadblocks*, *Directional Ports*, *Passthrough Overpasses*), deterministic seeded generator & verifier (40-level Campaign, Map of the Day, Random Studio, Custom Sandbox), undo history, animated 3D traveler motion, and scene data packed into a flat `float32` linear-memory buffer (`1920` floats). Must compile with `tinygo` (`-target=wasip1 -buildmode=c-shared`) and stay zero-allocation in the per-frame `Step` hot path.
  - **`src/renderer/` (WebGPU + WGSL)**: Owns real-time hardware-accelerated raytracing on the GPU across 4 rich themes (*Wood + Sushi*, *Water + Fish*, *Roads + Cars*, *Factory + Packages*).
  - **`src/` (TypeScript + Vite + `pnpm`)**: Thin shell for WASM loading, WebGPU device lifecycle, touch & PC pointer/keyboard input, 4-row Start Menu & modal sheets, procedural Web Audio + iOS Taptic Engine switch, PWA registration, and the E2E test bridge. Never duplicate game rules in TypeScript.
- **Package Manager**: Always use `pnpm` (never `npm` or `yarn`).

---

## 2. Spec-Driven Iterative Workflow

1. **Read specs before coding**:
   - Locked constraints: `docs/specs/00-platform-and-tech.md`
   - Living game vision: `docs/specs/01-game-vision.md`
   - Verification contract: `docs/specs/02-verification-and-playtest.md`
2. **Update specs before (or alongside) code**.
3. **Keep slices vertical and testable**.

---

## 3. Mandatory Verification Gate (Definition of Done)

Never claim a change works without running:

```bash
pnpm verify
```

`pnpm verify` MUST pass in fail-fast order:
1. **Fail-Fast Contract & Pitfall Guard (`< 100ms`)**: `pnpm check:contracts` (`scripts/check-contracts.mjs`)
   - Enforces exact `1920`-float ABI parity across `sim/engine.go`, `src/main.ts` (`SCENE_BUFFER_BYTES`), and `src/renderer/raytrace.wgsl` (`SceneData`).
   - Blocks WGSL reserved keywords (`meta`, `ref`, `self`, `target`, `type`, etc.), double-gamma shader regressions (requires `toLinear`), and non-relative PWA paths.
2. **Go simulation & generator unit tests**: `pnpm test:go` (`cd sim && go test -v ./...`)
3. **TinyGo WASM build**: `pnpm build:wasm` (`public/game.wasm` `< 250 KB`)
4. **TypeScript typecheck & Vite production build**: `pnpm typecheck && vite build`
5. **Autonomous Headless Browser E2E & WebGPU Playtest**: `pnpm test:e2e`
   - Runs both **iPhone 16 portrait** (`393×852 @3x`) and **PC desktop landscape** (`1280×800`) projects in headless Chromium with SwiftShader WebGPU.
   - Asserts zero console/page/HTTP/WebGPU validation errors, canvas luminance & saturation pixel audits across all 4 themes, menu/campaign/daily/random/custom flows, all 4 special mechanics, PC hover/corridor-click/right-click/keyboard shortcuts, and full puzzle completion.
   - Captures verification screenshots under `test-results/` — **always inspect captured screenshots visually** before declaring a visual change done.

### Learned Pitfalls & Early-Catch Engineering Rules
- **Linear-Space PBR Color (No Double-Gamma Washout)**: Convert all sRGB palette/theme colors via `toLinear(c) = c * c` before lighting and encode once on output (`sqrt`).
- **No WGSL Reserved Identifiers**: Never use `meta`, `ref`, `self`, `target`, `type`, `using`, etc.
- **GPU Backpressure**: Serialize `rAF` renders with `frameInFlight` + `renderer.flush()` and pace continuous software-adapter background animation so SwiftShader never starves input or Playwright.
- **Always Bump Service Worker Cache on Releases**: Increment `CACHE_NAME` in `public/sw.js` (`conveyor-sushi-vN`) before pushing a release to `origin/main`.

---

## 4. Git, Release Cycle & Dependabot

- **Commit verified milestones directly to `main`** (solo project).
- **CI (`.github/workflows/ci.yml`)**: Runs full verification including headless WebGPU E2E on PRs & pushes.
- **Release (`.github/workflows/deploy-pages.yml`)**: Publishes the subpath-portable PWA to **`https://patrickdomnick.github.io/conveyer-sushi/`** on push to `main`.
- **Dependabot (`.github/dependabot.yml`)**: Automated weekly updates for `npm` (pnpm), `gomod` (`sim/`), and `github-actions`.
- **Hygiene**: Never commit `node_modules/`, `dist/`, `test-results/`, or generated `public/game.wasm`.
