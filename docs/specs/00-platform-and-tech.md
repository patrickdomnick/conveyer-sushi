# Spec 00 — Platform, Device, and Technology Constraints

- **Status**: `Locked`
- **Owner**: Patrick Domnick
- **Last Updated**: 2026-12-01

---

## 1. Target Hardware & Browser

- **Primary Device**: iPhone 16
  - Logical viewport: `393 × 852` CSS pixels, portrait orientation (`devicePixelRatio = 3`, native `1179 × 2556`).
  - Safe areas: Dynamic Island (top inset) and Home Indicator (bottom inset) must never clip interactive UI or essential game information.
  - GPU: Apple A18 GPU (hardware-accelerated graphics via Metal backend under Safari WebGPU).
- **Primary Browser**: iOS Safari 26+ (WebGPU enabled by default).
- **Installation Mode**: Standalone Web App (PWA) installed via Safari **Share → Add to Home Screen**:
  - `manifest.webmanifest` with `display: "standalone"`, `orientation: "portrait"`, theme/background colors, and icons.
  - Apple Safari meta tags: `apple-mobile-web-app-capable="yes"`, `apple-mobile-web-app-status-bar-style="black-translucent"`, `viewport-fit=cover`, `apple-touch-icon`.
  - Atomic Service Worker (`public/sw.js`) caching shell + `.wasm` + `levels.json` for fast cold launch and offline playability.

## 2. UX Shell Constraints

- **Single-Screen Game**: Zero page scrolling, zero pull-to-refresh, zero accidental pinch-zoom or text selection (`touch-action: none`, `overscroll-behavior: none`, `-webkit-user-select: none`, `-webkit-touch-callout: none`).
- **Dynamic Resolution Scaling**: Canvas backing buffer caps at `2.0×` DPR on hardware mobile GPUs (`0.50×` on SwiftShader software WebGPU) for smooth `60 FPS` raytracing without thermal throttling.

## 3. Core Technology Stack

| Layer | Technology | Version / Notes |
| :--- | :--- | :--- |
| Simulation / Game Logic | Go compiled with **TinyGo** to WebAssembly | Go `1.26.11`, TinyGo `0.44.0` (`-target=wasip1 -buildmode=c-shared`) |
| Raytracing & GPU Acceleration | **WebGPU** + **WGSL** shaders | Analytical 3D raytracing pipeline; flat storage/uniform scene buffers |
| Web Shell & Bundler | TypeScript + Vite | Managed exclusively via `pnpm` |
| Audio & Haptics | Zero-asset Procedural Web Audio | Synthesized wooden/ceramic clicks & pentatonic chimes |
| Autonomous E2E Verification | Playwright (Chromium SwiftShader WebGPU) | iPhone 16 viewport + touch emulation |

## 4. Hosting & Release Delivery

- **Live HTTPS URL**: `https://patrickdomnick.github.io/conveyer-sushi/` (GitHub Pages deployed via `.github/workflows/deploy-pages.yml` on `push` to `main` or manual `workflow_dispatch`).
- **Subpath Portability**: All build and PWA asset paths MUST remain relative (`base: './'`, `./game.wasm`, `./manifest.webmanifest`, `./sw.js`, `./levels.json`) so the same bundle runs seamlessly at both `http://localhost:4173/` and `/conveyer-sushi/`.

## 5. Non-Functional Budgets

- **Compiled WASM binary size**: `< 250 KB` raw (target `< 100 KB`).
- **Simulation determinism**: Fixed-timestep `Step(dt)` in pure Go; zero per-frame heap allocations in the hot update loop.
- **Zero runtime errors**: Zero console errors, zero uncaught exceptions, zero WebGPU validation errors on boot and throughout gameplay.
