import './style.css';
import { unprojectScreenToPlane } from './camera';
import { SushiSoundscape, type AudioDiagnostics } from './audio/soundscape';
import { initPwaShell } from './pwa';
import { WebGPURaytracer, type RendererDiagnostics } from './renderer/webgpu';
import {
  getTodayDailyInfo,
  loadProgress,
  markCampaignComplete,
  markDailyComplete,
  nextUncompletedCampaignId,
  saveProgress,
  type ChillProgress,
  type DailyDateInfo,
} from './storage';
import { SheetManager } from './ui/sheets';
import {
  CAMPAIGN_LEVELS,
  formatMechanicBadges,
  THEMES,
  WasmSimulation,
  type AudioEventCounters,
  type SimSnapshot,
} from './wasmBridge';

// Exact byte-size ABI parity with sim/engine.go (SceneFloats = 1920) and raytrace.wgsl (SceneData)
export const SCENE_BUFFER_BYTES = 1920 * 4;

type ScreenMode = 'menu' | 'playing';

interface GameTestBridge {
  ready: () => Promise<void>;
  getState: () => SimSnapshot & {
    screen: ScreenMode;
    progress: ChillProgress;
    audio: AudioDiagnostics;
    renderer: RendererDiagnostics;
  };
  stepTicks: (ticks: number) => Promise<void>;
  openMenu: () => void;
  loadCampaign: (idx: number) => void;
  loadClassic: () => void;
  loadDaily: (dateKey?: number) => void;
  loadRandom: (seed: number, diffTier: number, themeIdx: number) => void;
  loadCustom: (opts: { seed: number; cols: number; rows: number; theme: number; mechMask: number }) => void;
  setTheme: (idx: number) => void;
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

async function bootstrap(): Promise<void> {
  initPwaShell();

  const appEl = document.getElementById('app');
  const canvas = document.getElementById('game-canvas') as HTMLCanvasElement | null;
  const fallbackEl = document.getElementById('webgpu-fallback');

  // Start Menu elements
  const startMenuEl = document.getElementById('overlay-start-menu');
  const menuProgressPill = document.getElementById('menu-progress-pill');
  const menuContinueBadge = document.getElementById('menu-continue-badge');
  const menuContinueTitle = document.getElementById('menu-continue-title');
  const menuContinueSub = document.getElementById('menu-continue-sub');
  const menuDailySub = document.getElementById('menu-daily-sub');
  const menuDailyArchiveSub = document.getElementById('menu-daily-archive-sub');

  // Chill Gameplay HUD elements (zero points, zero timers, zero move counters!)
  const hudTopEl = document.getElementById('hud-top');
  const hudBottomEl = document.getElementById('hud-bottom');
  const hudLevelTitle = document.getElementById('hud-level-title');
  const hudLevelSub = document.getElementById('hud-level-sub');
  const hudProgress = document.getElementById('hud-progress');
  const hudAlert = document.getElementById('hud-alert');
  const btnMenuBack = document.getElementById('btn-menu-back');
  const btnHudSettings = document.getElementById('btn-hud-settings');
  const btnUndo = document.getElementById('btn-undo') as HTMLButtonElement | null;
  const btnReset = document.getElementById('btn-reset') as HTMLButtonElement | null;
  const btnMute = document.getElementById('btn-mute') as HTMLButtonElement | null;

  // Chill Victory Sheet elements
  const victorySheet = document.getElementById('victory-sheet');
  const victoryTitle = document.getElementById('victory-title');
  const victorySub = document.getElementById('victory-sub');
  const btnVictoryNext = document.getElementById('btn-victory-next') as HTMLButtonElement | null;
  const btnVictoryReplay = document.getElementById('btn-victory-replay') as HTMLButtonElement | null;
  const btnVictoryMenu = document.getElementById('btn-victory-menu') as HTMLButtonElement | null;

  if (!canvas) {
    throw new Error('Missing #game-canvas element');
  }

  let progress: ChillProgress = loadProgress();
  const sound = new SushiSoundscape();
  sound.setMuted(progress.muted);
  sound.setHapticsEnabled(progress.haptics);
  sound.setSfxEnabled(progress.sfx);
  sound.setAmbientEnabled(progress.ambient);
  sound.setBounceEnabled(progress.bounceSfx);

  let sim: WasmSimulation;
  let renderer: WebGPURaytracer;

  try {
    sim = await WasmSimulation.load('./game.wasm');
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

  let screen: ScreenMode = 'menu';
  let activeDailyIso: string | null = null;
  let lastEvents: AudioEventCounters = sim.getSnapshot(getAspect()).events;
  let rafId = 0;
  let softTimer = 0;
  let frameInFlight = false;
  let needsRender = true;
  let lastTs = performance.now();
  let lastVictoryShown = false;
  let pendingFlush: Promise<void> | null = null;

  const updateMuteIcon = (): void => {
    if (!btnMute) return;
    btnMute.setAttribute('aria-pressed', String(progress.muted));
    btnMute.textContent = progress.muted ? '🔇' : '🔊';
  };
  updateMuteIcon();

  const refreshStartMenuCopy = (): void => {
    const doneCount = progress.completedCampaignIds.filter((id) => id >= 0 && id < CAMPAIGN_LEVELS.length).length;
    if (menuProgressPill) {
      menuProgressPill.textContent = `4 WORLDS · ${doneCount} / ${CAMPAIGN_LEVELS.length} COMPLETED`;
    }
    const nextId = nextUncompletedCampaignId(progress, CAMPAIGN_LEVELS.length);
    const nextLv = CAMPAIGN_LEVELS[nextId] ?? CAMPAIGN_LEVELS[0];
    const worldTheme = THEMES[nextLv.world] ?? THEMES[0];
    const badges = formatMechanicBadges(nextLv.mechMask);
    if (menuContinueBadge) {
      menuContinueBadge.textContent = `${worldTheme.worldName.toUpperCase()} · LEVEL ${nextLv.id + 1} OF ${CAMPAIGN_LEVELS.length}`;
    }
    if (menuContinueTitle) {
      menuContinueTitle.textContent = `Play ${nextLv.name}`;
    }
    if (menuContinueSub) {
      const parts = [`${nextLv.cols}×${nextLv.rows}`, worldTheme.name];
      if (badges.length > 0) parts.push(badges.join(' '));
      menuContinueSub.textContent = parts.join(' · ');
    }

    const today = getTodayDailyInfo();
    const todayDone = progress.completedDailyKeys.includes(today.iso);
    if (menuDailySub) {
      menuDailySub.textContent = todayDone ? `${today.label} · ✓ Done` : `${today.label} · Fresh map`;
    }
    if (menuDailyArchiveSub) {
      menuDailyArchiveSub.textContent = `${progress.completedDailyKeys.length} completed`;
    }
  };

  const setScreen = (next: ScreenMode): void => {
    screen = next;
    appEl?.setAttribute('data-screen', next);
    if (startMenuEl) startMenuEl.hidden = next !== 'menu';
    if (hudTopEl) hudTopEl.hidden = next !== 'playing';
    if (hudBottomEl) hudBottomEl.hidden = next !== 'playing';
    if (next === 'menu') {
      if (victorySheet) victorySheet.hidden = true;
      lastVictoryShown = false;
      refreshStartMenuCopy();
    }
    sound.setAmbientWanted(next === 'playing' && !document.hidden);
    wakeLoop();
  };

  const syncAudioAndHud = (snap: SimSnapshot): void => {
    if (snap.events.completeEvents > lastEvents.completeEvents) {
      sound.playComplete();
      if (snap.mode === 'campaign') {
        progress = markCampaignComplete(progress, snap.levelId);
      } else if (snap.mode === 'daily' && activeDailyIso) {
        progress = markDailyComplete(progress, activeDailyIso);
      }
      refreshStartMenuCopy();
    } else {
      // Progress-aware feedback: pitch / haptic richness grow with satisfied / total stations.
      const prog01 = snap.totalNodes > 0 ? snap.satisfiedCount / snap.totalNodes : 0;
      if (snap.events.doubleEvents > lastEvents.doubleEvents) sound.playDouble(prog01);
      else if (snap.events.placeEvents > lastEvents.placeEvents) sound.playPlace(prog01);
      if (snap.events.removeEvents > lastEvents.removeEvents) sound.playRemove(prog01);
      if (snap.events.blockedEvents > lastEvents.blockedEvents) sound.playBlocked();
      if (snap.events.satisfyEvents > lastEvents.satisfyEvents) sound.playSatisfy(prog01);
      if (snap.events.undoEvents > lastEvents.undoEvents) sound.playUndo();
      if (snap.events.selectEvents > lastEvents.selectEvents) {
        const sel = snap.selectedNodeIdx >= 0 ? snap.nodes[snap.selectedNodeIdx] : undefined;
        sound.playSelect(sel ? (sel.limitless ? 2 : sel.remaining) : 1);
      }
      if (snap.events.bounceEvents > lastEvents.bounceEvents) {
        sound.playBounce(snap.events.bounceEvents - lastEvents.bounceEvents);
      }
    }
    if (screen === 'playing') {
      const prog01 = snap.totalNodes > 0 ? snap.satisfiedCount / snap.totalNodes : 0;
      sound.setIntensity(snap.phase === 'complete' ? 1 : prog01, snap.activeBelts, snap.totalNodes);
    }
    lastEvents = { ...snap.events };

    if (hudLevelTitle) {
      hudLevelTitle.textContent = snap.levelName;
    }
    if (hudLevelSub) {
      const th = THEMES[snap.themeIndex] ?? THEMES[0];
      const badges = formatMechanicBadges(snap.mechMask);
      hudLevelSub.textContent = `${th.name} · ${snap.gridCols}×${snap.gridRows}${badges.length ? ' · ' + badges.join(' ') : ''}`;
    }
    if (hudProgress) {
      hudProgress.textContent = `${snap.satisfiedCount} / ${snap.totalNodes}`;
    }
    if (btnUndo) {
      btnUndo.disabled = snap.undoDepth <= 0;
    }

    if (hudAlert) {
      if (snap.alertKind === 'crossing') {
        hudAlert.textContent = 'Tracks cannot cross without an overpass';
        hudAlert.classList.add('is-visible');
      } else if (snap.alertKind === 'capacity') {
        hudAlert.textContent = 'Station is full';
        hudAlert.classList.add('is-visible');
      } else if (snap.alertKind === 'port_closed') {
        hudAlert.textContent = 'Port closed on that side';
        hudAlert.classList.add('is-visible');
      } else if (snap.alertKind === 'disconnected') {
        hudAlert.textContent = 'Link all stations into 1 unified network';
        hudAlert.classList.add('is-visible');
      } else {
        hudAlert.classList.remove('is-visible');
      }
    }

    if (victorySheet && screen === 'playing') {
      const showVictory = snap.phase === 'complete';
      if (showVictory && !lastVictoryShown) {
        const th = THEMES[snap.themeIndex] ?? THEMES[0];
        if (victoryTitle) victoryTitle.textContent = th.victoryTitle;
        if (victorySub) victorySub.textContent = th.victorySub;
        if (btnVictoryNext) {
          const hasNextCampaign = snap.mode === 'campaign' && snap.levelId + 1 < CAMPAIGN_LEVELS.length;
          btnVictoryNext.hidden = !hasNextCampaign;
        }
        victorySheet.hidden = false;
      } else if (!showVictory && lastVictoryShown) {
        victorySheet.hidden = true;
      }
      lastVictoryShown = showVictory;
    }
  };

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
  // Mode Launchers
  // ---------------------------------------------------------------------------
  const startCampaignLevel = (levelId: number): void => {
    activeDailyIso = null;
    sim.loadCampaign(levelId, progress.themeOverride);
    lastVictoryShown = false;
    if (victorySheet) victorySheet.hidden = true;
    setScreen('playing');
    syncHudImmediate();
    wakeLoop();
  };

  const startClassicBonus = (): void => {
    activeDailyIso = null;
    sim.loadClassicReference(progress.themeOverride);
    lastVictoryShown = false;
    if (victorySheet) victorySheet.hidden = true;
    setScreen('playing');
    syncHudImmediate();
    wakeLoop();
  };

  const startDaily = (info: DailyDateInfo): void => {
    activeDailyIso = info.iso;
    sim.loadDaily(info.dateKey, info.label, progress.themeOverride);
    lastVictoryShown = false;
    if (victorySheet) victorySheet.hidden = true;
    setScreen('playing');
    syncHudImmediate();
    wakeLoop();
  };

  const startRandom = (seed: number, diffTier: number, themeIdx: number): void => {
    activeDailyIso = null;
    sim.loadRandom(seed, diffTier, themeIdx);
    if (themeIdx < 0 && progress.themeOverride !== null) {
      sim.setTheme(progress.themeOverride);
    }
    lastVictoryShown = false;
    if (victorySheet) victorySheet.hidden = true;
    setScreen('playing');
    syncHudImmediate();
    wakeLoop();
  };

  const startCustom = (opts: { seed: number; cols: number; rows: number; theme: number; mechMask: number }): void => {
    activeDailyIso = null;
    sim.loadCustom(opts);
    lastVictoryShown = false;
    if (victorySheet) victorySheet.hidden = true;
    setScreen('playing');
    syncHudImmediate();
    wakeLoop();
  };

  // Modal Sheets Manager
  const sheets = new SheetManager({
    getProgress: () => progress,
    onPlayCampaign: (id) => startCampaignLevel(id),
    onPlayClassic: () => startClassicBonus(),
    onPlayDaily: (info) => startDaily(info),
    onPlayRandom: (seed, diff, theme) => startRandom(seed, diff, theme),
    onPlayCustom: (opts) => startCustom(opts),
    onSetThemeOverride: (themeIdx) => {
      progress = { ...progress, themeOverride: themeIdx };
      saveProgress(progress);
      if (themeIdx !== null) {
        sim.setTheme(themeIdx);
      } else {
        const snap = sim.getSnapshot(getAspect());
        sim.setTheme(snap.worldIndex);
      }
      syncHudImmediate();
      wakeLoop();
    },
    onToggleAudio: () => {
      progress = { ...progress, muted: !progress.muted };
      saveProgress(progress);
      sound.setMuted(progress.muted);
      updateMuteIcon();
    },
    onToggleHaptics: () => {
      progress = { ...progress, haptics: !progress.haptics };
      saveProgress(progress);
      sound.setHapticsEnabled(progress.haptics);
    },
    onToggleSfx: () => {
      progress = { ...progress, sfx: !progress.sfx };
      saveProgress(progress);
      sound.setSfxEnabled(progress.sfx);
    },
    onToggleAmbient: () => {
      progress = { ...progress, ambient: !progress.ambient };
      saveProgress(progress);
      sound.setAmbientEnabled(progress.ambient);
    },
    onToggleBounce: () => {
      progress = { ...progress, bounceSfx: !progress.bounceSfx };
      saveProgress(progress);
      sound.setBounceEnabled(progress.bounceSfx);
    },
  });

  // Start Menu buttons
  document.getElementById('btn-mode-continue')?.addEventListener('click', () => {
    sound.unlock();
    startCampaignLevel(nextUncompletedCampaignId(progress, CAMPAIGN_LEVELS.length));
  });
  document.getElementById('btn-mode-daily')?.addEventListener('click', () => {
    sound.unlock();
    startDaily(getTodayDailyInfo());
  });
  document.getElementById('btn-mode-daily-archive')?.addEventListener('click', () => {
    sound.unlock();
    sheets.open('daily');
  });
  document.getElementById('btn-mode-random')?.addEventListener('click', () => {
    sound.unlock();
    sheets.open('random');
  });
  document.getElementById('btn-mode-custom')?.addEventListener('click', () => {
    sound.unlock();
    sheets.open('custom');
  });
  document.getElementById('btn-mode-campaign')?.addEventListener('click', () => {
    sound.unlock();
    sheets.open('campaign');
  });
  document.getElementById('btn-menu-settings')?.addEventListener('click', () => {
    sound.unlock();
    sheets.open('settings');
  });

  // Gameplay HUD & Victory buttons
  btnMenuBack?.addEventListener('click', () => {
    sheets.closeAll();
    setScreen('menu');
  });
  btnHudSettings?.addEventListener('click', () => {
    sound.unlock();
    sheets.open('settings');
  });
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
  btnMute?.addEventListener('click', () => {
    progress = { ...progress, muted: !progress.muted };
    saveProgress(progress);
    sound.setMuted(progress.muted);
    updateMuteIcon();
  });

  btnVictoryNext?.addEventListener('click', () => {
    sound.unlock();
    const snap = sim.getSnapshot(getAspect());
    if (snap.mode === 'campaign' && snap.levelId + 1 < CAMPAIGN_LEVELS.length) {
      startCampaignLevel(snap.levelId + 1);
    }
  });
  btnVictoryReplay?.addEventListener('click', () => {
    sound.unlock();
    sim.reset();
    lastVictoryShown = false;
    if (victorySheet) victorySheet.hidden = true;
    syncHudImmediate();
    wakeLoop();
  });
  btnVictoryMenu?.addEventListener('click', () => {
    setScreen('menu');
  });

  // ---------------------------------------------------------------------------
  // Hybrid Touch + First-Class PC Mouse & Keyboard Controls
  // ---------------------------------------------------------------------------
  let activePointerId: number | null = null;
  let draggingNode = false;

  const eventToWorld = (ev: PointerEvent | MouseEvent): { wx: number; wz: number } | null => {
    const rect = canvas.getBoundingClientRect();
    const u = (ev.clientX - rect.left) / Math.max(1, rect.width);
    const v = (ev.clientY - rect.top) / Math.max(1, rect.height);
    return unprojectScreenToPlane(u, v, getAspect(), 0.04);
  };

  canvas.addEventListener('contextmenu', (ev) => {
    ev.preventDefault();
  });

  canvas.addEventListener('pointerdown', (ev) => {
    if (screen !== 'playing' || sheets.isOpen()) return;
    ev.preventDefault();
    sound.unlock();

    // PC Right-Click: instant belt decrement / removal
    if (ev.button === 2) {
      const w = eventToWorld(ev);
      if (w) {
        sim.rightClickWorld(w.wx, w.wz);
        syncHudImmediate();
        wakeLoop();
      }
      return;
    }

    if (activePointerId !== null) return;
    activePointerId = ev.pointerId;
    canvas.setPointerCapture?.(ev.pointerId);

    const w = eventToWorld(ev);
    if (!w) return;
    const nodeIdx = sim.beginDrag(w.wx, w.wz);
    draggingNode = nodeIdx >= 0;
    // pointerdown is not an iOS user-activation event: queue the select haptic for pointerup
    sound.deferHaptics(ev.pointerType !== 'mouse');
    syncHudImmediate();
    sound.deferHaptics(false);
    wakeLoop();
  });

  canvas.addEventListener('pointermove', (ev) => {
    if (screen !== 'playing' || sheets.isOpen()) return;
    const w = eventToWorld(ev);
    if (!w) return;

    if (ev.pointerId === activePointerId && draggingNode) {
      ev.preventDefault();
      sim.updateDrag(w.wx, w.wz);
      wakeLoop();
      return;
    }

    // PC Mouse live hover highlight & pointer cursor
    if (ev.pointerType === 'mouse' && activePointerId === null) {
      const hit = sim.hoverWorld(w.wx, w.wz);
      canvas.style.cursor = hit ? 'pointer' : 'default';
      wakeLoop();
    }
  });

  const finishPointer = (ev: PointerEvent): void => {
    if (ev.pointerId !== activePointerId) return;
    ev.preventDefault();
    activePointerId = null;
    sound.flushDeferredHaptic(); // pointerup grants transient activation → Taptic tick fires
    const wasDrag = draggingNode;
    draggingNode = false;

    const w = eventToWorld(ev);
    if (w) {
      if (wasDrag) {
        sim.endDrag(w.wx, w.wz);
      } else {
        // Allow direct click on empty orthogonal corridors (feels great on PC & mobile!)
        sim.tapWorld(w.wx, w.wz, true);
      }
      syncHudImmediate();
      wakeLoop();
    }
  };

  canvas.addEventListener('pointerup', finishPointer);
  canvas.addEventListener('pointercancel', finishPointer);

  // PC Keyboard Shortcuts: Z / Ctrl+Z / Cmd+Z = Undo, R = Reset, Esc = Close sheet / Menu, M = Mute
  window.addEventListener('keydown', (ev) => {
    const tag = (ev.target as HTMLElement | null)?.tagName;
    if (tag === 'INPUT' || tag === 'TEXTAREA') return;

    const key = ev.key.toLowerCase();
    if (key === 'escape') {
      if (sheets.isOpen()) {
        sheets.closeAll();
      } else if (screen === 'playing') {
        setScreen('menu');
      }
      return;
    }
    if (screen !== 'playing' || sheets.isOpen()) return;

    if (key === 'z' && (!ev.shiftKey)) {
      ev.preventDefault();
      sound.unlock();
      sim.undo();
      syncHudImmediate();
      wakeLoop();
    } else if (key === 'r' && !ev.ctrlKey && !ev.metaKey) {
      ev.preventDefault();
      sound.unlock();
      sim.reset();
      syncHudImmediate();
      wakeLoop();
    } else if (key === 'm') {
      progress = { ...progress, muted: !progress.muted };
      saveProgress(progress);
      sound.setMuted(progress.muted);
      updateMuteIcon();
    }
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
    sound.setAmbientWanted(screen === 'playing' && !document.hidden);
  });

  // Load initial lively showcase board behind the Start Menu (next campaign level!)
  sim.loadCampaign(nextUncompletedCampaignId(progress, CAMPAIGN_LEVELS.length), progress.themeOverride);
  setScreen('menu');
  sim.step(1 / 60);
  await renderOnce();
  wakeLoop();

  // Autonomous E2E Playtest Bridge (Spec 02 v2.0)
  window.__GAME_TEST__ = {
    ready: async () => {
      if (pendingFlush) await pendingFlush;
      await renderer.flush();
    },
    getState: () => ({
      ...sim.getSnapshot(getAspect()),
      screen,
      progress,
      audio: sound.getDiagnostics(),
      renderer: renderer.getDiagnostics(),
    }),
    stepTicks: async (ticks: number) => {
      cancelScheduled();
      if (pendingFlush) await pendingFlush;
      const count = Math.max(1, Math.floor(ticks));
      for (let i = 0; i < count; i++) {
        sim.step(1 / 60);
      }
      await renderOnce();
    },
    openMenu: () => {
      sheets.closeAll();
      setScreen('menu');
    },
    loadCampaign: (idx: number) => {
      sheets.closeAll();
      startCampaignLevel(idx);
    },
    loadClassic: () => {
      sheets.closeAll();
      startClassicBonus();
    },
    loadDaily: (dateKey?: number) => {
      sheets.closeAll();
      const today = getTodayDailyInfo();
      if (dateKey) {
        startDaily({ dateKey, iso: String(dateKey), label: String(dateKey) });
      } else {
        startDaily(today);
      }
    },
    loadRandom: (seed: number, diffTier: number, themeIdx: number) => {
      sheets.closeAll();
      startRandom(seed, diffTier, themeIdx);
    },
    loadCustom: (opts) => {
      sheets.closeAll();
      startCustom(opts);
    },
    setTheme: (idx: number) => {
      sim.setTheme(idx);
      syncHudImmediate();
      wakeLoop();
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
