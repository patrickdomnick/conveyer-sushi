import {
  generateRandomSeed,
  getRecentDailyDates,
  parseSeedString,
  type ChillProgress,
  type DailyDateInfo,
} from '../storage';
import { CAMPAIGN_LEVELS, formatMechanicBadges, MECH_MASK, THEMES } from '../wasmBridge';

export type SheetId = 'campaign' | 'daily' | 'random' | 'custom' | 'settings';

export interface SheetCallbacks {
  getProgress: () => ChillProgress;
  onPlayCampaign: (levelId: number) => void;
  onPlayClassic: () => void;
  onPlayDaily: (info: DailyDateInfo) => void;
  onPlayRandom: (seed: number, diffTier: number, themeIdx: number) => void;
  onPlayCustom: (opts: { seed: number; cols: number; rows: number; theme: number; mechMask: number }) => void;
  onSetThemeOverride: (themeIdx: number | null) => void;
  onToggleAudio: () => void;
  onToggleHaptics: () => void;
  onToggleSfx: () => void;
  onToggleAmbient: () => void;
  onToggleBounce: () => void;
}

export class SheetManager {
  private readonly cb: SheetCallbacks;
  private activeSheet: SheetId | null = null;
  private selectedWorld = 0;

  // Random studio state
  private randomDiff = 1;
  private randomTheme = -1; // -1 = Auto
  private randomSeed = generateRandomSeed();

  // Custom sandbox state
  private customSize = 7;
  private customTheme = 0;
  private customMechMask = MECH_MASK.LIMITLESS | MECH_MASK.ROADBLOCK | MECH_MASK.DIRECTIONAL | MECH_MASK.PASSTHROUGH;
  private customSeed = generateRandomSeed();

  constructor(cb: SheetCallbacks) {
    this.cb = cb;
    this.bindStaticControls();
  }

  isOpen(): boolean {
    return this.activeSheet !== null;
  }

  open(id: SheetId): void {
    this.closeAll();
    this.activeSheet = id;
    const el = document.getElementById(`sheet-${id}`);
    if (el) el.hidden = false;

    if (id === 'campaign') this.renderCampaign();
    else if (id === 'daily') this.renderDailyArchive();
    else if (id === 'random') this.renderRandom();
    else if (id === 'custom') this.renderCustom();
    else if (id === 'settings') this.renderSettings();
  }

  closeAll(): void {
    this.activeSheet = null;
    for (const id of ['campaign', 'daily', 'random', 'custom', 'settings'] as SheetId[]) {
      const el = document.getElementById(`sheet-${id}`);
      if (el) el.hidden = true;
    }
  }

  private bindStaticControls(): void {
    document.querySelectorAll<HTMLElement>('[data-close-sheet]').forEach((btn) => {
      btn.addEventListener('click', () => this.closeAll());
    });
    document.querySelectorAll<HTMLElement>('.sheet-backdrop').forEach((backdrop) => {
      backdrop.addEventListener('click', (ev) => {
        if (ev.target === backdrop) this.closeAll();
      });
    });

    // Original 9x9 Classic bonus button inside Campaign sheet
    document.getElementById('btn-campaign-classic')?.addEventListener('click', () => {
      this.closeAll();
      this.cb.onPlayClassic();
    });

    // Random Studio controls
    const rndInput = document.getElementById('input-random-seed') as HTMLInputElement | null;
    document.getElementById('btn-random-reroll')?.addEventListener('click', () => {
      this.randomSeed = generateRandomSeed();
      if (rndInput) rndInput.value = String(this.randomSeed);
    });
    document.getElementById('btn-start-random')?.addEventListener('click', () => {
      const seed = parseSeedString(rndInput?.value || String(this.randomSeed));
      this.randomSeed = seed;
      this.closeAll();
      this.cb.onPlayRandom(seed, this.randomDiff, this.randomTheme);
    });

    // Custom Sandbox controls
    const cstInput = document.getElementById('input-custom-seed') as HTMLInputElement | null;
    document.getElementById('btn-custom-reroll')?.addEventListener('click', () => {
      this.customSeed = generateRandomSeed();
      if (cstInput) cstInput.value = String(this.customSeed);
    });
    document.getElementById('btn-start-custom')?.addEventListener('click', () => {
      const seed = parseSeedString(cstInput?.value || String(this.customSeed));
      this.customSeed = seed;
      this.closeAll();
      this.cb.onPlayCustom({
        seed,
        cols: this.customSize,
        rows: this.customSize,
        theme: this.customTheme,
        mechMask: this.customMechMask,
      });
    });

    // Settings audio/haptics toggles
    document.getElementById('btn-settings-audio')?.addEventListener('click', () => {
      this.cb.onToggleAudio();
      this.renderSettings();
    });
    document.getElementById('btn-settings-haptics')?.addEventListener('click', () => {
      this.cb.onToggleHaptics();
      this.renderSettings();
    });
    document.getElementById('btn-settings-sfx')?.addEventListener('click', () => {
      this.cb.onToggleSfx();
      this.renderSettings();
    });
    document.getElementById('btn-settings-ambient')?.addEventListener('click', () => {
      this.cb.onToggleAmbient();
      this.renderSettings();
    });
    document.getElementById('btn-settings-bounce')?.addEventListener('click', () => {
      this.cb.onToggleBounce();
      this.renderSettings();
    });
  }

