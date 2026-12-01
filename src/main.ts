import './style.css';
import { unprojectScreenToPlane } from './camera';
import { SushiSoundscape, type AudioDiagnostics } from './audio/soundscape';
import { initPwaShell } from './pwa';
import { WebGPURaytracer, type RendererDiagnostics } from './renderer/webgpu';
import { WasmSimulation, type AudioEventCounters, type LevelsCatalog, type SimSnapshot } from './wasmBridge';

// Exact byte-size ABI parity with sim/engine.go (SceneFloats = 1600) and raytrace.wgsl (SceneData)
export const SCENE_BUFFER_BYTES = 1600 * 4;

interface GameTestBridge {
  ready: () => Promise<void>;
  getState: () => SimSnapshot & { audio: AudioDiagnostics; renderer: RendererDiagnostics };
  stepTicks: (ticks: number) => Promise<void>;
  cycleEdge: (nodeA: number, nodeB: number) => boolean;
  tapNode: (nodeIdx: number) => boolean;
  undo: () => boolean;
  reset: () => void;
}

declare global {
  interface Window {
    __GAME_TEST__?: GameTestBridge;
  }
}

function formatDuration(sec: number): string {
  const s = Math.max(0, Math.floor(sec));
  const m = Math.floor(s / 60);
  const rem = s % 60;
  return `${m}:${rem.toString().padStart(2, '0')}`;
}

async function loadLevelsCatalog(): Promise<LevelsCatalog | null> {
  try {
    const res = await fetch('./levels.json', { cache: 'no-cache' });
    if (!res.ok) return null;
    return (await res.json()) as LevelsCatalog;
  } catch {
    return null;
  }
}

