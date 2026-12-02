import { projectWorldToScreen } from './camera';

export type GameMode = 'campaign' | 'daily' | 'random' | 'custom';
export type GamePhase = 'playing' | 'complete';
export type AlertKind = 'none' | 'crossing' | 'capacity' | 'disconnected' | 'port_closed';
export type PropKind = 'roadblock' | 'passthrough';

export const MECH_MASK = {
  NONE: 0,
  LIMITLESS: 1 << 0,
  ROADBLOCK: 1 << 1,
  DIRECTIONAL: 1 << 2,
  PASSTHROUGH: 1 << 3,
} as const;

export interface ThemeInfo {
  id: number;
  slug: string;
  name: string;
  worldName: string;
  subtitle: string;
  travelerName: string;
  victoryTitle: string;
  victorySub: string;
  accent: string;
  swatch: string;
}

export const THEMES: readonly ThemeInfo[] = [
  {
    id: 0,
    slug: 'wood-sushi',
    name: 'Wood + Sushi',
    worldName: 'Hinoki Kitchen',
    subtitle: 'Oiled cypress counter & gliding sushi',
    travelerName: 'Sushi',
    victoryTitle: 'Kitchen Connected',
    victorySub: 'Every plate linked on one smooth kaiten belt.',
    accent: '#eb5838',
    swatch: 'linear-gradient(135deg, #d1ab78, #eb5838)',
  },
  {
    id: 1,
    slug: 'water-fish',
    name: 'Water + Fish',
    worldName: 'Koi Lagoon',
    subtitle: 'Sparkling turquoise canals & swimming koi',
    travelerName: 'Koi',
    victoryTitle: 'Lagoon Linked',
    victorySub: 'All stepping stones joined into one flowing waterway.',
    accent: '#239cb8',
    swatch: 'linear-gradient(135deg, #2490ad, #f57533)',
  },
  {
    id: 2,
    slug: 'roads-cars',
    name: 'Roads + Cars',
    worldName: 'Metro Loops',
    subtitle: 'City avenues, roundabouts & cruising cars',
    travelerName: 'Traffic',
    victoryTitle: 'City Connected',
    victorySub: 'Every roundabout flowing smoothly across town.',
    accent: '#f59e24',
    swatch: 'linear-gradient(135deg, #3c424d, #f59e24)',
  },
  {
    id: 3,
    slug: 'factory-packages',
    name: 'Factory + Packages',
    worldName: 'Parcel Works',
    subtitle: 'Steel conveyor rollers & wrapped packages',
    travelerName: 'Parcels',
    victoryTitle: 'Factory Online',
    victorySub: 'All workstations humming on one unified conveyor line.',
    accent: '#e6582e',
    swatch: 'linear-gradient(135deg, #6e6c64, #f2bf38)',
  },
] as const;

export interface CampaignLevelMeta {
  id: number;
  world: number;
  indexInWorld: number;
  name: string;
  cols: number;
  rows: number;
  theme: number;
  mechMask: number;
  tag?: string;
}

const LEVEL_NAMES: readonly (readonly string[])[] = [
  [
    'First Bite',
    'Endless Plate',
    'Bamboo Counter',
    'Salmon Run',
    'Chef’s Counter',
    'Bonsai Barrier',
    'Corner Seating',
    'Lantern Rush',
    'Overpass Bar',
    'Grand Omakase',
  ],
  [
    'Quiet Pond',
    'River Stone',
    'Lily Channel',
    'Mossy Reef',
    'Lotus Basin',
    'Endless Current',
    'Harbor Gates',
    'Tidal Crossing',
    'Canal Aqueduct',
    'Grand Lagoon',
  ],
  [
    'Side Street',
    'One-Way Turn',
    'Corner Plaza',
    'Taxi Lane',
    'Midtown Loop',
    'Roadworks',
    'Freeway Hub',
    'Rush Hour',
    'Skyway Ramp',
    'Grand Metro',
  ],
  [
    'Packing Desk',
    'First Overpass',
    'Parcel Bridge',
    'Sorting Line',
    'Twin Gantry',
    'Cargo Crates',
    'Chute Gates',
    'Express Depot',
    'Endless Belt',
    'Grand Factory',
  ],
];

