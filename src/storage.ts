/**
 * 100% Chill local persistence (no points, no scores, no timers, no leaderboards).
 * Stores only completed Campaign level IDs, completed Daily dates, and user preferences.
 */

const STORAGE_KEY = 'conveyor-sushi-chill-v1';

export interface ChillProgress {
  completedCampaignIds: number[];
  completedDailyKeys: string[]; // 'YYYY-MM-DD'
  muted: boolean;
  haptics: boolean;
  sfx: boolean; // menu: individual effect toggles (in-game there is only the master mute)
  ambient: boolean;
  bounceSfx: boolean;
  themeOverride: number | null; // null = Auto (world theme), or 0..3
}

const DEFAULT_STATE: ChillProgress = {
  completedCampaignIds: [],
  completedDailyKeys: [],
  muted: false,
  haptics: true,
  sfx: true,
  ambient: true,
  bounceSfx: true,
  themeOverride: null,
};

export function loadProgress(): ChillProgress {
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (!raw) return { ...DEFAULT_STATE };
    const parsed = JSON.parse(raw) as Partial<ChillProgress>;
    return {
      completedCampaignIds: Array.isArray(parsed.completedCampaignIds)
        ? parsed.completedCampaignIds.filter((n) => typeof n === 'number')
        : [],
      completedDailyKeys: Array.isArray(parsed.completedDailyKeys)
        ? parsed.completedDailyKeys.filter((s) => typeof s === 'string')
        : [],
      muted: Boolean(parsed.muted),
      haptics: parsed.haptics !== false,
      sfx: parsed.sfx !== false,
      ambient: parsed.ambient !== false,
      bounceSfx: parsed.bounceSfx !== false,
      themeOverride:
        typeof parsed.themeOverride === 'number' && parsed.themeOverride >= 0 && parsed.themeOverride <= 3
          ? parsed.themeOverride
          : null,
    };
  } catch {
    return { ...DEFAULT_STATE };
  }
}

export function saveProgress(state: ChillProgress): void {
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
  } catch {
    // Ignore private-mode quota errors
  }
}

export function markCampaignComplete(state: ChillProgress, levelId: number): ChillProgress {
  if (state.completedCampaignIds.includes(levelId)) return state;
  const next: ChillProgress = {
    ...state,
    completedCampaignIds: [...state.completedCampaignIds, levelId].sort((a, b) => a - b),
  };
  saveProgress(next);
  return next;
}

export function markDailyComplete(state: ChillProgress, dateStr: string): ChillProgress {
  if (state.completedDailyKeys.includes(dateStr)) return state;
  const next: ChillProgress = {
    ...state,
    completedDailyKeys: [dateStr, ...state.completedDailyKeys],
  };
  saveProgress(next);
  return next;
}

export function nextUncompletedCampaignId(state: ChillProgress, totalLevels: number): number {
  const done = new Set(state.completedCampaignIds);
  for (let i = 0; i < totalLevels; i++) {
    if (!done.has(i)) return i;
  }
  return 0;
}

export interface DailyDateInfo {
  dateKey: number; // YYYYMMDD
  iso: string; // YYYY-MM-DD
  label: string; // e.g. "Dec 1"
}

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

export function dailyInfoForDate(d: Date): DailyDateInfo {
  const y = d.getFullYear();
  const m = d.getMonth() + 1;
  const day = d.getDate();
  const dateKey = y * 10000 + m * 100 + day;
  const iso = `${y}-${String(m).padStart(2, '0')}-${String(day).padStart(2, '0')}`;
  const label = `${MONTHS[m - 1]} ${day}`;
  return { dateKey, iso, label };
}

export function getTodayDailyInfo(): DailyDateInfo {
  return dailyInfoForDate(new Date());
}

export function getRecentDailyDates(count = 14): DailyDateInfo[] {
  const out: DailyDateInfo[] = [];
  const now = new Date();
  for (let i = 0; i < count; i++) {
    const d = new Date(now.getFullYear(), now.getMonth(), now.getDate() - i);
    out.push(dailyInfoForDate(d));
  }
  return out;
}

export function parseSeedString(raw: string): number {
  const cleaned = raw.trim().replace(/^#/, '');
  if (!cleaned) return generateRandomSeed();
  if (/^\d+$/.test(cleaned)) {
    const n = Number(cleaned);
    if (Number.isFinite(n) && n > 0) return (n >>> 0) || 1;
  }
  let h = 0x811c9dc5;
  for (let i = 0; i < cleaned.length; i++) {
    h ^= cleaned.charCodeAt(i);
    h = Math.imul(h, 0x01000193) >>> 0;
  }
  return (h >>> 0) || 1;
}

export function generateRandomSeed(): number {
  const buf = new Uint32Array(1);
  crypto.getRandomValues(buf);
  return 100000 + (buf[0] % 900000);
}