async function bootstrap(): Promise<void> {
  initPwaShell();

  const canvas = document.getElementById('game-canvas') as HTMLCanvasElement | null;
  const fallbackEl = document.getElementById('webgpu-fallback');
  const progressText = document.getElementById('hud-progress');
  const movesText = document.getElementById('hud-moves');
  const alertToast = document.getElementById('hud-alert');
  const btnUndo = document.getElementById('btn-undo') as HTMLButtonElement | null;
  const btnReset = document.getElementById('btn-reset') as HTMLButtonElement | null;
  const btnMute = document.getElementById('btn-mute') as HTMLButtonElement | null;
  const victorySheet = document.getElementById('victory-sheet');
  const victoryMoves = document.getElementById('victory-moves');
  const victoryUndos = document.getElementById('victory-undos');
  const victoryTime = document.getElementById('victory-time');
  const btnPlayAgain = document.getElementById('btn-play-again') as HTMLButtonElement | null;

  if (!canvas) {
    throw new Error('Missing #game-canvas element');
  }

  let sim: WasmSimulation;
  let renderer: WebGPURaytracer;
  const sound = new SushiSoundscape();

  try {
    const [loadedSim, catalog] = await Promise.all([WasmSimulation.load('./game.wasm'), loadLevelsCatalog()]);
    sim = loadedSim;
    if (catalog && catalog.levels.length > 0) {
      sim.loadLevelFromJson(catalog.levels[0]);
    }
    renderer = await WebGPURaytracer.create(canvas, Math.max(SCENE_BUFFER_BYTES, sim.sceneByteLength));
  } catch (err) {
    if (fallbackEl) {
      fallbackEl.hidden = false;
      const detail = fallbackEl.querySelector('.fallback-detail');
      if (detail) {
        detail.textContent = err instanceof Error ? err.message : String(err);
      }
    }
    throw err;
  }

  const getAspect = (): number => {
    const rect = canvas.getBoundingClientRect();
    return Math.max(0.1, (rect.width || window.innerWidth) / Math.max(1, rect.height || window.innerHeight));
  };

  let lastEvents: AudioEventCounters = sim.getSnapshot(getAspect()).events;
  let rafId = 0;
  let frameInFlight = false;
  let needsRender = true;
  let lastTs = performance.now();
  let lastVictoryShown = false;

  const syncAudioAndHud = (snap: SimSnapshot): void => {
    // Trigger procedural audio on counter deltas
    if (snap.events.completeEvents > lastEvents.completeEvents) {
      sound.playComplete();
    } else {
      if (snap.events.doubleEvents > lastEvents.doubleEvents) sound.playDouble();
      else if (snap.events.placeEvents > lastEvents.placeEvents) sound.playPlace();
      if (snap.events.removeEvents > lastEvents.removeEvents) sound.playRemove();
      if (snap.events.blockedEvents > lastEvents.blockedEvents) sound.playBlocked();
      if (snap.events.satisfyEvents > lastEvents.satisfyEvents) sound.playSatisfy();
      if (snap.events.undoEvents > lastEvents.undoEvents) sound.playUndo();
      if (snap.events.selectEvents > lastEvents.selectEvents) sound.playSelect();
    }
    lastEvents = { ...snap.events };

    // Ultra-minimal HUD update
    if (progressText) {
      progressText.textContent = `${snap.satisfiedCount} / ${snap.totalNodes}`;
    }
    if (movesText) {
      movesText.textContent = `${snap.moves}`;
    }
    if (btnUndo) {
      btnUndo.disabled = snap.undoDepth <= 0;
    }

    if (alertToast) {
      if (snap.alertKind === 'crossing') {
        alertToast.textContent = 'Belts cannot cross';
        alertToast.classList.add('is-visible');
      } else if (snap.alertKind === 'capacity') {
        alertToast.textContent = 'Station is full';
        alertToast.classList.add('is-visible');
      } else if (snap.alertKind === 'disconnected') {
        alertToast.textContent = 'Connect all stations into 1 conveyor';
        alertToast.classList.add('is-visible');
      } else {
        alertToast.classList.remove('is-visible');
      }
    }

    if (victorySheet) {
      const showVictory = snap.phase === 'complete';
      if (showVictory && !lastVictoryShown) {
        if (victoryMoves) victoryMoves.textContent = String(snap.moves);
        if (victoryUndos) victoryUndos.textContent = String(snap.undos);
        if (victoryTime) victoryTime.textContent = formatDuration(snap.elapsedSec);
        victorySheet.hidden = false;
      } else if (!showVictory && lastVictoryShown) {
        victorySheet.hidden = true;
      }
      lastVictoryShown = showVictory;
    }
  };

  let pendingFlush: Promise<void> | null = null;
  let softTimer = 0;

  const cancelScheduled = (): void => {
    if (rafId) {
      cancelAnimationFrame(rafId);
      rafId = 0;
    }
    if (softTimer) {
      clearTimeout(softTimer);
      softTimer = 0;
    }
  };

  const renderOnce = async (): Promise<void> => {
    frameInFlight = true;
    try {
      const snap = sim.getSnapshot(getAspect());
      renderer.render(sim.sceneView(), snap.elapsedSec);
      syncAudioAndHud(snap);
      await renderer.flush();
    } finally {
      frameInFlight = false;
    }
  };

  const scheduleNext = (immediate: boolean): void => {
    if (document.hidden || rafId || softTimer) return;
    if (renderer.isSoftware && !immediate) {
      softTimer = window.setTimeout(() => {
        softTimer = 0;
        if (!document.hidden && !rafId) {
          rafId = requestAnimationFrame(tick);
        }
      }, 120);
    } else {
      rafId = requestAnimationFrame(tick);
    }
  };

  const wakeLoop = (): void => {
    needsRender = true;
    renderer.setIdleThrottled(false);
    if (softTimer) {
      clearTimeout(softTimer);
      softTimer = 0;
    }
    if (!rafId && !document.hidden) {
      lastTs = performance.now();
      scheduleNext(true);
    }
  };

  const syncHudImmediate = (): void => {
    syncAudioAndHud(sim.getSnapshot(getAspect()));
  };

  const tick = (now: number): void => {
    rafId = 0;
    if (document.hidden) return;
    if (frameInFlight) {
      scheduleNext(false);
      return;
    }

    const dt = Math.min(0.05, Math.max(0.001, (now - lastTs) / 1000));
    lastTs = now;

    const animating = sim.isAnimating();
    if (animating || needsRender) {
      needsRender = false;
      sim.step(dt);
      pendingFlush = renderOnce().then(() => {
        if (!document.hidden && (sim.isAnimating() || needsRender)) {
          renderer.setIdleThrottled(false);
          scheduleNext(needsRender);
        } else if (!sim.isAnimating() && !needsRender) {
          renderer.setIdleThrottled(true);
        }
      });
    } else {
      renderer.setIdleThrottled(true);
    }
  };

  renderer.setOnDeviceRecovered(() => wakeLoop());

  // ---------------------------------------------------------------------------
  // Hybrid Mobile Pointer/Touch Controls (Drag/Swipe + Tap-to-Tap + Tap-Belt)
  // ---------------------------------------------------------------------------
  let activePointerId: number | null = null;
  let draggingNode = false;

  const eventToWorld = (ev: PointerEvent): { wx: number; wz: number } | null => {
    const rect = canvas.getBoundingClientRect();
    const u = (ev.clientX - rect.left) / Math.max(1, rect.width);
    const v = (ev.clientY - rect.top) / Math.max(1, rect.height);
    return unprojectScreenToPlane(u, v, getAspect(), 0.04);
  };

  canvas.addEventListener('pointerdown', (ev) => {
    if (activePointerId !== null) return;
    ev.preventDefault();
    sound.unlock();
    activePointerId = ev.pointerId;
    canvas.setPointerCapture?.(ev.pointerId);

    const w = eventToWorld(ev);
    if (!w) return;
    const nodeIdx = sim.beginDrag(w.wx, w.wz);
    draggingNode = nodeIdx >= 0;
    syncHudImmediate();
    wakeLoop();
  });

  canvas.addEventListener('pointermove', (ev) => {
    if (ev.pointerId !== activePointerId || !draggingNode) return;
    ev.preventDefault();
    const w = eventToWorld(ev);
    if (!w) return;
    sim.updateDrag(w.wx, w.wz);
    wakeLoop();
  });

  const finishPointer = (ev: PointerEvent): void => {
    if (ev.pointerId !== activePointerId) return;
    ev.preventDefault();
    activePointerId = null;
    const wasDrag = draggingNode;
    draggingNode = false;

    const w = eventToWorld(ev);
    if (w) {
      if (wasDrag) {
        sim.endDrag(w.wx, w.wz);
      } else {
        sim.tapWorld(w.wx, w.wz);
      }
      syncHudImmediate();
      wakeLoop();
    }
  };

  canvas.addEventListener('pointerup', finishPointer);
  canvas.addEventListener('pointercancel', finishPointer);

  // Minimal HUD actions
  btnUndo?.addEventListener('click', () => {
    sound.unlock();
    sim.undo();
    syncHudImmediate();
    wakeLoop();
  });

  btnReset?.addEventListener('click', () => {
    sound.unlock();
    sim.reset();
    syncHudImmediate();
    wakeLoop();
  });

  btnPlayAgain?.addEventListener('click', () => {
    sound.unlock();
    sim.reset();
    syncHudImmediate();
    wakeLoop();
  });

  btnMute?.addEventListener('click', () => {
    const next = !sound.isMuted();
    sound.setMuted(next);
    btnMute.setAttribute('aria-pressed', String(next));
    btnMute.textContent = next ? '🔇' : '🔊';
  });

  window.addEventListener('resize', () => {
    renderer.resize();
    wakeLoop();
  });

  document.addEventListener('visibilitychange', () => {
    if (!document.hidden) {
      renderer.resize();
      wakeLoop();
    } else {
      cancelScheduled();
    }
  });

  // Initial synchronous frame
  sim.step(1 / 60);
  await renderOnce();
  wakeLoop();

  // Autonomous E2E Playtest Bridge (Spec 02)
  window.__GAME_TEST__ = {
    ready: async () => {
      if (pendingFlush) await pendingFlush;
      await renderer.flush();
    },
    getState: () => ({
      ...sim.getSnapshot(getAspect()),
      audio: sound.getDiagnostics(),
      renderer: renderer.getDiagnostics(),
    }),
    stepTicks: async (ticks: number) => {
      cancelScheduled();
      if (pendingFlush) {
        await pendingFlush;
      }
      const count = Math.max(1, Math.floor(ticks));
      for (let i = 0; i < count; i++) {
        sim.step(1 / 60);
      }
      await renderOnce();
    },
    cycleEdge: (nodeA: number, nodeB: number) => {
      const ok = sim.cycleEdge(nodeA, nodeB);
      syncHudImmediate();
      wakeLoop();
      return ok;
    },
    tapNode: (nodeIdx: number) => {
      const ok = sim.tapNode(nodeIdx);
      syncHudImmediate();
      wakeLoop();
      return ok;
    },
    undo: () => {
      const ok = sim.undo();
      syncHudImmediate();
      wakeLoop();
      return ok;
    },
    reset: () => {
      sim.reset();
      syncHudImmediate();
      wakeLoop();
    },
  };
}

void bootstrap();
