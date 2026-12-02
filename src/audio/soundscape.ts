/**
 * Zero-asset procedural Web Audio soundscape + iOS Taptic Engine switch feedback.
 *
 * - Sound effects scale with puzzle progress (pitch climbs the pentatonic scale as more stations
 *   are satisfied, station selection reflects how many tracks the station still needs).
 * - A calm adaptive ambient layer (pad → kaiten arpeggio → soft percussion) grows with
 *   completion / belt activity.
 * - Satisfied stations "bounce" the items riding the belts; each hop emits a tiny pitched tick.
 * - Haptics use a <label for="ios-haptic-switch"> click (the only programmatic path that fires the
 *   iOS Taptic Engine) inside a user-activation event; navigator.vibrate is the Android fallback.
 */

const YO_PENTATONIC_HZ = [293.66, 329.63, 392.0, 440.0, 523.25, 587.33, 659.25, 783.99];
const PAD_ROOT_HZ = 146.83; // D3

export interface AudioDiagnostics {
  notesScheduled: number;
  muted: boolean;
  haptics: boolean;
  sfx: boolean;
  ambient: boolean;
  bounce: boolean;
  ambientLevel: number;
  ambientRunning: boolean;
  ambientNotes: number;
  bounceTicks: number;
  hapticTicks: number;
}

const clamp01 = (v: number): number => Math.max(0, Math.min(1, v));

export class SushiSoundscape {
  private ctx: AudioContext | null = null;
  private ambientBus: GainNode | null = null;
  private muted = false;
  private sfxOn = true;
  private ambientOn = true;
  private bounceOn = true;
  private hapticsEnabled = true;
  private notesScheduled = 0;
  private hapticTicks = 0;
  private bounceTicks = 0;
  private lastBounceAt = 0;

  // Ambient state
  private level = 0;
  private progress = 0;
  private wantAmbient = false;
  private ambientTimer = 0;
  private nextBeat = 0;
  private beatIndex = 0;
  private walk = 2;
  private ambientNotes = 0;
  private pad: { oscs: OscillatorNode[]; gain: GainNode; filter: BiquadFilterNode } | null = null;

  // Deferred haptics (touch selection fires on pointerdown, which is not an iOS activation)
  private deferring = false;
  private deferred: number[] | null = null;

  private ensureContext(): AudioContext | null {
    if (this.muted) return null;
    if (!this.ctx) {
      const Ctor =
        window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
      if (!Ctor) return null;
      this.ctx = new Ctor();
      this.ambientBus = this.ctx.createGain();
      this.ambientBus.gain.value = 0.9;
      this.ambientBus.connect(this.ctx.destination);
    }
    if (this.ctx.state === 'suspended') {
      void this.ctx.resume().catch(() => {});
    }
    return this.ctx;
  }

  unlock(): void {
    this.ensureContext();
    this.refreshAmbient();
  }

  // -------------------------------------------------------------------------------------------
  // Settings
  // -------------------------------------------------------------------------------------------
  setMuted(muted: boolean): void {
    this.muted = muted;
    this.refreshAmbient();
  }

  isMuted(): boolean {
    return this.muted;
  }

  setSfxEnabled(on: boolean): void {
    this.sfxOn = on;
  }

  setAmbientEnabled(on: boolean): void {
    this.ambientOn = on;
    this.refreshAmbient();
  }

  setBounceEnabled(on: boolean): void {
    this.bounceOn = on;
  }

  setHapticsEnabled(enabled: boolean): void {
    this.hapticsEnabled = enabled;
  }

  isHapticsEnabled(): boolean {
    return this.hapticsEnabled;
  }

  // -------------------------------------------------------------------------------------------
  // Haptics
  // -------------------------------------------------------------------------------------------
  /** While true, haptics are queued and fired by flushDeferredHaptic() inside the pointerup. */
  deferHaptics(on: boolean): void {
    this.deferring = on;
  }

  flushDeferredHaptic(): void {
    const pattern = this.deferred;
    this.deferred = null;
    if (pattern) this.fireHaptic(pattern);
  }