const LEVEL_SPECS: readonly (readonly [number, number, string?])[] = [
  // Track 0: Wood + Sushi | Signature: Limitless (∞)
  [4, MECH_MASK.NONE, 'Plain Warmup'],
  [5, MECH_MASK.LIMITLESS, 'New: ∞ Limitless'],
  [5, MECH_MASK.LIMITLESS],
  [6, MECH_MASK.LIMITLESS],
  [7, MECH_MASK.LIMITLESS, 'Track Peak'],
  [7, MECH_MASK.LIMITLESS | MECH_MASK.ROADBLOCK, '+ Roadblocks'],
  [8, MECH_MASK.LIMITLESS | MECH_MASK.DIRECTIONAL, '+ Limited Ports'],
  [8, MECH_MASK.LIMITLESS | MECH_MASK.ROADBLOCK | MECH_MASK.DIRECTIONAL],
  [9, MECH_MASK.LIMITLESS | MECH_MASK.ROADBLOCK | MECH_MASK.PASSTHROUGH],
  [10, MECH_MASK.LIMITLESS | MECH_MASK.ROADBLOCK | MECH_MASK.DIRECTIONAL | MECH_MASK.PASSTHROUGH, 'Max · All 4'],
  // Track 1: Water + Fish | Signature: Roadblocks (🧱)
  [4, MECH_MASK.NONE, 'Plain Warmup'],
  [5, MECH_MASK.ROADBLOCK, 'New: Roadblocks'],
  [5, MECH_MASK.ROADBLOCK],
  [6, MECH_MASK.ROADBLOCK],
  [7, MECH_MASK.ROADBLOCK, 'Track Peak'],
  [7, MECH_MASK.ROADBLOCK | MECH_MASK.LIMITLESS, '+ ∞ Limitless'],
  [8, MECH_MASK.ROADBLOCK | MECH_MASK.DIRECTIONAL, '+ Limited Ports'],
  [8, MECH_MASK.ROADBLOCK | MECH_MASK.LIMITLESS | MECH_MASK.DIRECTIONAL],
  [9, MECH_MASK.ROADBLOCK | MECH_MASK.LIMITLESS | MECH_MASK.PASSTHROUGH],
  [10, MECH_MASK.LIMITLESS | MECH_MASK.ROADBLOCK | MECH_MASK.DIRECTIONAL | MECH_MASK.PASSTHROUGH, 'Max · All 4'],
  // Track 2: Roads + Cars | Signature: Limited Ports (🧭)
  [4, MECH_MASK.NONE, 'Plain Warmup'],
  [5, MECH_MASK.DIRECTIONAL, 'New: Limited Ports'],
  [5, MECH_MASK.DIRECTIONAL],
  [6, MECH_MASK.DIRECTIONAL],
  [7, MECH_MASK.DIRECTIONAL, 'Track Peak'],
  [7, MECH_MASK.DIRECTIONAL | MECH_MASK.ROADBLOCK, '+ Roadblocks'],
  [8, MECH_MASK.DIRECTIONAL | MECH_MASK.LIMITLESS, '+ ∞ Limitless'],
  [8, MECH_MASK.DIRECTIONAL | MECH_MASK.ROADBLOCK | MECH_MASK.LIMITLESS],
  [9, MECH_MASK.DIRECTIONAL | MECH_MASK.ROADBLOCK | MECH_MASK.PASSTHROUGH],
  [10, MECH_MASK.LIMITLESS | MECH_MASK.ROADBLOCK | MECH_MASK.DIRECTIONAL | MECH_MASK.PASSTHROUGH, 'Max · All 4'],
  // Track 3: Factory + Packages | Signature: Overpass Bridges (🌉)
  [4, MECH_MASK.NONE, 'Plain Warmup'],
  [5, MECH_MASK.PASSTHROUGH, 'New: Overpass'],
  [5, MECH_MASK.PASSTHROUGH],
  [6, MECH_MASK.PASSTHROUGH],
  [7, MECH_MASK.PASSTHROUGH, 'Track Peak'],
  [7, MECH_MASK.PASSTHROUGH | MECH_MASK.ROADBLOCK, '+ Roadblocks'],
  [8, MECH_MASK.PASSTHROUGH | MECH_MASK.DIRECTIONAL, '+ Limited Ports'],
  [8, MECH_MASK.PASSTHROUGH | MECH_MASK.ROADBLOCK | MECH_MASK.DIRECTIONAL],
  [9, MECH_MASK.PASSTHROUGH | MECH_MASK.ROADBLOCK | MECH_MASK.LIMITLESS],
  [10, MECH_MASK.LIMITLESS | MECH_MASK.ROADBLOCK | MECH_MASK.DIRECTIONAL | MECH_MASK.PASSTHROUGH, 'Max · All 4'],
];

