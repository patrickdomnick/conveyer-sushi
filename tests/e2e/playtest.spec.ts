import { expect, test, type Page } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

interface NodeSnap {
  index: number;
  col: number;
  row: number;
  target: number;
  connected: number;
  remaining: number;
  satisfied: boolean;
  screenX: number;
  screenY: number;
}

interface EdgeSnap {
  index: number;
  a: number;
  b: number;
  count: number;
  midScreenX: number;
  midScreenY: number;
}

interface StateSnap {
  levelName: string;
  gridCols: number;
  gridRows: number;
  phase: 'playing' | 'complete';
  moves: number;
  undos: number;
  undoDepth: number;
  satisfiedCount: number;
  totalNodes: number;
  activeBelts: number;
  componentCount: number;
  alertKind: string;
  nodes: NodeSnap[];
  edges: EdgeSnap[];
  audio: { notesScheduled: number; muted: boolean };
  renderer: {
    backend: string;
    width: number;
    height: number;
    renderedFrames: number;
    validationErrors: string[];
  };
}

// Exact 22-edge (29 belt segments) solution from the reference Fliessbänder card
const REFERENCE_SOLUTION: readonly [number, number, number, number, number][] = [
  [0, 0, 2, 0, 1],
  [2, 0, 6, 0, 2],
  [0, 0, 0, 1, 1],
  [0, 1, 0, 3, 2],
  [1, 1, 1, 6, 1],
  [2, 0, 2, 3, 2],
  [4, 1, 4, 3, 1],
  [8, 1, 8, 3, 2],
  [0, 3, 0, 5, 2],
  [2, 3, 4, 3, 2],
  [4, 3, 6, 3, 1],
  [6, 3, 8, 3, 1],
  [2, 3, 2, 5, 2],
  [2, 5, 4, 5, 1],
  [1, 6, 6, 6, 1],
  [6, 3, 6, 6, 1],
  [8, 3, 8, 7, 1],
  [2, 7, 4, 7, 1],
  [4, 7, 7, 7, 1],
  [7, 7, 8, 7, 1],
  [8, 7, 8, 8, 1],
  [6, 8, 8, 8, 1],
];

async function getState(page: Page): Promise<StateSnap> {
  return page.evaluate(() => {
    const api = (window as unknown as { __GAME_TEST__: { getState: () => StateSnap } }).__GAME_TEST__;
    return api.getState();
  });
}

async function stepTicks(page: Page, ticks: number): Promise<void> {
  await page.evaluate(async (n) => {
    const api = (window as unknown as { __GAME_TEST__: { stepTicks: (k: number) => Promise<void> } }).__GAME_TEST__;
    await api.stepTicks(n);
  }, ticks);
}

function findNode(state: StateSnap, col: number, row: number): NodeSnap {
  const n = state.nodes.find((it) => it.col === col && it.row === row);
  if (!n) throw new Error(`Node (${col},${row}) not found`);
  return n;
}

async function dragBetweenNodes(page: Page, a: NodeSnap, b: NodeSnap): Promise<void> {
  const vp = page.viewportSize()!;
  const x0 = a.screenX * vp.width;
  const y0 = a.screenY * vp.height;
  const dx = (b.screenX - a.screenX) * vp.width;
  const dy = (b.screenY - a.screenY) * vp.height;
  const x1 = x0 + dx * 0.65;
  const y1 = y0 + dy * 0.65;

  await page.mouse.move(x0, y0);
  await page.mouse.down();
  await page.mouse.move(x1, y1, { steps: 1 });
  await page.mouse.up();
}

async function tapAt(page: Page, nx: number, ny: number): Promise<void> {
  const vp = page.viewportSize()!;
  await page.mouse.click(nx * vp.width, ny * vp.height);
}

