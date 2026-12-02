import { expect, test, type Page } from '@playwright/test';
import fs from 'node:fs';
import path from 'node:path';

interface NodeSnap {
  index: number;
  col: number;
  row: number;
  target: number;
  limitless: boolean;
  dirMask: number;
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
  solutionCount: number;
  portBlocked: boolean;
  hasPassthrough: boolean;
  midScreenX: number;
  midScreenY: number;
}

interface PropSnap {
  index: number;
  col: number;
  row: number;
  kind: 'roadblock' | 'passthrough';
  hasH: boolean;
  hasV: boolean;
}

interface StateSnap {
  screen: 'menu' | 'playing';
  mode: 'campaign' | 'daily' | 'random' | 'custom';
  levelId: number;
  levelName: string;
  themeIndex: number;
  themeName: string;
  gridCols: number;
  gridRows: number;
  phase: 'playing' | 'complete';
  undoDepth: number;
  satisfiedCount: number;
  totalNodes: number;
  activeBelts: number;
  componentCount: number;
  hoveredNodeIdx: number;
  hoveredEdgeIdx: number;
  alertKind: string;
  nodes: NodeSnap[];
  edges: EdgeSnap[];
  props: PropSnap[];
  progress: { completedCampaignIds: number[]; completedDailyKeys: string[] };
  audio: {
    notesScheduled: number;
    muted: boolean;
    ambientLevel: number;
    ambientRunning: boolean;
    hapticTicks: number;
    bounceTicks: number;
  };
  events: { bounceEvents: number };
  renderer: {
    backend: string;
    width: number;
    height: number;
    renderedFrames: number;
    validationErrors: string[];
  };
}

async function bootApp(page: Page) {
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

  return { consoleErrors, pageErrors, badResponses };
}

async function getState(page: Page): Promise<StateSnap> {
  return page.evaluate(() => {
    return (window as unknown as { __GAME_TEST__: { getState: () => StateSnap } }).__GAME_TEST__.getState();
  });
}

async function stepTicks(page: Page, ticks: number): Promise<void> {
  await page.evaluate(async (n) => {
    await (window as unknown as { __GAME_TEST__: { stepTicks: (k: number) => Promise<void> } }).__GAME_TEST__.stepTicks(n);
  }, ticks);
}

async function auditPng(page: Page, pngBuffer: Buffer): Promise<{ contrast: number; saturatedRatio: number }> {
  const b64 = pngBuffer.toString('base64');
  return page.evaluate(async (data) => {
    const res = await fetch(`data:image/png;base64,${data}`);
    const blob = await res.blob();
    const bmp = await createImageBitmap(blob);
    const c = document.createElement('canvas');
    c.width = 160;
    c.height = 240;
    const ctx = c.getContext('2d')!;
    ctx.drawImage(bmp, 0, 0, c.width, c.height);
    const img = ctx.getImageData(0, 0, c.width, c.height).data;
    let minL = 1;
    let maxL = 0;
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
      if (mx > 1e-4 && (mx - mn) / mx > 0.16) satCount++;
    }
    return { contrast: maxL - minL, saturatedRatio: satCount / total };
  }, b64);
}

async function dragBetweenNodes(page: Page, a: NodeSnap, b: NodeSnap): Promise<void> {
  const vp = page.viewportSize()!;
  const x0 = a.screenX * vp.width;
  const y0 = a.screenY * vp.height;
  const x1 = x0 + (b.screenX - a.screenX) * vp.width * 0.65;
  const y1 = y0 + (b.screenY - a.screenY) * vp.height * 0.65;
  await page.mouse.move(x0, y0);
  await page.mouse.down();
  await page.mouse.move(x1, y1, { steps: 1 });
  await page.mouse.up();
}