export const CAMPAIGN_LEVELS: readonly CampaignLevelMeta[] = LEVEL_SPECS.map(([size, mechMask, tag], idx) => {
  const world = Math.floor(idx / 10);
  const indexInWorld = idx % 10;
  return {
    id: idx,
    world,
    indexInWorld,
    name: LEVEL_NAMES[world][indexInWorld],
    cols: size,
    rows: size,
    theme: world,
    mechMask,
    tag,
  };
});

export function formatMechanicBadges(mask: number): string[] {
  const out: string[] = [];
  if (mask & MECH_MASK.LIMITLESS) out.push('∞');
  if (mask & MECH_MASK.ROADBLOCK) out.push('🧱');
  if (mask & MECH_MASK.DIRECTIONAL) out.push('🧭');
  if (mask & MECH_MASK.PASSTHROUGH) out.push('🌉');
  return out;
}

export interface NodeSnapshot {
  index: number;
  col: number;
  row: number;
  target: number;
  limitless: boolean;
  dirMask: number;
  connected: number;
  remaining: number;
  satisfied: boolean;
  isolated: boolean;
  selected: boolean;
  worldX: number;
  worldZ: number;
  screenX: number;
  screenY: number;
}

export interface EdgeSnapshot {
  index: number;
  a: number;
  b: number;
  count: number;
  solutionCount: number;
  portBlocked: boolean;
  hasPassthrough: boolean;
  orientation: 'horizontal' | 'vertical';
  midWorldX: number;
  midWorldZ: number;
  midScreenX: number;
  midScreenY: number;
}

export interface PropSnapshot {
  index: number;
  col: number;
  row: number;
  kind: PropKind;
  hasH: boolean;
  hasV: boolean;
  worldX: number;
  worldZ: number;
  screenX: number;
  screenY: number;
}

export interface AudioEventCounters {
  placeEvents: number;
  doubleEvents: number;
  removeEvents: number;
  blockedEvents: number;
  satisfyEvents: number;
  undoEvents: number;
  selectEvents: number;
  completeEvents: number;
  bounceEvents: number;
}

export interface SimSnapshot {
  frameCount: number;
  elapsedSec: number;
  mode: GameMode;
  levelId: number;
  worldIndex: number;
  mechMask: number;
  seed: number;
  levelName: string;
  phase: GamePhase;
  themeIndex: number;
  themeName: string;
  isAnimating: boolean;
  undoDepth: number;
  satisfiedCount: number;
  totalNodes: number;
  totalEdges: number;
  totalProps: number;
  activeBelts: number;
  componentCount: number;
  selectedNodeIdx: number;
  hoveredNodeIdx: number;
  hoveredEdgeIdx: number;
  alertKind: AlertKind;
  gridCols: number;
  gridRows: number;
  nodes: NodeSnapshot[];
  edges: EdgeSnapshot[];
  props: PropSnapshot[];
  events: AudioEventCounters;
}

interface SimExports {
  memory: WebAssembly.Memory;
  _initialize?: () => void;
  sim_reset: () => void;
  sim_restart: () => void;
  sim_load_campaign: (idx: number) => void;
  sim_load_classic: () => void;
  sim_load_daily: (dateKey: number) => void;
  sim_load_random: (seed: number, diffTier: number, themeIdx: number) => void;
  sim_load_custom: (seed: number, cols: number, rows: number, themeIdx: number, mechMask: number) => void;
  sim_set_theme: (idx: number) => void;
  sim_step: (dt: number) => void;
  sim_tap_world: (wx: number, wz: number, allowEmpty: number) => number;
  sim_right_click_world: (wx: number, wz: number) => number;
  sim_hover_world: (wx: number, wz: number) => number;
  sim_tap_node: (idx: number) => number;
  sim_cycle_edge: (nodeA: number, nodeB: number) => number;
  sim_begin_drag: (wx: number, wz: number) => number;
  sim_update_drag: (wx: number, wz: number) => number;
  sim_end_drag: (wx: number, wz: number) => number;
  sim_undo: () => number;
  sim_scene_ptr: () => number;
  sim_scene_len: () => number;
  sim_state_ptr: () => number;
  sim_state_len: () => number;
  sim_nodes_ptr: () => number;
  sim_nodes_len: () => number;
  sim_edges_ptr: () => number;
  sim_edges_len: () => number;
  sim_props_ptr: () => number;
  sim_props_len: () => number;
}

