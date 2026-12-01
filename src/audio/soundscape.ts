/**
 * Zero-asset procedural Web Audio soundscape & iOS Taptic Engine switch feedback.
 */

const YO_PENTATONIC_HZ = [293.66, 329.63, 392.0, 440.0, 523.25, 587.33, 659.25, 783.99];

export interface AudioDiagnostics {
  notesScheduled: number;
  muted: boolean;
  haptics: boolean;
}

export class SushiSoundscape {
  private ctx: AudioContext | null = null;
  private muted = false;
  private hapticsEnabled = true;
  private notesScheduled = 0;
  private satisfyStep = 0;

  private ensureContext(): AudioContext | null {
    if (this.muted) return null;
    if (!this.ctx) {
      const Ctor =
        window.AudioContext ?? (window as unknown as { webkitAudioContext?: typeof AudioContext }).webkitAudioContext;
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

  setHapticsEnabled(enabled: boolean): void {
    this.hapticsEnabled = enabled;
  }

  isHapticsEnabled(): boolean {
    return this.hapticsEnabled;
  }

  private haptic(ms: number | number[]): void {
    if (!this.hapticsEnabled) return;
    try {
      // iOS 26.5+ native Taptic click via switch input
      const sw = document.getElementById('ios-haptic-switch') as HTMLInputElement | null;
      if (sw) {
        sw.checked = !sw.checked;
      }
      if (typeof navigator !== 'undefined' && 'vibrate' in navigator) {
        navigator.vibrate(ms);
      }
    } catch {
      // Unsupported on desktop browsers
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

  playPlace(): void {
    this.playTone(420, 0.075, 0.14, 'triangle', 0, 560);
    this.playTone(880, 0.045, 0.06, 'sine', 0.005, 1120);
    this.haptic(8);
  }

  playDouble(): void {
    this.playTone(520, 0.08, 0.14, 'triangle', 0, 680);
    this.playTone(660, 0.09, 0.12, 'triangle', 0.055, 840);
    this.haptic([8, 28, 10]);
  }

  playRemove(): void {
    this.playTone(460, 0.09, 0.11, 'sine', 0, 260);
    this.haptic(6);
  }

  playSelect(): void {
    this.playTone(640, 0.04, 0.06, 'sine', 0, 720);
  }

  playBlocked(): void {
    this.playTone(175, 0.11, 0.16, 'triangle', 0, 110);
    this.playTone(130, 0.1, 0.1, 'sine', 0.04, 95);
    this.haptic([14, 24, 14]);
  }

  playSatisfy(): void {
    const freq = YO_PENTATONIC_HZ[this.satisfyStep % YO_PENTATONIC_HZ.length];
    this.satisfyStep++;
    this.playTone(freq, 0.24, 0.12, 'sine', 0.02);
    this.playTone(freq * 2, 0.16, 0.045, 'triangle', 0.03);
  }

  playUndo(): void {
    this.playTone(390, 0.07, 0.1, 'triangle', 0, 310);
    this.haptic(6);
  }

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
      haptics: this.hapticsEnabled,
    };
  }
}