  /** Pattern = gaps in ms between successive Taptic ticks, e.g. [0] one tick, [0, 55] two ticks. */
  private haptic(pattern: number[]): void {
    if (!this.hapticsEnabled) return;
    if (this.deferring) {
      this.deferred = pattern;
      return;
    }
    this.fireHaptic(pattern);
  }

  private fireHaptic(pattern: number[]): void {
    if (!this.hapticsEnabled) return;
    const tick = (): void => {
      this.hapticTicks++;
      try {
        const label = document.getElementById('ios-haptic-label') as HTMLLabelElement | null;
        label?.click();
        // The label click focuses the switch input; blur so keyboard shortcuts keep working
        (document.getElementById('ios-haptic-switch') as HTMLInputElement | null)?.blur();
      } catch {
        // ignore
      }
    };
    let acc = 0;
    pattern.forEach((gap, idx) => {
      acc += gap;
      if (idx === 0 && acc === 0) tick();
      else window.setTimeout(tick, acc);
    });
    try {
      if (typeof navigator !== 'undefined' && 'vibrate' in navigator) {
        const vib: number[] = [];
        pattern.forEach((gap, idx) => {
          if (idx > 0) vib.push(Math.max(10, gap - 8));
          vib.push(8);
        });
        navigator.vibrate(vib);
      }
    } catch {
      // Unsupported on desktop browsers
    }
  }

  // -------------------------------------------------------------------------------------------
  // Tone primitives
  // -------------------------------------------------------------------------------------------
  private playTone(
    freq: number,
    dur: number,
    gainPeak: number,
    wave: OscillatorType = 'triangle',
    delay = 0,
    endFreq?: number,
    ambientBus = false,
  ): void {
    this.notesScheduled++;
    const ctx = this.ensureContext();
    if (!ctx) return;
    const now = ctx.currentTime + Math.max(0, delay);
    const osc = ctx.createOscillator();
    const gain = ctx.createGain();
    osc.type = wave;
    osc.frequency.setValueAtTime(freq, now);
    if (endFreq !== undefined) {
      osc.frequency.exponentialRampToValueAtTime(Math.max(20, endFreq), now + dur);
    }
    gain.gain.setValueAtTime(0.0001, now);
    gain.gain.linearRampToValueAtTime(gainPeak, now + 0.008);
    gain.gain.exponentialRampToValueAtTime(0.0001, now + dur);

    osc.connect(gain);
    gain.connect(ambientBus && this.ambientBus ? this.ambientBus : ctx.destination);
    osc.start(now);
    osc.stop(now + dur + 0.02);
  }

  private note(idx: number): number {
    return YO_PENTATONIC_HZ[Math.max(0, Math.min(YO_PENTATONIC_HZ.length - 1, Math.round(idx)))];
  }

  // -------------------------------------------------------------------------------------------
  // Progress-aware sound effects (progress = satisfied / total, 0..1)
  // -------------------------------------------------------------------------------------------
  playPlace(progress = 0): void {
    if (!this.sfxOn) return;
    const f = this.note(progress * 5);
    this.playTone(f, 0.075, 0.14, 'triangle', 0, f * 1.33);
    this.playTone(f * 2, 0.045, 0.06, 'sine', 0.005, f * 2.5);
    this.haptic(progress >= 0.8 ? [0, 45] : [0]);
  }

  playDouble(progress = 0): void {
    if (!this.sfxOn) return;
    const f = this.note(progress * 5);
    this.playTone(f, 0.08, 0.14, 'triangle', 0, f * 1.3);
    this.playTone(this.note(progress * 5 + 2), 0.09, 0.12, 'triangle', 0.055, f * 1.7);
    this.haptic(progress >= 0.8 ? [0, 45, 45] : [0, 50]);
  }

  playRemove(progress = 0): void {
    if (!this.sfxOn) return;
    const f = this.note(progress * 4 + 1);
    this.playTone(f, 0.09, 0.11, 'sine', 0, f * 0.55);
    this.haptic([0]);
  }

