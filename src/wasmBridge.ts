import { projectWorldToScreen } from './camera';

export type GamePhase = 'playing' | 'complete';
export type AlertKind = 'none' | 'crossing' | 'capacity' | 'disconnected';

export interface ThemeInfo {
  id: number;
  slug: string;
  name: string;
}

export const THEMES: readonly ThemeInfo[] = [
  { id: 0, slug: 'hinoki-kaiten', name: 'Hinoki Kaiten' },
  { id: 1, slug: 'gift-factory', name: 'Gift Factory' },
] as const;

export interface LevelJsonEntry {
  id: number;
  slug: string;
  name: string;
  pack: string;
  theme: number;
  cols: number;
  rows: number;
  nodes: readonly (readonly [number, number, number])[];
}

export interface LevelsCatalog {
  version: number;
  themes: ThemeInfo[];
  levels: LevelJsonEntry[];
}

export interface NodeSnapshot {
  index: number;
  col: number;
  row: number;
  target: number;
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
  orientation: 'horizontal' | 'vertical';
  midWorldX: number;
  midWorldZ: number;
  midScreenX: number;
  midScreenY: number;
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
}

export interface SimSnapshot {
  frameCount: number;
  elapsedSec: number;
  levelId: number;
  levelName: string;
  phase: GamePhase;
  themeIndex: number;
  themeName: string;
  isAnimating: boolean;
  moves: number;
  undos: number;
  removals: number;
  undoDepth: number;
  satisfiedCount: number;
  totalNodes: number;
  totalEdges: number;
  activeBelts: number;
  componentCount: number;
  selectedNodeIdx: number;
  alertKind: AlertKind;
  gridCols: number;
  gridRows: number;
  cellSize: number;
  nodes: NodeSnapshot[];
  edges: EdgeSnapshot[];
  events: AudioEventCounters;
}

interface SimExports {
  memory: WebAssembly.Memory;
  _initialize?: () => void;
  sim_reset: () => void;
  sim_restart: () => void;
  sim_load_level: (idx: number) => void;
  sim_set_theme: (idx: number) => void;
  sim_step: (dt: number) => void;
  sim_tap_world: (wx: number, wz: number) => number;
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
  sim_custom_level_ptr: () => number;
  sim_custom_level_len: () => number;
  sim_load_custom_level: (nodeCount: number) => number;
}

const ALERT_MAP: AlertKind[] = ['none', 'crossing', 'capacity', 'disconnected'];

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
  private readonly customLevelPtr: number;
  private readonly customLevelLen: number;
  private activeLevelName = 'Kaiten Classic';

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
    this.customLevelPtr = this.exports.sim_custom_level_ptr();
    this.customLevelLen = this.exports.sim_custom_level_len();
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

  loadLevelFromJson(entry: LevelJsonEntry): boolean {
    const count = entry.nodes.length;
    if (4 + count * 3 > this.customLevelLen) return false;
    const buf = new Float32Array(this.exports.memory.buffer, this.customLevelPtr, this.customLevelLen);
    buf[0] = entry.id;
    buf[1] = entry.cols;
    buf[2] = entry.rows;
    buf[3] = count;
    for (let i = 0; i < count; i++) {
      const off = 4 + i * 3;
      buf[off + 0] = entry.nodes[i][0];
      buf[off + 1] = entry.nodes[i][1];
      buf[off + 2] = entry.nodes[i][2];
    }
    const ok = this.exports.sim_load_custom_level(count) !== 0;
    if (ok) {
      this.activeLevelName = entry.name || 'Kaiten Classic';
      this.setTheme(entry.theme ?? 0);
    }
    return ok;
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

  tapWorld(wx: number, wz: number): boolean {
    return this.exports.sim_tap_world(wx, wz) !== 0;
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

    const totalNodes = Math.round(s[11]);
    const totalEdges = Math.round(s[12]);
    const themeIdx = Math.round(s[4]);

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
      const proj = projectWorldToScreen(worldX, 0.08, worldZ, aspect);
      nodes.push({
        index: i,
        col,
        row,
        target,
        connected,
        remaining: Math.max(0, target - connected),
        satisfied: connected === target,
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
      const proj = projectWorldToScreen(midWorldX, 0.04, midWorldZ, aspect);
      edges.push({
        index: i,
        a,
        b,
        count,
        orientation,
        midWorldX,
        midWorldZ,
        midScreenX: proj.screenX,
        midScreenY: proj.screenY,
      });
    }

    return {
      frameCount: Math.round(s[0]),
      elapsedSec: s[1],
      levelId: Math.round(s[2]),
      levelName: this.activeLevelName,
      phase: Math.round(s[3]) === 1 ? 'complete' : 'playing',
      themeIndex: themeIdx,
      themeName: THEMES[themeIdx]?.name ?? 'Hinoki Kaiten',
      isAnimating: s[5] > 0.5,
      moves: Math.round(s[6]),
      undos: Math.round(s[7]),
      removals: Math.round(s[8]),
      undoDepth: Math.round(s[9]),
      satisfiedCount: Math.round(s[10]),
      totalNodes,
      totalEdges,
      activeBelts: Math.round(s[13]),
      componentCount: Math.round(s[14]),
      selectedNodeIdx: Math.round(s[15]),
      alertKind: ALERT_MAP[Math.round(s[16])] ?? 'none',
      gridCols: Math.round(s[17]),
      gridRows: Math.round(s[18]),
      cellSize: s[19],
      nodes,
      edges,
      events: {
        placeEvents: Math.round(s[20]),
        doubleEvents: Math.round(s[21]),
        removeEvents: Math.round(s[22]),
        blockedEvents: Math.round(s[23]),
        satisfyEvents: Math.round(s[24]),
        undoEvents: Math.round(s[25]),
        selectEvents: Math.round(s[26]),
        completeEvents: Math.round(s[27]),
      },
    };
  }
}