  private renderCampaign(): void {
    const progress = this.cb.getProgress();
    const doneSet = new Set(progress.completedCampaignIds);

    const tabsEl = document.getElementById('campaign-world-tabs');
    const gridEl = document.getElementById('campaign-level-grid');
    const descEl = document.getElementById('campaign-world-desc');
    if (!tabsEl || !gridEl) return;

    tabsEl.innerHTML = '';
    THEMES.forEach((th, idx) => {
      const worldDone = CAMPAIGN_LEVELS.filter((l) => l.world === idx && doneSet.has(l.id)).length;
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = `world-tab${idx === this.selectedWorld ? ' is-active' : ''}`;
      btn.innerHTML = `<span class="world-tab-dot" style="background:${th.swatch}"></span><span>${th.name}</span><small>${worldDone}/10</small>`;
      btn.addEventListener('click', () => {
        this.selectedWorld = idx;
        this.renderCampaign();
      });
      tabsEl.appendChild(btn);
    });

    const activeTheme = THEMES[this.selectedWorld];
    if (descEl && activeTheme) {
      descEl.textContent = `${activeTheme.worldName} — ${activeTheme.subtitle}`;
    }

    gridEl.innerHTML = '';
    const levels = CAMPAIGN_LEVELS.filter((l) => l.world === this.selectedWorld);
    for (const lv of levels) {
      const completed = doneSet.has(lv.id);
      const badges = formatMechanicBadges(lv.mechMask);
      const card = document.createElement('button');
      card.type = 'button';
      card.className = `level-card${completed ? ' is-done' : ''}`;
      card.dataset.levelId = String(lv.id);
      card.innerHTML = `
        <div class="level-card-top">
          <span class="level-num">L${lv.indexInWorld + 1}</span>
          <span class="level-size">${lv.cols}×${lv.rows}</span>
          ${completed ? '<span class="level-check" aria-label="Completed">✓</span>' : ''}
        </div>
        <div class="level-name">${lv.name}</div>
        <div class="level-meta">
          ${lv.tag ? `<span class="level-tag">${lv.tag}</span>` : ''}
          ${badges.length > 0 ? `<span class="level-mechs">${badges.join(' ')}</span>` : '<span class="level-mechs">Classic</span>'}
        </div>
      `;
      card.addEventListener('click', () => {
        this.closeAll();
        this.cb.onPlayCampaign(lv.id);
      });
      gridEl.appendChild(card);
    }

    const classicBtn = document.getElementById('btn-campaign-classic');
    if (classicBtn) {
      const classicDone = doneSet.has(40);
      classicBtn.classList.toggle('is-done', classicDone);
      classicBtn.innerHTML = `
        <div class="classic-bonus-left">
          <span class="classic-bonus-eyebrow">HANDCRAFTED BONUS · WOOD + SUSHI</span>
          <strong>Original 9×9 Classic</strong>
          <span>23-station reference board · Pure classic rules</span>
        </div>
        <span class="classic-bonus-status">${classicDone ? '✓ Completed' : 'Play ›'}</span>
      `;
    }
  }

  private renderDailyArchive(): void {
    const progress = this.cb.getProgress();
    const doneSet = new Set(progress.completedDailyKeys);
    const listEl = document.getElementById('daily-archive-list');
    if (!listEl) return;

    listEl.innerHTML = '';
    const days = getRecentDailyDates(14);
    days.forEach((info, i) => {
      const done = doneSet.has(info.iso);
      const btn = document.createElement('button');
      btn.type = 'button';
      btn.className = `daily-row${done ? ' is-done' : ''}`;
      btn.innerHTML = `
        <div class="daily-row-left">
          <strong>${i === 0 ? `Today · ${info.label}` : info.label}</strong>
          <span>${info.iso}</span>
        </div>
        <span class="daily-row-status">${done ? '✓ Completed' : 'Play ›'}</span>
      `;
      btn.addEventListener('click', () => {
        this.closeAll();
        this.cb.onPlayDaily(info);
      });
      listEl.appendChild(btn);
    });
  }