  /** remaining = tracks this station still needs (0 = already full). */
  playSelect(remaining = 1): void {
    if (!this.sfxOn) return;
    if (remaining <= 0) {
      this.playTone(240, 0.06, 0.07, 'sine', 0, 200);
    } else {
      // Needing many tracks sounds low & roomy; needing just one more sounds bright.
      const f = this.note(7 - Math.min(7, remaining) + 0.5);
      this.playTone(f, 0.05, 0.065, 'sine', 0, f * 1.12);
    }
    this.haptic([0]);
  }

  playBlocked(): void {
    if (!this.sfxOn) return;
    this.playTone(175, 0.11, 0.16, 'triangle', 0, 110);
    this.playTone(130, 0.1, 0.1, 'sine', 0.04, 95);
    this.haptic([0, 60]);
  }

  playSatisfy(progress = 0): void {
    if (!this.sfxOn) return;
    const base = progress * 5;
    const f = this.note(base);
    this.playTone(f, 0.26, 0.12, 'sine', 0.02);
    this.playTone(f * 2, 0.16, 0.045, 'triangle', 0.03);
    if (progress >= 0.5) this.playTone(this.note(base + 2), 0.28, 0.07, 'sine', 0.08);
    if (progress >= 0.8) this.playTone(this.note(base + 4), 0.34, 0.06, 'sine', 0.14);
    this.haptic(progress >= 0.8 ? [0, 50, 50] : [0, 55]);
  }

  playUndo(): void {
    if (!this.sfxOn) return;
    this.playTone(390, 0.07, 0.1, 'triangle', 0, 310);
    this.haptic([0]);
  }

  playComplete(): void {
    if (this.sfxOn) {
      const chord = [293.66, 392.0, 440.0, 587.33, 659.25, 880.0];
      chord.forEach((f, idx) => {
        this.playTone(f, 0.45, 0.12, 'sine', idx * 0.075);
        this.playTone(f * 2, 0.28, 0.04, 'triangle', idx * 0.075 + 0.02);
      });
    }
    this.haptic([0, 70, 70, 70]);
  }

  /** A happy item hop at a satisfied station. count = hops since the last sync. */
  playBounce(count = 1): void {
    if (!this.bounceOn || count <= 0) return;
    const now = performance.now();
    if (now - this.lastBounceAt < 140) return;
    this.lastBounceAt = now;
    this.bounceTicks++;
    const f = this.note(3 + Math.random() * 4.99) * (Math.random() < 0.3 ? 2 : 1);
    const peak = 0.03 + 0.05 * this.level;
    this.playTone(f, 0.11, peak, 'sine', 0, f * 1.04);
  }

  // -------------------------------------------------------------------------------------------
  // Adaptive ambient layer
  // -------------------------------------------------------------------------------------------
  /** progress = satisfied/total (0..1); belts = active connectors; nodes = total stations. */
  setIntensity(progress: number, belts: number, nodes: number): void {
    this.progress = clamp01(progress);
    const density = clamp01(belts / Math.max(1, nodes));
    this.level = 0.08 + 0.92 * (0.6 * this.progress + 0.4 * density);
    if (this.pad && this.ctx) {
      const t = this.ctx.currentTime;
      this.pad.gain.gain.setTargetAtTime(0.012 + 0.05 * this.level, t, 0.8);
      this.pad.filter.frequency.setTargetAtTime(420 + 1500 * this.level, t, 0.8);
    }
  }

  /** Ambient plays only while a puzzle is on screen (and tab visible). */
  setAmbientWanted(wanted: boolean): void {
    this.wantAmbient = wanted;
    this.refreshAmbient();
  }

  private shouldRunAmbient(): boolean {
    return this.wantAmbient && this.ambientOn && !this.muted;
  }

  private refreshAmbient(): void {
    if (this.shouldRunAmbient()) this.startAmbient();
    else this.stopAmbient();
  }