const MODE_MAP: GameMode[] = ['campaign', 'daily', 'random', 'custom'];
const ALERT_MAP: AlertKind[] = ['none', 'crossing', 'capacity', 'disconnected', 'port_closed'];

export class WasmSimulation {
  private readonly exports: SimExports;
  private readonly scenePtr: number;
  private readonly sceneLen: number;
  private readonly statePtr: number;
  private readonly stateLen: number;
  private readonly nodesPtr: number;
  private readonly nodesLen: number;
  private readonly edgesPtr: number;
  private readonly edgesLen: number;
  private readonly propsPtr: number;
  private readonly propsLen: number;
  private activeLabel = 'First Bite';

  private constructor(exports: SimExports) {
    this.exports = exports;
    this.exports._initialize?.();
    this.exports.sim_reset();
    this.scenePtr = this.exports.sim_scene_ptr();
    this.sceneLen = this.exports.sim_scene_len();
    this.statePtr = this.exports.sim_state_ptr();
    this.stateLen = this.exports.sim_state_len();
    this.nodesPtr = this.exports.sim_nodes_ptr();
    this.nodesLen = this.exports.sim_nodes_len();
    this.edgesPtr = this.exports.sim_edges_ptr();
    this.edgesLen = this.exports.sim_edges_len();
    this.propsPtr = this.exports.sim_props_ptr();
    this.propsLen = this.exports.sim_props_len();
  }

  static async load(url = './game.wasm'): Promise<WasmSimulation> {
    let memoryRef: WebAssembly.Memory | null = null;
    const decoder = new TextDecoder();

    const imports: WebAssembly.Imports = {
      wasi_snapshot_preview1: {
        fd_write: (fd: number, iovsPtr: number, iovsLen: number, nwrittenPtr: number): number => {
          if (!memoryRef) return 0;
          const view = new DataView(memoryRef.buffer);
          let total = 0;
          let text = '';
          for (let i = 0; i < iovsLen; i++) {
            const ptr = view.getUint32(iovsPtr + i * 8, true);
            const len = view.getUint32(iovsPtr + i * 8 + 4, true);
            text += decoder.decode(new Uint8Array(memoryRef.buffer, ptr, len));
            total += len;
          }
          if (text.trim().length > 0) {
            if (fd === 2) console.error('[wasm]', text.trimEnd());
            else console.log('[wasm]', text.trimEnd());
          }
          view.setUint32(nwrittenPtr, total, true);
          return 0;
        },
        random_get: (bufPtr: number, bufLen: number): number => {
          if (!memoryRef) return 0;
          const slice = new Uint8Array(memoryRef.buffer, bufPtr, bufLen);
          crypto.getRandomValues(slice);
          return 0;
        },
        proc_exit: (code: number): void => {
          throw new Error(`WASM proc_exit(${code})`);
        },
      },
    };

    const response = await fetch(url);
    if (!response.ok) {
      throw new Error(`Failed to fetch ${url}: HTTP ${response.status}`);
    }

    let instance: WebAssembly.Instance;
    if (typeof WebAssembly.instantiateStreaming === 'function') {
      try {
        const streamed = await WebAssembly.instantiateStreaming(response.clone(), imports);
        instance = streamed.instance;
      } catch {
        const bytes = await response.arrayBuffer();
        const fallback = await WebAssembly.instantiate(bytes, imports);
        instance = fallback.instance;
      }
    } else {
      const bytes = await response.arrayBuffer();
      const instantiated = await WebAssembly.instantiate(bytes, imports);
      instance = instantiated.instance;
    }

    const exports = instance.exports as unknown as SimExports;
    memoryRef = exports.memory;
    return new WasmSimulation(exports);
  }

  get sceneByteLength(): number {
    return this.sceneLen * 4;
  }

  loadCampaign(index: number, themeOverride: number | null = null): void {
    const clamped = Math.max(0, Math.min(CAMPAIGN_LEVELS.length - 1, Math.floor(index)));
    this.exports.sim_load_campaign(clamped);
    this.activeLabel = CAMPAIGN_LEVELS[clamped]?.name ?? `Level ${clamped + 1}`;
    if (themeOverride !== null) {
      this.setTheme(themeOverride);
    }
  }

