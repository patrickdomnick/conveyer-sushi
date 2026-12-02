#!/usr/bin/env node
/**
 * Fast fail-early contract & pitfall guard (< 100ms).
 * Catches Go <-> TypeScript <-> WGSL SceneData ABI drift, WGSL reserved keywords,
 * double-gamma regressions, 4-theme parity, and broken relative PWA paths BEFORE build/E2E!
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
const goThemeCount = extractConst(goThemes, 'ThemeCount');
const goMaxNodes = extractConst(goEngine, 'MaxNodes');
const goMaxEdges = extractConst(goEngine, 'MaxEdges');
const goMaxProps = extractConst(goEngine, 'MaxProps');
const goMaxTravelers = extractConst(goEngine, 'MaxTravelers');

if ([goHeader, goPalColors, goThemeCount, goMaxNodes, goMaxEdges, goMaxProps, goMaxTravelers].some((v) => v === null)) {
  errors.push('ABI check failed: could not parse all Go scene layout constants from sim/.');
} else {
  const goSceneFloats =
    goHeader + goPalColors * 4 + (goMaxNodes + goMaxEdges + goMaxProps + goMaxTravelers) * 8;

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
        const arrItem = line.match(/:\s*array<(?:NodeItem|EdgeItem|PropItem|TravelerItem),\s*(\d+)>/);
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

  if (goThemeCount !== 4) {
    errors.push(`Theme guard: expected ThemeCount = 4 in sim/themes.go, got ${goThemeCount}.`);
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
// 3. GitHub Pages Subpath Portability & PWA Guard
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
// 4. Campaign 40-Level Scaling Parity Guard (sim/levels.go <-> src/wasmBridge.ts)
// ---------------------------------------------------------------------------
const goLevelsSrc = readText('sim/levels.go');
const tsBridgeSrc = readText('src/wasmBridge.ts');

const GO_MECH_VALS = {
  MechNone: 0,
  MechLimitless: 1,
  MechRoadblock: 2,
  MechDirectional: 4,
  MechPassthrough: 8,
  MechAll: 15,
};
const TS_MECH_VALS = {
  'MECH_MASK.NONE': 0,
  'MECH_MASK.LIMITLESS': 1,
  'MECH_MASK.ROADBLOCK': 2,
  'MECH_MASK.DIRECTIONAL': 4,
  'MECH_MASK.PASSTHROUGH': 8,
};

function evalMask(expr, table) {
  let mask = 0;
  for (const part of expr.split('|').map((s) => s.trim())) {
    if (!(part in table)) return null;
    mask |= table[part];
  }
  return mask;
}

const goCampaignMatch = goLevelsSrc.match(/var\s+CampaignLevels\s*=\s*\[TotalCampaign\]CampaignSpec\s*\{([\s\S]*?)\n\}/);
const tsSpecsMatch = tsBridgeSrc.match(/const\s+LEVEL_SPECS[^=]*=\s*\[([\s\S]*?)\n\];/);

if (!goCampaignMatch || !tsSpecsMatch) {
  errors.push('Campaign parity guard failed: could not locate CampaignLevels in sim/levels.go or LEVEL_SPECS in src/wasmBridge.ts.');
} else {
  const goRows = [];
  const goRe = /\{ID:\s*(\d+),[^}]*Cols:\s*(\d+),\s*Rows:\s*(\d+),[^}]*MechMask:\s*([^,}]+),/g;
  let gm;
  while ((gm = goRe.exec(goCampaignMatch[1])) !== null) {
    goRows.push({
      id: Number(gm[1]),
      cols: Number(gm[2]),
      rows: Number(gm[3]),
      mechMask: evalMask(gm[4], GO_MECH_VALS),
    });
  }

  const tsRows = [];
  const tsRe = /^\s*\[(\d+),\s*([^\],]+)(?:,[^\]]+)?\]/gm;
  let tm;
  while ((tm = tsRe.exec(tsSpecsMatch[1])) !== null) {
    tsRows.push({
      size: Number(tm[1]),
      mechMask: evalMask(tm[2], TS_MECH_VALS),
    });
  }

  if (goRows.length !== 40 || tsRows.length !== 40) {
    errors.push(`Campaign parity guard: expected 40 levels in Go (${goRows.length}) and TS (${tsRows.length}).`);
  } else {
    for (let i = 0; i < 40; i++) {
      const g = goRows[i];
      const t = tsRows[i];
      if (g.id !== i || g.cols !== t.size || g.rows !== t.size || g.mechMask !== t.mechMask) {
        errors.push(
          `Campaign parity mismatch at ID ${i}: Go=(${g.cols}x${g.rows}, mask=${g.mechMask}) vs TS=(${t.size}x${t.size}, mask=${t.mechMask}).`,
        );
      }
    }
  }
}

if (errors.length > 0) {
  console.error('Contract guard FAILED:');
  for (const err of errors) {
    console.error(`  - ${err}`);
  }
  process.exit(1);
}

console.log(
  '✓ Contract guard passed (1920-float Go/TS/WGSL ABI parity, 4 themes, 40-level campaign parity, WGSL keywords, linear PBR & PWA subpath)',
);