  private startAmbient(): void {
    if (this.ambientTimer) return;
    const ctx = this.ensureContext();
    if (!ctx) return;
    if (!this.pad) {
      const gain = ctx.createGain();
      gain.gain.value = 0.0001;
      const filter = ctx.createBiquadFilter();
      filter.type = 'lowpass';
      filter.frequency.value = 600;
      const oscs: OscillatorNode[] = [];
      const voices: Array<[number, OscillatorType, number]> = [
        [PAD_ROOT_HZ, 'sine', -4],
        [PAD_ROOT_HZ * 1.5, 'sine', 5],
        [PAD_ROOT_HZ * 2, 'triangle', -3],
      ];
      for (const [hz, type, detune] of voices) {
        const o = ctx.createOscillator();
        o.type = type;
        o.frequency.value = hz;
        o.detune.value = detune;
        o.connect(filter);
        o.start();
        oscs.push(o);
      }
      filter.connect(gain);
      gain.connect(this.ambientBus ?? ctx.destination);
      this.pad = { oscs, gain, filter };
    }
    this.pad.gain.gain.setTargetAtTime(0.012 + 0.05 * this.level, ctx.currentTime, 0.8);
    this.pad.filter.frequency.setTargetAtTime(420 + 1500 * this.level, ctx.currentTime, 0.8);
    this.nextBeat = ctx.currentTime + 0.15;
    this.ambientTimer = window.setInterval(() => this.scheduleAmbient(), 90);
  }

  private stopAmbient(): void {
    if (this.ambientTimer) {
      clearInterval(this.ambientTimer);
      this.ambientTimer = 0;
    }
    if (this.pad && this.ctx) {
      const pad = this.pad;
      this.pad = null;
      const t = this.ctx.currentTime;
      pad.gain.gain.cancelScheduledValues(t);
      pad.gain.gain.setTargetAtTime(0.0001, t, 0.25);
      window.setTimeout(() => {
        for (const o of pad.oscs) {
          try {
            o.stop();
          } catch {
            // already stopped
          }
        }
      }, 1200);
    }
  }

  private beatLength(): number {
    return 0.66 - 0.36 * this.level;
  }

  private scheduleAmbient(): void {
    const ctx = this.ctx;
    if (!ctx || !this.shouldRunAmbient()) return;
    while (this.nextBeat < ctx.currentTime + 0.35) {
      this.scheduleBeat(this.nextBeat - ctx.currentTime);
      this.nextBeat += this.beatLength();
      this.beatIndex++;
    }
  }

  private scheduleBeat(delay: number): void {
    const lvl = this.level;
    // Sparse kaiten pluck arpeggio that thickens with progress
    const prob = clamp01((lvl - 0.14) / 0.55) * 0.9;
    if (Math.random() < prob) {
      this.walk = Math.max(0, Math.min(7, this.walk + (Math.random() < 0.5 ? -1 : 1) * (1 + (Math.random() < 0.25 ? 1 : 0))));
      const f = this.note(this.walk);
      const peak = 0.018 + 0.03 * lvl;
      this.ambientNotes++;
      this.playTone(f, 0.55, peak, 'sine', delay, undefined, true);
      this.playTone(f * 2, 0.22, peak * 0.4, 'triangle', delay, undefined, true);
    }
    // Soft percussion ticks from ~60 %
    if (lvl > 0.55 && this.beatIndex % 2 === 1) {
      this.ambientNotes++;
      this.playTone(1320, 0.05, 0.012 + 0.014 * lvl, 'triangle', delay + 0.01, 980, true);
    }
    // Warm chord colour near completion
    if (lvl > 0.8 && this.beatIndex % 4 === 0) {
      this.ambientNotes++;
      this.playTone(this.note(this.walk + 2), 0.9, 0.014, 'sine', delay, undefined, true);
    }
  }

  getDiagnostics(): AudioDiagnostics {
    return {
      notesScheduled: this.notesScheduled,
      muted: this.muted,
      haptics: this.hapticsEnabled,
      sfx: this.sfxOn,
      ambient: this.ambientOn,
      bounce: this.bounceOn,
      ambientLevel: this.level,
      ambientRunning: this.ambientTimer !== 0,
      ambientNotes: this.ambientNotes,
      bounceTicks: this.bounceTicks,
      hapticTicks: this.hapticTicks,
    };
  }
}