  loadClassicReference(themeOverride: number | null = null): void {
    this.exports.sim_load_classic();
    this.activeLabel = 'Original 9×9 Classic';
    if (themeOverride !== null) {
      this.setTheme(themeOverride);
    }
  }

  loadDaily(dateKey: number, label: string, themeOverride: number | null = null): void {
    this.exports.sim_load_daily(dateKey >>> 0);
    this.activeLabel = `Daily · ${label}`;
    if (themeOverride !== null) {
      this.setTheme(themeOverride);
    }
  }

  loadRandom(seed: number, diffTier: number, themeIdx: number): void {
    const s = Math.max(1, Math.floor(seed)) >>> 0;
    this.exports.sim_load_random(s, Math.max(0, Math.min(3, Math.floor(diffTier))), Math.floor(themeIdx));
    this.activeLabel = `Random #${s}`;
  }

  loadCustom(opts: { seed: number; cols: number; rows: number; theme: number; mechMask: number }): void {
    const s = Math.max(1, Math.floor(opts.seed)) >>> 0;
    const c = Math.max(4, Math.min(10, Math.floor(opts.cols)));
    const r = Math.max(4, Math.min(10, Math.floor(opts.rows)));
    const t = Math.max(0, Math.min(THEMES.length - 1, Math.floor(opts.theme)));
    this.exports.sim_load_custom(s, c, r, t, (opts.mechMask >>> 0) & 0x0f);
    this.activeLabel = `Custom ${c}×${r}`;
  }

  reset(): void {
    this.exports.sim_restart();
  }

  setTheme(idx: number): void {
    this.exports.sim_set_theme(Math.max(0, Math.min(THEMES.length - 1, Math.floor(idx))));
  }

  step(dt: number): void {
    this.exports.sim_step(dt);
  }

  tapWorld(wx: number, wz: number, allowEmptyCorridor: boolean): boolean {
    return this.exports.sim_tap_world(wx, wz, allowEmptyCorridor ? 1 : 0) !== 0;
  }

  rightClickWorld(wx: number, wz: number): boolean {
    return this.exports.sim_right_click_world(wx, wz) !== 0;
  }

  hoverWorld(wx: number, wz: number): boolean {
    return this.exports.sim_hover_world(wx, wz) !== 0;
  }

  tapNode(idx: number): boolean {
    return this.exports.sim_tap_node(idx) !== 0;
  }

  cycleEdge(nodeA: number, nodeB: number): boolean {
    return this.exports.sim_cycle_edge(nodeA, nodeB) !== 0;
  }

  beginDrag(wx: number, wz: number): number {
    return this.exports.sim_begin_drag(wx, wz);
  }

  updateDrag(wx: number, wz: number): number {
    return this.exports.sim_update_drag(wx, wz);
  }

  endDrag(wx: number, wz: number): boolean {
    return this.exports.sim_end_drag(wx, wz) !== 0;
  }

  undo(): boolean {
    return this.exports.sim_undo() !== 0;
  }

  isAnimating(): boolean {
    const view = new Float32Array(this.exports.memory.buffer, this.statePtr + 5 * 4, 1);
    return view[0] > 0.5;
  }

  sceneView(): Float32Array {
    return new Float32Array(this.exports.memory.buffer, this.scenePtr, this.sceneLen);
  }