  private renderRandom(): void {
    const diffEl = document.getElementById('random-diff-group');
    const themeEl = document.getElementById('random-theme-group');
    const seedEl = document.getElementById('input-random-seed') as HTMLInputElement | null;
    if (seedEl && !seedEl.value) seedEl.value = String(this.randomSeed);

    if (diffEl) {
      diffEl.innerHTML = '';
      const diffs = [
        { id: 0, label: 'Chill 4×4' },
        { id: 1, label: 'Cozy 7×7' },
        { id: 2, label: 'Classic 9×9' },
        { id: 3, label: 'Grand 10×10' },
      ];
      for (const d of diffs) {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = `chip-btn${this.randomDiff === d.id ? ' is-active' : ''}`;
        b.textContent = d.label;
        b.addEventListener('click', () => {
          this.randomDiff = d.id;
          this.renderRandom();
        });
        diffEl.appendChild(b);
      }
    }

    if (themeEl) {
      themeEl.innerHTML = '';
      const opts = [{ id: -1, name: 'Auto Theme', swatch: 'linear-gradient(135deg,#d1ab78,#2490ad,#f59e24)' }, ...THEMES];
      for (const t of opts) {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = `chip-btn${this.randomTheme === t.id ? ' is-active' : ''}`;
        b.innerHTML = `<span class="chip-dot" style="background:${t.swatch}"></span>${t.name}`;
        b.addEventListener('click', () => {
          this.randomTheme = t.id;
          this.renderRandom();
        });
        themeEl.appendChild(b);
      }
    }
  }

  private renderCustom(): void {
    const sizeEl = document.getElementById('custom-size-group');
    const themeEl = document.getElementById('custom-theme-group');
    const mechEl = document.getElementById('custom-mech-group');
    const seedEl = document.getElementById('input-custom-seed') as HTMLInputElement | null;
    if (seedEl && !seedEl.value) seedEl.value = String(this.customSeed);

    if (sizeEl) {
      sizeEl.innerHTML = '';
      for (const sz of [4, 5, 6, 7, 8, 9, 10]) {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = `chip-btn${this.customSize === sz ? ' is-active' : ''}`;
        b.textContent = `${sz}×${sz}`;
        b.addEventListener('click', () => {
          this.customSize = sz;
          this.renderCustom();
        });
        sizeEl.appendChild(b);
      }
    }

    if (themeEl) {
      themeEl.innerHTML = '';
      for (const t of THEMES) {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = `chip-btn${this.customTheme === t.id ? ' is-active' : ''}`;
        b.innerHTML = `<span class="chip-dot" style="background:${t.swatch}"></span>${t.name}`;
        b.addEventListener('click', () => {
          this.customTheme = t.id;
          this.renderCustom();
        });
        themeEl.appendChild(b);
      }
    }

    if (mechEl) {
      mechEl.innerHTML = '';
      const mechs = [
        { bit: MECH_MASK.LIMITLESS, label: '∞ Limitless Nodes' },
        { bit: MECH_MASK.ROADBLOCK, label: '🧱 Roadblocks' },
        { bit: MECH_MASK.DIRECTIONAL, label: '🧭 Limited Ports' },
        { bit: MECH_MASK.PASSTHROUGH, label: '🌉 Overpass Bridges' },
      ];
      for (const m of mechs) {
        const active = (this.customMechMask & m.bit) !== 0;
        const b = document.createElement('button');
        b.type = 'button';
        b.className = `chip-btn${active ? ' is-active' : ''}`;
        b.textContent = m.label;
        b.addEventListener('click', () => {
          this.customMechMask ^= m.bit;
          this.renderCustom();
        });
        mechEl.appendChild(b);
      }
    }
  }

  private renderSettings(): void {
    const prog = this.cb.getProgress();
    const audioBtn = document.getElementById('btn-settings-audio');
    const hapticsBtn = document.getElementById('btn-settings-haptics');
    if (audioBtn) {
      audioBtn.textContent = prog.muted ? 'Off' : 'On';
      audioBtn.classList.toggle('is-active', !prog.muted);
    }
    if (hapticsBtn) {
      hapticsBtn.textContent = prog.haptics ? 'On' : 'Off';
      hapticsBtn.classList.toggle('is-active', prog.haptics);
    }
    const subToggles: Array<[string, boolean]> = [
      ['btn-settings-sfx', prog.sfx],
      ['btn-settings-ambient', prog.ambient],
      ['btn-settings-bounce', prog.bounceSfx],
    ];
    for (const [id, on] of subToggles) {
      const el = document.getElementById(id);
      if (!el) continue;
      el.textContent = on ? 'On' : 'Off';
      el.classList.toggle('is-active', on);
      el.classList.toggle('is-dimmed', prog.muted);
    }

    const themeEl = document.getElementById('settings-theme-group');
    if (themeEl) {
      themeEl.innerHTML = '';
      const opts: Array<{ id: number | null; name: string; swatch: string }> = [
        { id: null, name: 'World Auto', swatch: 'linear-gradient(135deg,#d1ab78,#2490ad,#f59e24,#e6582e)' },
        ...THEMES.map((t) => ({ id: t.id, name: t.name, swatch: t.swatch })),
      ];
      for (const o of opts) {
        const b = document.createElement('button');
        b.type = 'button';
        b.className = `chip-btn${prog.themeOverride === o.id ? ' is-active' : ''}`;
        b.innerHTML = `<span class="chip-dot" style="background:${o.swatch}"></span>${o.name}`;
        b.addEventListener('click', () => {
          this.cb.onSetThemeOverride(o.id);
          this.renderSettings();
        });
        themeEl.appendChild(b);
      }
    }
  }
}