async function auditPngLuminanceAndSaturation(page: Page, pngBuffer: Buffer): Promise<{
  contrast: number;
  meanSat: number;
  saturatedRatio: number;
}> {
  const b64 = pngBuffer.toString('base64');
  return page.evaluate(async (data) => {
    const res = await fetch(`data:image/png;base64,${data}`);
    const blob = await res.blob();
    const bmp = await createImageBitmap(blob);
    const c = document.createElement('canvas');
    c.width = 160;
    c.height = 340;
    const ctx = c.getContext('2d')!;
    ctx.drawImage(bmp, 0, 0, c.width, c.height);
    const img = ctx.getImageData(0, 0, c.width, c.height).data;
    let minL = 1;
    let maxL = 0;
    let satSum = 0;
    let satCount = 0;
    const total = c.width * c.height;
    for (let i = 0; i < img.length; i += 4) {
      const r = img[i] / 255;
      const g = img[i + 1] / 255;
      const b = img[i + 2] / 255;
      const mx = Math.max(r, g, b);
      const mn = Math.min(r, g, b);
      const l = 0.2126 * r + 0.7152 * g + 0.0722 * b;
      if (l < minL) minL = l;
      if (l > maxL) maxL = l;
      const sat = mx > 1e-4 ? (mx - mn) / mx : 0;
      satSum += sat;
      if (sat > 0.22) satCount++;
    }
    return {
      contrast: maxL - minL,
      meanSat: satSum / total,
      saturatedRatio: satCount / total,
    };
  }, b64);
}

