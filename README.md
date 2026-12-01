# Conveyor Sushi — Raytraced *Kaiten-Zushi* Hashiwokakero Puzzle

A tactile, single-screen mobile conveyor-belt sushi logic puzzle (*Hashiwokakero* / *Fließbänder*) built for **iPhone 16 (Safari 26+ standalone PWA)**, powered by **TinyGo WebAssembly**, **WebGPU (WGSL) real-time raytracing**, and **zero-asset procedural Web Audio**.

## Live HTTPS PWA (GitHub Pages)

- **URL**: https://patrickdomnick.github.io/conveyer-sushi/
- Open in **Safari on iPhone 16** → tap **Share → Add to Home Screen** to install as a full-screen standalone web app.

## POC Highlights

- **Raytraced 3D *Kaiten-Zushi* Counter**: Real-time WebGPU WGSL raytracer rendering an oiled hinoki wood sushi counter, glazed porcelain sushi stations, twin stainless-steel conveyor belts with animated slatted tracks, and glossy miniature sushi (salmon nigiri, tuna maguro, golden tamago, emerald maki) gliding along connected belts.
- **Dashed Capacity Ring & Countdown Numerals**: Every station displays its total belt capacity as a segmented outer lacquer ring while counting down remaining belts needed right in the center (turning into a jade checkmark emblem when satisfied).
- **Hybrid Mobile Touch Controls**: Drag/swipe from any station toward an orthogonal neighbor, tap station A → tap neighbor B (seamless even for directly adjacent stations), or tap an existing belt directly to cycle/remove.
- **Strict Guardrails**: Automatically blocks illegal belt crossings and over-capacity placements with immediate tactile recoil, highlight pulses, and wooden/ceramic audio cues.
- **Extensible Architecture**: Data-driven `public/levels.json` catalog, theme palette seam in `sim/themes.go`, and leaderboard-ready run telemetry (`Moves`, `Undos`, `Removals`, `ElapsedSec`) tracked deterministically in Go.

## Quickstart

```bash
# 1. Install pinned Go (1.26.11), TinyGo (0.44.0), and pnpm dependencies
bash scripts/setup-env.sh

# 2. Run full verification (contract guards + Go tests + TinyGo WASM + Vite build + headless WebGPU E2E)
pnpm verify

# 3. Start hot-reloading local dev server (auto-rebuilds Go WASM + Vite HMR on port 5173)
pnpm dev
```