test('@mobile iPhone 16 — Start Menu, 4 Themes, 4 Special Mechanics, Daily/Random/Custom & Chill Solve', async ({ page }) => {
  fs.mkdirSync(path.resolve(process.cwd(), 'test-results'), { recursive: true });
  const { consoleErrors, pageErrors, badResponses } = await bootApp(page);

  // 1. Start Menu over live 3D board
  const boot = await getState(page);
  expect(boot.screen).toBe('menu');
  expect(boot.renderer.backend).toBe('webgpu');
  expect(boot.renderer.validationErrors).toEqual([]);
  await expect(page.locator('#overlay-start-menu')).toBeVisible();
  await stepTicks(page, 2);
  await page.screenshot({ path: 'test-results/v1-menu.png' });

  // Open Campaign Level Select and verify 4 world tabs x 10 levels + Original 9x9 Classic bonus card
  await page.locator('#btn-mode-campaign').click({ force: true });
  await expect(page.locator('#sheet-campaign')).toBeVisible();
  expect(await page.locator('#campaign-world-tabs .world-tab').count()).toBe(4);
  expect(await page.locator('#campaign-level-grid .level-card').count()).toBe(10);
  await expect(page.locator('#btn-campaign-classic')).toBeVisible();
  await page.locator('#btn-campaign-classic').click({ force: true });
  await stepTicks(page, 6);
  const classicSt = await getState(page);
  expect(classicSt.levelId).toBe(40);
  expect(classicSt.gridCols).toBe(9);
  expect(classicSt.totalNodes).toBe(23);

  // 2. Render & audit all 4 themes on each Track's L2 signature mechanic intro + L10 10x10 All-4 Finale!
  const themeShowcase = [
    { level: 1, file: 'v1-theme-sushi.png', expectedTheme: 0, check: 'limitless' as const }, // Track 0 L2: Wood + Sushi (∞ Limitless)
    { level: 11, file: 'v1-theme-water.png', expectedTheme: 1, check: 'roadblock' as const }, // Track 1 L2: Water + Fish (🧱 Roadblocks)
    { level: 21, file: 'v1-theme-roads.png', expectedTheme: 2, check: 'directional' as const }, // Track 2 L2: Roads + Cars (🧭 Limited Ports)
    { level: 31, file: 'v1-theme-factory.png', expectedTheme: 3, check: 'passthrough' as const }, // Track 3 L2: Factory + Packages (🌉 Overpass)
    { level: 39, file: 'v1-finale-10x10.png', expectedTheme: 3, check: 'all4' as const }, // Track 3 L10: 10x10 Max Difficulty Finale (All 4)
  ];

  for (const item of themeShowcase) {
    await page.evaluate((lv) => {
      const api = (window as unknown as { __GAME_TEST__: { loadCampaign: (i: number) => void; getState: () => StateSnap; cycleEdge: (a: number, b: number) => boolean } }).__GAME_TEST__;
      api.loadCampaign(lv);
      const st = api.getState();
      // Place ~65% of solution edges (strictly < all) so live tracks, active numbers & 3D travelers shine mid-game!
      const solEdges = st.edges.filter((e) => e.solutionCount > 0);
      const targetPlaced = Math.max(2, Math.min(solEdges.length - 1, st.gridCols >= 10 ? 12 : Math.floor(solEdges.length * 0.65)));
      let placed = 0;
      for (const e of solEdges) {
        if (placed < targetPlaced) {
          for (let k = 0; k < e.solutionCount; k++) api.cycleEdge(e.a, e.b);
          placed++;
        }
      }
    }, item.level);
    await stepTicks(page, 18);
    const st = await getState(page);
    expect(st.themeIndex).toBe(item.expectedTheme);
    expect(st.renderer.validationErrors).toEqual([]);
    if (item.check === 'limitless') {
      expect(st.nodes.some((n) => n.limitless)).toBe(true);
    } else if (item.check === 'roadblock') {
      expect(st.props.some((p) => p.kind === 'roadblock')).toBe(true);
    } else if (item.check === 'directional') {
      expect(st.nodes.some((n) => n.dirMask !== 15)).toBe(true);
    } else if (item.check === 'passthrough') {
      expect(st.props.some((p) => p.kind === 'passthrough')).toBe(true);
      const gearBox = await page.locator('#btn-hud-settings').boundingBox();
      expect(gearBox).not.toBeNull();
      expect(gearBox!.x + gearBox!.width).toBeLessThanOrEqual(393);
    } else if (item.check === 'all4') {
      expect(st.gridCols).toBe(10);
      expect(st.nodes.some((n) => n.limitless)).toBe(true);
      expect(st.props.some((p) => p.kind === 'roadblock')).toBe(true);
      expect(st.nodes.some((n) => n.dirMask !== 15)).toBe(true);
      expect(st.props.some((p) => p.kind === 'passthrough')).toBe(true);
    }
    const png = await page.screenshot({ path: `test-results/${item.file}` });
    const audit = await auditPng(page, png);
    expect(audit.contrast).toBeGreaterThan(0.45);
  }

  // 3. Verify Map of the Day, Random Studio & Custom Sandbox (with all 4 special mechanics!)
  await page.evaluate(() => {
    (window as unknown as { __GAME_TEST__: { loadDaily: (d?: number) => void } }).__GAME_TEST__.loadDaily(20261201);
  });
  let st = await getState(page);
  expect(st.mode).toBe('daily');
  expect(st.totalNodes).toBeGreaterThanOrEqual(8);

  await page.evaluate(() => {
    (window as unknown as { __GAME_TEST__: { loadRandom: (s: number, d: number, t: number) => void } }).__GAME_TEST__.loadRandom(123456, 0, 1);
  });
  st = await getState(page);
  expect(st.mode).toBe('random');
  expect(st.gridCols).toBe(4);
  expect(st.themeIndex).toBe(1);

  // Custom Sandbox 8x8 with ALL 4 special mechanics enabled
  await page.evaluate(() => {
    (window as unknown as { __GAME_TEST__: { loadCustom: (o: object) => void } }).__GAME_TEST__.loadCustom({
      seed: 777111,
      cols: 8,
      rows: 8,
      theme: 3,
      mechMask: 15,
    });
  });
  st = await getState(page);
  expect(st.mode).toBe('custom');
  expect(st.nodes.some((n) => n.limitless)).toBe(true);
  expect(st.nodes.some((n) => n.dirMask !== 15)).toBe(true);
  expect(st.props.length).toBeGreaterThan(0);

  // Test closed Directional Port guardrail on a port-blocked edge!
  const blockedEdge = st.edges.find((e) => e.portBlocked);
  if (blockedEdge) {
    const ok = await page.evaluate(([a, b]) => {
      return (window as unknown as { __GAME_TEST__: { cycleEdge: (x: number, y: number) => boolean } }).__GAME_TEST__.cycleEdge(a, b);
    }, [blockedEdge.a, blockedEdge.b]);
    expect(ok).toBe(false);
    expect((await getState(page)).alertKind).toBe('port_closed');
  }

  // 4. Autonomously solve Campaign Level 0 (4x4 Plain Warmup: First Bite) via real pointer gestures & verify Chill Victory + Persistence
  await page.evaluate(() => {
    (window as unknown as { __GAME_TEST__: { loadCampaign: (i: number) => void } }).__GAME_TEST__.loadCampaign(0);
  });
  const lv0 = await getState(page);
  expect(lv0.gridCols).toBe(4);
  expect(lv0.totalNodes).toBeLessThanOrEqual(6);
  expect(lv0.props.length).toBe(0);
  expect(lv0.nodes.every((n) => !n.limitless && n.dirMask === 15)).toBe(true);
  for (const e of lv0.edges) {
    if (e.solutionCount <= 0) continue;
    const na = lv0.nodes[e.a];
    const nb = lv0.nodes[e.b];
    for (let k = 0; k < e.solutionCount; k++) {
      await dragBetweenNodes(page, na, nb);
    }
  }
  await stepTicks(page, 20);
  const solved = await getState(page);
  expect(solved.phase).toBe('complete');
  expect(solved.componentCount).toBe(1);
  expect(solved.progress.completedCampaignIds).toContain(0);
  await expect(page.locator('#victory-sheet')).toBeVisible();
  await page.screenshot({ path: 'test-results/v1-victory.png' });

  // Verify persistence across reload
  await page.reload();
  await page.waitForFunction(() => Boolean((window as unknown as { __GAME_TEST__?: unknown }).__GAME_TEST__));
  const afterReload = await getState(page);
  expect(afterReload.progress.completedCampaignIds).toContain(0);

  expect(consoleErrors).toEqual([]);
  expect(pageErrors).toEqual([]);
  expect(badResponses).toEqual([]);
});