  getSnapshot(aspect: number): SimSnapshot {
    const s = new Float32Array(this.exports.memory.buffer, this.statePtr, this.stateLen);
    const nBuf = new Float32Array(this.exports.memory.buffer, this.nodesPtr, this.nodesLen);
    const eBuf = new Float32Array(this.exports.memory.buffer, this.edgesPtr, this.edgesLen);
    const pBuf = new Float32Array(this.exports.memory.buffer, this.propsPtr, this.propsLen);

    const totalNodes = Math.round(s[11]);
    const totalEdges = Math.round(s[12]);
    const totalProps = Math.round(s[19]);
    const themeIdx = Math.round(s[4]);
    const mode = MODE_MAP[Math.round(s[6])] ?? 'campaign';

    const nodes: NodeSnapshot[] = [];
    for (let i = 0; i < totalNodes; i++) {
      const off = i * 8;
      const col = Math.round(nBuf[off + 0]);
      const row = Math.round(nBuf[off + 1]);
      const target = Math.round(nBuf[off + 2]);
      const connected = Math.round(nBuf[off + 3]);
      const worldX = nBuf[off + 4];
      const worldZ = nBuf[off + 5];
      const flags = Math.round(nBuf[off + 6]);
      const dirMask = Math.round(nBuf[off + 7]);
      const limitless = (flags & 32) !== 0;
      const proj = projectWorldToScreen(worldX, 0.08, worldZ, aspect);
      nodes.push({
        index: i,
        col,
        row,
        target,
        limitless,
        dirMask,
        connected,
        remaining: limitless ? 0 : Math.max(0, target - connected),
        satisfied: (flags & 2) !== 0,
        isolated: (flags & 4) !== 0,
        selected: (flags & 1) !== 0,
        worldX,
        worldZ,
        screenX: proj.screenX,
        screenY: proj.screenY,
      });
    }

    const edges: EdgeSnapshot[] = [];
    for (let i = 0; i < totalEdges; i++) {
      const off = i * 8;
      const a = Math.round(eBuf[off + 0]);
      const b = Math.round(eBuf[off + 1]);
      const count = Math.round(eBuf[off + 2]);
      const orientation = Math.round(eBuf[off + 3]) === 0 ? 'horizontal' : 'vertical';
      const midWorldX = eBuf[off + 4];
      const midWorldZ = eBuf[off + 5];
      const solutionCount = Math.round(eBuf[off + 6]);
      const eflags = Math.round(eBuf[off + 7]);
      const proj = projectWorldToScreen(midWorldX, 0.04, midWorldZ, aspect);
      edges.push({
        index: i,
        a,
        b,
        count,
        solutionCount,
        portBlocked: (eflags & 4) !== 0,
        hasPassthrough: (eflags & 2) !== 0,
        orientation,
        midWorldX,
        midWorldZ,
        midScreenX: proj.screenX,
        midScreenY: proj.screenY,
      });
    }

    const props: PropSnapshot[] = [];
    for (let i = 0; i < totalProps; i++) {
      const off = i * 8;
      const col = Math.round(pBuf[off + 0]);
      const row = Math.round(pBuf[off + 1]);
      const kind: PropKind = Math.round(pBuf[off + 2]) === 2 ? 'passthrough' : 'roadblock';
      const pflags = Math.round(pBuf[off + 3]);
      const worldX = pBuf[off + 4];
      const worldZ = pBuf[off + 5];
      const proj = projectWorldToScreen(worldX, 0.06, worldZ, aspect);
      props.push({
        index: i,
        col,
        row,
        kind,
        hasH: (pflags & 1) !== 0,
        hasV: (pflags & 2) !== 0,
        worldX,
        worldZ,
        screenX: proj.screenX,
        screenY: proj.screenY,
      });
    }

    const seedLo = Math.round(s[30]) & 0xffff;
    const seedHi = Math.round(s[31]) & 0xffff;
    const seed = ((seedHi << 16) | seedLo) >>> 0;

    return {
      frameCount: Math.round(s[0]),
      elapsedSec: s[1],
      mode,
      levelId: Math.round(s[2]),
      worldIndex: Math.round(s[7]),
      mechMask: Math.round(s[8]),
      seed,
      levelName: this.activeLabel,
      phase: Math.round(s[3]) === 1 ? 'complete' : 'playing',
      themeIndex: themeIdx,
      themeName: THEMES[themeIdx]?.name ?? 'Wood + Sushi',
      isAnimating: s[5] > 0.5,
      undoDepth: Math.round(s[9]),
      satisfiedCount: Math.round(s[10]),
      totalNodes,
      totalEdges,
      totalProps,
      activeBelts: Math.round(s[13]),
      componentCount: Math.round(s[14]),
      selectedNodeIdx: Math.round(s[15]),
      hoveredNodeIdx: Math.round(s[28]),
      hoveredEdgeIdx: Math.round(s[29]),
      alertKind: ALERT_MAP[Math.round(s[16])] ?? 'none',
      gridCols: Math.round(s[17]),
      gridRows: Math.round(s[18]),
      nodes,
      edges,
      props,
      events: {
        placeEvents: Math.round(s[20]),
        doubleEvents: Math.round(s[21]),
        removeEvents: Math.round(s[22]),
        blockedEvents: Math.round(s[23]),
        satisfyEvents: Math.round(s[24]),
        undoEvents: Math.round(s[25]),
        selectEvents: Math.round(s[26]),
        completeEvents: Math.round(s[27]),
        bounceEvents: Math.round(s[32] ?? 0),
      },
    };
  }
}
