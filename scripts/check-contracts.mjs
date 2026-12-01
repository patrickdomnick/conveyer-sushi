#!/usr/bin/env node
/**
 * Fast fail-early contract & pitfall guard (< 100ms).
 * Catches Go <-> TypeScript <-> WGSL SceneData ABI drift, WGSL reserved keywords,
 * double-gamma regressions, and broken relative PWA paths BEFORE build/E2E!
 */
import fs from 'node:fs';
import path from 'node:path';

const ROOT = process.cwd();
const errors = [];

function readText(relPath) {
  return fs.readFileSync(path.join(ROOT, relPath), 'utf8');
}

// ---------------------------------------------------------------------------
// 1. Verify Go <-> TypeScript <-> WGSL SceneData Float Count ABI Parity
// ---------------------------------------------------------------------------
const goEngine = readText('sim/engine.go');
const goThemes = readText('sim/themes.go');
const tsMain = readText('src/main.ts');
const wgsl = readText('src/renderer/raytrace.wgsl');

function extractConst(src, name) {
  const m = src.match(new RegExp(`\\b${name}\\s*=\\s*(\\d+)`));
  return m ? Number(m[1]) : null;
}

const goHeader = extractConst(goEngine, 'SceneHeaderFloats');
const goPalColors = extractConst(goThemes, 'ThemePaletteColors');
const goMaxNodes = extractConst(goEngine, 'MaxNodes');
const goMaxEdges = extractConst(goEngine, 'MaxEdges');
const goMaxSushi = extractConst(goEngine, 'MaxSushi');

if ([goHeader, goPalColors, goMaxNodes, goMaxEdges, goMaxSushi].some((v) => v === null)) {
  errors.push('ABI check failed: could not parse all Go scene layout constants from sim/engine.go.');
} else {
  const goSceneFloats =
    goHeader + goPalColors * 4 + (goMaxNodes + goMaxEdges + goMaxSushi) * 8;

  const tsBufMatch = tsMain.match(/SCENE_BUFFER_BYTES\s*=\s*(\d+)\s*\*\s*4/);
  if (!tsBufMatch) {
    errors.push('ABI check failed: SCENE_BUFFER_BYTES not found in src/main.ts.');
  } else {
    const tsSceneFloats = Number(tsBufMatch[1]);
    if (tsSceneFloats !== goSceneFloats) {
      errors.push(
        `ABI mismatch: sim/engine.go packs ${goSceneFloats} floats, but src/main.ts allocates ${tsSceneFloats} floats.`,
      );
    }
  }

  const structMatch = wgsl.match(/struct\s+SceneData\s*\{([\s\S]*?)\};/);
  if (!structMatch) {
    errors.push('ABI check failed: struct SceneData not found in src/renderer/raytrace.wgsl.');
  } else {
    let wgslFloats = 0;
    const body = structMatch[1];
    for (const rawLine of body.split('\n')) {
      const line = rawLine.replace(/\/\/.*$/, '').trim();
      if (!line) continue;
      if (/:\s*vec4<f32>/.test(line)) {
        wgslFloats += 4;
      } else {
        const arrVec4 = line.match(/:\s*array<vec4<f32>,\s*(\d+)>/);
        const arrItem = line.match(/:\s*array<(?:NodeItem|EdgeItem|SushiItem),\s*(\d+)>/);
        if (arrVec4) wgslFloats += 4 * Number(arrVec4[1]);
        else if (arrItem) wgslFloats += 8 * Number(arrItem[1]);
      }
    }
    if (wgslFloats !== goSceneFloats) {
      errors.push(
        `ABI mismatch: sim/engine.go packs ${goSceneFloats} floats, but raytrace.wgsl SceneData sums to ${wgslFloats} floats.`,
      );
    }
  }
}

// ---------------------------------------------------------------------------
// 2. WGSL Reserved Keywords & Shader Color-Space Pitfall Guard
// ---------------------------------------------------------------------------
const wgslNoComments = wgsl.replace(/\/\/.*$/gm, '').replace(/\/\*[\s\S]*?\*\//g, '');
const reservedKeywords = [
  'meta',
  'ref',
  'self',
  'type',
  'using',
  'virtual',
  'yield',
  'abstract',
  'async',
  'await',
  'class',
  'final',
  'namespace',
  'null',
  'private',
  'protected',
  'public',
  'static',
  'super',
  'target',
  'this',
];
for (const kw of reservedKeywords) {
  const re = new RegExp(`(?:\\b(?:let|var|fn)\\s+${kw}\\b|\\b${kw}\\s*:)`);
  if (re.test(wgslNoComments)) {
    errors.push(`WGSL reserved keyword "${kw}" used as identifier in src/renderer/raytrace.wgsl.`);
  }
}

if (!/fn\s+toLinear\s*\(/.test(wgslNoComments) || !/toLinear\s*\(/.test(wgslNoComments)) {
  errors.push('Color-space guard: src/renderer/raytrace.wgsl must convert sRGB colors via toLinear() before lighting.');
}

// ---------------------------------------------------------------------------
// 3. GitHub Pages Subpath Portability Guard (base: './' & relative assets)
// ---------------------------------------------------------------------------
const viteConfig = readText('vite.config.ts');
if (!/base:\s*['"]\.\/['"]/.test(viteConfig)) {
  errors.push("Subpath portability: vite.config.ts must keep base: './'.");
}

const indexHtml = readText('index.html');
for (const badAttr of ['href="/manifest.webmanifest"', 'href="/apple-touch-icon.png"', 'href="/game.wasm"', 'href="/icon.svg"']) {
  if (indexHtml.includes(badAttr)) {
    errors.push(`Subpath portability: index.html contains root-relative ${badAttr}; use ./ instead.`);
  }
}

const manifest = JSON.parse(readText('public/manifest.webmanifest'));
if (manifest.start_url !== './' || manifest.scope !== './') {
  errors.push('Subpath portability: manifest.webmanifest start_url and scope must be "./".');
}

const swJs = readText('public/sw.js');
if (!/CACHE_NAME\s*=\s*['"]conveyor-sushi-v\d+['"]/.test(swJs)) {
  errors.push('PWA guard: public/sw.js must define versioned CACHE_NAME (conveyor-sushi-vN).');
}

// ---------------------------------------------------------------------------
// 4. Data-Driven Level Catalog Sanity Guard (public/levels.json)
// ---------------------------------------------------------------------------
const levelsJson = JSON.parse(readText('public/levels.json'));
if (!Array.isArray(levelsJson.levels) || levelsJson.levels.length < 1) {
  errors.push('Level catalog guard: public/levels.json must contain at least 1 level.');
} else {
  const lv0 = levelsJson.levels[0];
  if (lv0.cols !== 9 || lv0.rows !== 9 || !Array.isArray(lv0.nodes) || lv0.nodes.length !== 23) {
    errors.push('Level catalog guard: Level 0 must be the 9x9, 23-node reference Kaiten Classic puzzle.');
  }
}

if (errors.length > 0) {
  console.error('Contract guard FAILED:');
  for (const err of errors) {
    console.error(`  - ${err}`);
  }
  process.exit(1);
}

console.log('✓ Contract guard passed (Go/TS/WGSL ABI parity, WGSL keywords, linear PBR, PWA subpath & levels.json catalog)');
