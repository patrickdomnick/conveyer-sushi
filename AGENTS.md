# AGENTS.md — Agentic Workflow & Project Rules

This repository builds **Conveyor Sushi**, a single-screen, hardware-accelerated raytraced mobile Hashiwokakero (*Kaiten-Zushi*) puzzle targeting **iPhone 16 (Safari 26+ standalone PWA)**, powered by **TinyGo WebAssembly** and **WebGPU (WGSL)**.

Every agent operating in this repo MUST follow these rules.

---

## 1. Non-Negotiable Architecture & Platform Constraints

- **Target Device & Browser**: iPhone 16 (`393×852` CSS px, `3×` DPR, portrait single-screen, Dynamic Island top safe area, Home Indicator bottom safe area) running **iOS Safari 26+** as an **installable standalone PWA** (`Add to Home Screen`).
- **No Scrolling / No Browser Chrome Bleed**: Single-screen full-bleed viewport (`100dvh`, `viewport-fit=cover`, `touch-action: none`, `overscroll-behavior: none`, `user-select: none`). All interactive HUD elements must respect `env(safe-area-inset-*)`.
- **Compute / Render Split**:
  - **`sim/` (TinyGo → WebAssembly)**: Owns deterministic game simulation, Hashiwokakero rules & strict guardrails, undo history, animated conveyor sushi motion, leaderboard-ready run stats, and scene data packed into a flat `float32` linear-memory buffer. Must compile with `tinygo` (`-target=wasip1 -buildmode=c-shared`) and stay zero-allocation in the per-frame `Step` hot path.
  - **`src/renderer/` (WebGPU + WGSL)**: Owns real-time hardware-accelerated raytracing on the GPU, consuming the flat scene buffer uploaded from WASM memory each frame.
  - **`src/` (TypeScript + Vite + `pnpm`)**: Thin shell for WASM loading, WebGPU device lifecycle, hybrid touch/pointer gestures (drag/swipe, tap-to-tap, tap-belt), procedural Web Audio + haptics, PWA registration, and the E2E test bridge. Never duplicate game rules in TypeScript.
- **Package Manager**: Always use `pnpm` (never `npm` or `yarn`).

---

## 2. Spec-Driven Iterative Workflow

We develop **spec-first, iteratively**:

1. **Read specs before coding**:
   - Locked constraints: `docs/specs/00-platform-and-tech.md`
   - Living game vision: `docs/specs/01-game-vision.md`
   - Verification contract: `docs/specs/02-verification-and-playtest.md`
2. **Update specs before (or alongside) code**:
   - Every new feature, theme, level library expansion, or leaderboard integration starts with a concise spec update in `docs/specs/01-game-vision.md`.
   - Mark experimental sections `Status: Prototyping` until validated by a playable build + E2E playtest, then promote to `Status: Locked` or prune.
3. **Keep slices vertical and testable**:
   - Prefer small, end-to-end playable increments over large speculative rewrites.

---

## 3. Always-Ready Hot-Reload Local Playable Server & Verification Gate

### 3.1 Always-Ready Playable Local Dev Server (Port `5173`)
- **Rule**: Keep a live, playable, hot-reloading version available on **`http://localhost:5173`** (`pnpm dev`) during active development.
- **Full-Stack Hot Reload (`vite.config.ts`)**: `pnpm dev` runs on strict port **`5173`** (`host: true`) with `watchSimWasmPlugin`, automatically recompiling `sim/**/*.go` → `public/game.wasm` and triggering live browser reload alongside Vite HMR.
- **Zero Port Collision**: Live interactive playtesting uses port **`5173`** (`pnpm dev`), while automated Playwright E2E verification uses isolated port **`4173`** (`pnpm preview`).

### 3.2 Mandatory Verification Gate (Definition of Done)

Never claim a change works without running the full verification command:

```bash
pnpm verify
```

`pnpm verify` MUST pass all of the following in fail-fast order:
1. **Fail-Fast Contract & Pitfall Guard (`< 100ms`)**: `pnpm check:contracts` (`scripts/check-contracts.mjs`)
   - Enforces exact float-count ABI parity across `sim/engine.go`, `src/main.ts` (`SCENE_BUFFER_BYTES`), and `src/renderer/raytrace.wgsl` (`SceneData`).
   - Blocks WGSL reserved keywords (`meta`, `ref`, `self`, `type`, etc.), double-gamma shader regressions (requires `toLinear`), and non-relative PWA paths.
2. **Go simulation unit tests**: `pnpm test:go` (`cd sim && go test -v ./...`)
3. **TinyGo WASM build**: `pnpm build:wasm` (compiles `public/game.wasm` and enforces `< 250 KB` binary size budget)
4. **TypeScript typecheck & Vite production build**: `pnpm typecheck && vite build`
5. **Autonomous Headless Browser E2E & WebGPU Playtest**: `pnpm test:e2e`
   - Runs against `http://localhost:4173` in headless Chromium with SwiftShader WebGPU enabled and iPhone 16 viewport/touch emulation.
   - Asserts zero console/page/HTTP/WebGPU validation errors, automated canvas **luminance contrast & chromatic saturation pixel audits**, strict guardrail enforcement (crossing & capacity blocks), Undo/Reset, and full autonomous solve of the 9×9 puzzle via real touch/pointer gestures.
   - Captures verification screenshots under `test-results/` — **always inspect captured screenshots visually** before declaring a visual change done.

### 3.3 Learned Pitfalls & Early-Catch Engineering Rules
- **Linear-Space PBR Color (No Double-Gamma Washout)**: Always convert sRGB palette/theme colors to linear space (`x * x` via `toLinear`) before raytracing lighting and encode once on output (`sqrt`). Avoid per-pixel `pow(c, 2.2)` inside loops.
- **No WGSL Reserved Identifiers**: Never name WGSL struct fields or variables `meta`, `ref`, `self`, `type`, `using`, etc. (`pnpm check:contracts` catches this before building).
- **Decouple DOM Updates from GPU Wakes**: Serialize `stepTicks` and `rAF` with `frameInFlight` so GPU queues never stack, and throttle cleanly when hidden/idle.
- **No Visual Spoilers on Puzzle Stations**: Only highlight geometrically orthogonal visible neighbors on selection; never reveal solution edges passively.
- **Always Bump Service Worker Cache on Releases**: Increment `CACHE_NAME` in `public/sw.js` (`conveyor-sushi-vN`) before pushing a milestone release to `origin/main` so installed iPhone 16 standalone PWAs flush stale WASM/bundles immediately.

---

## 4. Autonomous AI Playtest Contract

Keep `window.__GAME_TEST__` intact and backward-compatible (see `docs/specs/02-verification-and-playtest.md`).

---

## 5. Git, Commit, Push & HTTPS Release Rules (Solo Project)

- **Commit Every Completed Step to `main`**:
  - Commit each verified step directly to `main` with a clear, focused message.
- **Automated HTTPS Deployment (GitHub Pages)**:
  - Pushing to `main` (or triggering `workflow_dispatch`) runs `.github/workflows/deploy-pages.yml` publishing the PWA to **`https://patrickdomnick.github.io/conveyer-sushi/`**.
  - **Subpath Portability Invariant**: Keep `vite.config.ts` at `base: './'` and all runtime asset/PWA URLs relative (`./game.wasm`, `./manifest.webmanifest`, `./sw.js`, `./levels.json`, `./apple-touch-icon.png`).
- **Hygiene**:
  - Do not commit `node_modules/`, `dist/`, `test-results/`, or generated `public/game.wasm` (built deterministically by `pnpm build:wasm`).
