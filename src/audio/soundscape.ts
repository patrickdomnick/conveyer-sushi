/**
 * Zero-asset procedural Web Audio soundscape & subtle iOS Taptic feedback for Conveyor Sushi.
 * Synthesizes warm wooden hyoshigi clacks, ceramic chimes, and Japanese Yo pentatonic flourishes.
 */

const YO_PENTATONIC_HZ = [293.66, 329.63, 392.0, 440.0, 523.25, 587.33, 659.25, 783.99];

export interface AudioDiagnostics {
  notesScheduled: number;
  muted: boolean;
}

export class SushiSoundscape {
  private ctx: AudioContext | null = null;
  private muted = false;
  private notesScheduled = 0;
  private satisfyStep = 0;

  private ensureContext(): AudioContext | null {
    if (this.muted) return null;
    if (!this.ctx) {
      const Ctor = window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
      if (!Ctor) return null;
      this.ctx = new Ctor();
    }
    if (this.ctx.state === 'suspended') {
      void this.ctx.resume().catch(() => {});
    }
    return this.ctx;
  }

  unlock(): void {
    this.ensureContext();
  }

  setMuted(muted: boolean): void {
    this.muted = muted;
  }

  isMuted(): boolean {
    return this.muted;
  }

  private haptic(ms: number | number[]): void {
    try {
      if (typeof navigator !== 'undefined' && 'vibrate' in navigator) {
        navigator.vibrate(ms);
      }
    } catch {
      // Unsupported on Safari desktop / restricted contexts
    }
  }

  private playTone(
    freq: number,
    dur: number,
    gainPeak: number,
    wave: OscillatorType = 'triangle',
    delay = 0,
    endFreq?: number,
  ): void {
    this.notesScheduled++;
    const ctx = this.ensureContext();
    if (!ctx) return;
    const now = ctx.currentTime + delay;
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
    gain.connect(ctx.destination);
    osc.start(now);
    osc.stop(now + dur + 0.02);
  }

  /** Crisp wooden/ceramic click when laying a single conveyor belt */
  playPlace(): void {
    this.playTone(420, 0.075, 0.14, 'triangle', 0, 560);
    this.playTone(880, 0.045, 0.06, 'sine', 0.005, 1120);
    this.haptic(8);
  }

  /** Richer double-lock wooden clack when upgrading to twin parallel conveyor belts */
  playDouble(): void {
    this.playTone(520, 0.08, 0.14, 'triangle', 0, 680);
    this.playTone(660, 0.09, 0.12, 'triangle', 0.055, 840);
    this.haptic([8, 28, 10]);
  }

  /** Soft descending slide when removing a belt */
  playRemove(): void {
    this.playTone(460, 0.09, 0.11, 'sine', 0, 260);
    this.haptic(6);
  }

  /** Subtle ceramic tap when selecting a station */
  playSelect(): void {
    this.playTone(640, 0.04, 0.06, 'sine', 0, 720);
  }

  /** Muted wooden thud when crossing or capacity guardrail rejects an action */
  playBlocked(): void {
    this.playTone(175, 0.11, 0.16, 'triangle', 0, 110);
    this.playTone(130, 0.10, 0.10, 'sine', 0.04, 95);
    this.haptic([14, 24, 14]);
  }

  /** Warm koto/ceramic chime when a station hits 0 remaining */
  playSatisfy(): void {
    const freq = YO_PENTATONIC_HZ[this.satisfyStep % YO_PENTATONIC_HZ.length];
    this.satisfyStep++;
    this.playTone(freq, 0.24, 0.12, 'sine', 0.02);
    this.playTone(freq * 2, 0.16, 0.045, 'triangle', 0.03);
  }

  /** Gentle rewind click on Undo */
  playUndo(): void {
    this.playTone(390, 0.07, 0.10, 'triangle', 0, 310);
    this.haptic(6);
  }

  /** Celebratory Japanese Yo pentatonic arpeggio when all 23 stations link into 1 network */
  playComplete(): void {
    const chord = [293.66, 392.0, 440.0, 587.33, 659.25, 880.0];
    chord.forEach((f, idx) => {
      this.playTone(f, 0.45, 0.12, 'sine', idx * 0.075);
      this.playTone(f * 2, 0.28, 0.04, 'triangle', idx * 0.075 + 0.02);
    });
    this.haptic([12, 40, 18, 40, 24]);
  }

  getDiagnostics(): AudioDiagnostics {
    return {
      notesScheduled: this.notesScheduled,
      muted: this.muted,
    };
  }
}