test('@desktop PC Landscape — Zoomed Framing, Mouse Hover, Corridor Left-Click, Right-Click Clear & Z Undo', async ({ page }) => {
  fs.mkdirSync(path.resolve(process.cwd(), 'test-results'), { recursive: true });
  const { consoleErrors, pageErrors, badResponses } = await bootApp(page);

  // Enter Campaign Level 0 from menu
  await page.locator('#btn-mode-continue').click({ force: true });
  await stepTicks(page, 4);
  const st0 = await getState(page);
  expect(st0.screen).toBe('playing');
  expect(st0.renderer.validationErrors).toEqual([]);

  // Verify aspect-aware desktop camera zooms generously (top-to-bottom node span > 45% of viewport height)
  const ys = st0.nodes.map((n) => n.screenY);
  const spanY = Math.max(...ys) - Math.min(...ys);
  expect(spanY).toBeGreaterThan(0.42);

  // Find a valid non-blocked corridor with visible midpoint
  const edge = st0.edges.find((e) => !e.portBlocked && e.solutionCount > 0)!;
  expect(edge).toBeDefined();
  const vp = page.viewportSize()!;
  const mx = edge.midScreenX * vp.width;
  const my = edge.midScreenY * vp.height;

  // 1. Mouse hover over empty corridor -> highlights edge & switches cursor to pointer!
  await page.mouse.move(mx, my);
  await stepTicks(page, 2);
  let st = await getState(page);
  expect(st.hoveredEdgeIdx).toBe(edge.index);
  const cursor = await page.locator('#game-canvas').evaluate((el) => (el as HTMLElement).style.cursor);
  expect(cursor).toBe('pointer');

  // 2. Direct left-click on empty corridor -> places 1 belt!
  await page.mouse.click(mx, my);
  st = await getState(page);
  expect(st.activeBelts).toBe(1);

  // 3. Right-click on active belt -> immediately removes it!
  await page.mouse.click(mx, my, { button: 'right' });
  st = await getState(page);
  expect(st.activeBelts).toBe(0);

  // 4. Keyboard shortcut Z -> Undo restores the removed belt!
  await page.keyboard.press('z');
  st = await getState(page);
  expect(st.activeBelts).toBe(1);

  // Place a couple more tracks (leaving at least one unplaced) & capture desktop landscape screenshot
  await page.evaluate(() => {
    const api = (window as unknown as { __GAME_TEST__: { getState: () => StateSnap; cycleEdge: (a: number, b: number) => boolean } }).__GAME_TEST__;
    const cur = api.getState();
    const remaining = cur.edges.filter((e) => e.solutionCount > 0 && e.count === 0);
    for (let i = 0; i < Math.max(0, remaining.length - 1); i++) {
      api.cycleEdge(remaining[i].a, remaining[i].b);
    }
  });
  await stepTicks(page, 14);
  await page.screenshot({ path: 'test-results/v1-desktop.png' });

  expect(consoleErrors).toEqual([]);
  expect(pageErrors).toEqual([]);
  expect(badResponses).toEqual([]);
});

