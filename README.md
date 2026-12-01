# Conveyor Sushi — 100% Chill Raytraced Link Puzzle

A relaxing, zero-timer, zero-score, single-screen *Hashiwokakero* (*Fließbänder*) puzzle crafted for **iPhone 16 (Safari 26+ standalone PWA)** and **PC desktop browsers**, powered by **TinyGo WebAssembly (`~101 KB`)**, **WebGPU (WGSL) real-time raytracing**, and **zero-asset procedural Web Audio**.

## Live HTTPS PWA (GitHub Pages)

- **URL**: https://patrickdomnick.github.io/conveyer-sushi/
- Open in **Safari on iPhone 16** → tap **Share → Add to Home Screen** to install as a full-screen standalone web app, or play directly on desktop with full mouse hover, corridor-click, right-click remove, and keyboard shortcuts.

## Features

- **100% Chill Philosophy**: No leaderboards, no points, no countdown timers, no move penalties — just calm local completion checkmarks and unlimited Undo/Reset.
- **4 Raytraced 3D Worlds / Themes** (all linear-space PBR with animated 3D travelers):
  1. **Hinoki Kitchen (Wood + Sushi)**: Warm cypress counter, porcelain plates, stainless conveyor belts & gliding nigiri/maki.
  2. **Koi Lagoon (Water + Fish)**: Sparkling animated water with caustics, stepping-stone islands, wooden canals & swimming koi with tail-sway motion.
  3. **Metro Loops (Roads + Cars)**: City plaza, dashed asphalt avenues, concrete roundabouts & miniature painted cars with headlights/taillights.
  4. **Parcel Works (Factory + Packages)**: Brushed steel workshop, hazard-striped frame, industrial roller conveyors & wrapped gift boxes/parcels.
- **40-Level Progressive Campaign (`5×5` → `10×10`)**: 4 Worlds × 10 Levels escalating smoothly in size and introducing 1 new special mechanic per world (preserving the exact 9×9 *Kaiten Classic* puzzle as World I's finale).
- **4 Special Mechanics**:
  - **∞ Limitless Nodes**: Accept any number of tracks (`>= 1` to join the network, no upper cap).
  - **🧱 Roadblocks**: Impassable 3D obstacles severing orthogonal sightlines.
  - **🧭 Limited Directional Ports**: Dark armored bumpers seal blocked sides of a station.
  - **🌉 Passthrough Overpasses**: Elevated 3D crossing bridges letting one horizontal and one vertical track pass over/under without connecting.
- **Map of the Day + Daily Archive, Random Studio & Custom Sandbox**: Deterministic date-seeded daily puzzles, shareable seeds, and a custom `5×5`–`10×10` mechanic builder.
- **Dual Mobile + PC Ergonomics**: Swipe/tap/Taptic feedback on iPhone 16; aspect-aware zoomed camera, hover highlights, direct corridor left-click, right-click clear, and `Z`/`R`/`Esc`/`M` shortcuts on PC.
- **Clean CI, Release Cycle & Dependabot**: Automated PR/push verification (`.github/workflows/ci.yml`), GitHub Pages deployment (`.github/workflows/deploy-pages.yml`), and weekly Dependabot updates (`.github/dependabot.yml`).

## Quickstart

```bash
bash scripts/setup-env.sh
pnpm verify
```