test('Conveyor Sushi POC — WebGPU raytracing, hybrid controls, strict guardrails, and full 9x9 solve', async ({ page }) => {
  const consoleErrors: string[] = [];
  const pageErrors: string[] = [];
  const badResponses: string[] = [];

  page.on('console', (msg) => {
    if (msg.type() === 'error') consoleErrors.push(msg.text());
  });
  page.on('pageerror', (err) => pageErrors.push(err.message));
  page.on('response', (res) => {
    if (res.status() >= 400) badResponses.push(`${res.status()} ${res.url()}`);
  });

  await page.goto('/');
  await page.waitForFunction(() => Boolean((window as unknown as { __GAME_TEST__?: unknown }).__GAME_TEST__), {
    timeout: 30_000,
  });
  await page.evaluate(async () => {
    await (window as unknown as { __GAME_TEST__: { ready: () => Promise<void> } }).__GAME_TEST__.ready();
  });

  // 1. Direct-to-board boot & PWA/viewport checks
  const initial = await getState(page);
  expect(initial.levelName).toBe('Kaiten Classic');
  expect(initial.gridCols).toBe(9);
  expect(initial.gridRows).toBe(9);
  expect(initial.totalNodes).toBe(23);
  expect(initial.phase).toBe('playing');
  expect(initial.renderer.backend).toBe('webgpu');
  expect(initial.renderer.renderedFrames).toBeGreaterThan(0);
  expect(initial.renderer.validationErrors).toEqual([]);

  const shellCheck = await page.evaluate(() => ({
    overflowX: document.documentElement.scrollWidth > window.innerWidth,
    overflowY: document.documentElement.scrollHeight > window.innerHeight,
    hasManifest: Boolean(document.querySelector('link[rel="manifest"]')),
    hasAppleCapable:
      document.querySelector('meta[name="apple-mobile-web-app-capable"]')?.getAttribute('content') === 'yes',
  }));
  expect(shellCheck.overflowX).toBe(false);
  expect(shellCheck.overflowY).toBe(false);
  expect(shellCheck.hasManifest).toBe(true);
  expect(shellCheck.hasAppleCapable).toBe(true);

  fs.mkdirSync(path.resolve(process.cwd(), 'test-results'), { recursive: true });
  await stepTicks(page, 2);
  const initPng = await page.screenshot({ path: 'test-results/poc-initial.png' });

  // Automated canvas luminance contrast & chromatic saturation audit (catches double-gamma washout / blank renders)
  const initAudit = await auditPngLuminanceAndSaturation(page, initPng);
  expect(initAudit.contrast).toBeGreaterThan(0.55);
  expect(initAudit.saturatedRatio).toBeGreaterThan(0.25);

  // 2. Hybrid Gesture Test A: Drag/swipe from (0,0) -> (2,0) lays 1, upgrades to 2, then removes (0)
  console.log('[e2e] Testing drag/swipe 0 -> 1 -> 2 -> 0...');
  const n00 = findNode(initial, 0, 0);
  const n20 = findNode(initial, 2, 0);
  await dragBetweenNodes(page, n00, n20);
  let s = await getState(page);
  expect(s.activeBelts).toBe(1);
  expect(findNode(s, 0, 0).remaining).toBe(1);

  await dragBetweenNodes(page, n00, n20);
  s = await getState(page);
  expect(s.activeBelts).toBe(2);
  expect(findNode(s, 0, 0).remaining).toBe(0);
  expect(findNode(s, 0, 0).satisfied).toBe(true);

  await dragBetweenNodes(page, n00, n20);
  s = await getState(page);
  expect(s.activeBelts).toBe(0);

  // 3. Hybrid Gesture Test B: Tap-to-tap directly adjacent nodes (0,0) -> (0,1)
  console.log('[e2e] Testing tap-to-tap adjacent nodes + Undo/Reset...');
  const n01 = findNode(s, 0, 1);
  await tapAt(page, n00.screenX, n00.screenY);
  await tapAt(page, n01.screenX, n01.screenY);
  s = await getState(page);
  expect(s.activeBelts).toBe(1);

  // Undo & Reset buttons
  await page.locator('#btn-undo').click({ force: true });
  s = await getState(page);
  expect(s.activeBelts).toBe(0);
  expect(s.undos).toBe(1);

  await page.locator('#btn-reset').click({ force: true });
  s = await getState(page);
  expect(s.moves).toBe(0);
  expect(s.activeBelts).toBe(0);

  // 4. Strict Guardrails Test: Crossing block + Capacity block + Tap-belt removal
  console.log('[e2e] Testing crossing & capacity guardrails + tap-belt removal...');
  const n11 = findNode(s, 1, 1);
  const n16 = findNode(s, 1, 6);
  const n03 = findNode(s, 0, 3);
  const n23 = findNode(s, 2, 3);

  // Place vertical belt (1,1)-(1,6)
  await dragBetweenNodes(page, n11, n16);
  s = await getState(page);
  expect(s.activeBelts).toBe(1);

  // Attempt crossing horizontal belt (0,3)-(2,3) -> MUST be blocked!
  await dragBetweenNodes(page, n03, n23);
  s = await getState(page);
  expect(s.activeBelts).toBe(1);
  expect(s.alertKind).toBe('crossing');

  // Attempt over-capacity belt (0,1)-(1,1) since (1,1) target=1 is full -> MUST be blocked!
  await dragBetweenNodes(page, n01, n11);
  s = await getState(page);
  expect(s.activeBelts).toBe(1);
  expect(s.alertKind).toBe('capacity');

  // Tap directly on the vertical belt midpoint (1,1)-(1,6) -> cleanly removes (1 -> 0 since (1,1) is full)
  const activeEdge = s.edges.find((e) => e.count === 1)!;
  expect(activeEdge).toBeDefined();
  await tapAt(page, activeEdge.midScreenX, activeEdge.midScreenY);
  s = await getState(page);
  expect(s.activeBelts).toBe(0);

  // Reset clean before full autonomous solve
  await page.locator('#btn-reset').click({ force: true });

  // 5. Autonomous Full Solve of the exact 9x9, 23-station puzzle via real drag/swipe gestures!
  console.log('[e2e] Solving full 9x9 puzzle via real pointer gestures...');
  const baseState = await getState(page);
  for (let i = 0; i < REFERENCE_SOLUTION.length; i++) {
    const [c0, r0, c1, r1, count] = REFERENCE_SOLUTION[i];
    const a = findNode(baseState, c0, r0);
    const b = findNode(baseState, c1, r1);
    for (let k = 0; k < count; k++) {
      await dragBetweenNodes(page, a, b);
    }
    if (i === 11) {
      await stepTicks(page, 18);
      await page.screenshot({ path: 'test-results/poc-midgame.png' });
    }
  }

  await stepTicks(page, 24);
  const solved = await getState(page);
  expect(solved.phase).toBe('complete');
  expect(solved.satisfiedCount).toBe(23);
  expect(solved.componentCount).toBe(1);
  expect(solved.activeBelts).toBe(29);
  expect(solved.audio.notesScheduled).toBeGreaterThan(10);
  expect(solved.renderer.validationErrors).toEqual([]);

  await expect(page.locator('#victory-sheet')).toBeVisible();
  const muteRect = await page.locator('#btn-mute').boundingBox();
  expect(muteRect).not.toBeNull();
  expect(muteRect!.x + muteRect!.width).toBeLessThanOrEqual(393);
  await page.screenshot({ path: 'test-results/poc-victory.png' });

  // Verify Play Again resets cleanly
  await page.locator('#btn-play-again').click({ force: true });
  const afterReplay = await getState(page);
  expect(afterReplay.phase).toBe('playing');
  expect(afterReplay.activeBelts).toBe(0);

  expect(consoleErrors).toEqual([]);
  expect(pageErrors).toEqual([]);
  expect(badResponses).toEqual([]);
});