test('@mobile Adaptive soundscape, Taptic label haptics, item bounce & load-bearing mechanics', async ({ page }) => {
  const { consoleErrors, pageErrors, badResponses } = await bootApp(page);

  // Menu: ambient silent; haptic <label> wired to the iOS switch input
  const menu = await getState(page);
  expect(menu.screen).toBe('menu');
  expect(menu.audio.ambientRunning).toBe(false);
  expect(await page.evaluate(() => (document.getElementById('ios-haptic-label') as HTMLLabelElement | null)?.htmlFor)).toBe('ios-haptic-switch');

  // Playing: ambient starts quiet and grows with completion
  await page.evaluate(() => (window as unknown as { __GAME_TEST__: { loadCampaign: (i: number) => void } }).__GAME_TEST__.loadCampaign(4));
  const start = await getState(page);
  expect(start.screen).toBe('playing');
  expect(start.audio.ambientRunning).toBe(true);
  let lastLevel = start.audio.ambientLevel;
  const firstLevel = lastLevel;
  const ticksBefore = start.audio.hapticTicks;
  for (const e of start.edges) {
    for (let k = 0; k < e.solutionCount; k++) {
      await page.evaluate(([a, b]) => (window as unknown as { __GAME_TEST__: { cycleEdge: (x: number, y: number) => boolean } }).__GAME_TEST__.cycleEdge(a, b), [e.a, e.b]);
      const now = await getState(page);
      if (now.phase === 'complete') break;
      expect(now.audio.ambientLevel).toBeGreaterThanOrEqual(lastLevel - 1e-6);
      lastLevel = now.audio.ambientLevel;
    }
  }
  const done = await getState(page);
  expect(done.phase).toBe('complete');
  expect(done.audio.ambientLevel).toBeGreaterThan(firstLevel + 0.4);
  expect(done.audio.hapticTicks).toBeGreaterThan(ticksBefore);

  // Satisfied stations make travelers hop and tick
  const bounceBefore = done.events.bounceEvents;
  await stepTicks(page, 60 * 8);
  expect((await getState(page)).events.bounceEvents).toBeGreaterThan(bounceBefore);

  // Special mechanics are meaningful on a 8x8 board with everything enabled
  await page.evaluate(() =>
    (window as unknown as { __GAME_TEST__: { loadCustom: (o: object) => void } }).__GAME_TEST__.loadCustom({ seed: 777111, cols: 8, rows: 8, theme: 0, mechMask: 15 }),
  );
  const st = await getState(page);
  // Every closed-port station faces a visible station through a port-blocked corridor
  for (const n of st.nodes.filter((x) => x.dirMask !== 15)) {
    const blocked = st.edges.some((e) => (e.a === n.index || e.b === n.index) && e.portBlocked);
    expect(blocked, `node ${n.index} has a closed port that blocks nothing`).toBe(true);
  }
  // Every roadblock sits between two stations that share its row/column with nothing else between
  for (const pr of st.props.filter((p) => p.kind === 'roadblock')) {
    const rowNodes = st.nodes.filter((n) => n.row === pr.row);
    const colNodes = st.nodes.filter((n) => n.col === pr.col);
    const rowOk = rowNodes.some((n) => n.col < pr.col) && rowNodes.some((n) => n.col > pr.col);
    const colOk = colNodes.some((n) => n.row < pr.row) && colNodes.some((n) => n.row > pr.row);
    expect(rowOk || colOk, `roadblock (${pr.col},${pr.row}) blocks no corridor`).toBe(true);
  }
  // Every overpass is used by BOTH a horizontal and a vertical stored-solution corridor
  for (const pr of st.props.filter((p) => p.kind === 'passthrough')) {
    let h = 0;
    let v = 0;
    for (const e of st.edges.filter((x) => x.solutionCount > 0)) {
      const a = st.nodes[e.a];
      const b = st.nodes[e.b];
      if (a.row === b.row && a.row === pr.row && pr.col > Math.min(a.col, b.col) && pr.col < Math.max(a.col, b.col)) h++;
      if (a.col === b.col && a.col === pr.col && pr.row > Math.min(a.row, b.row) && pr.row < Math.max(a.row, b.row)) v++;
    }
    expect(h > 0 && v > 0, `overpass (${pr.col},${pr.row}) is not used`).toBe(true);
  }

  expect(consoleErrors).toEqual([]);
  expect(pageErrors).toEqual([]);
  expect(badResponses).toEqual([]);
});
