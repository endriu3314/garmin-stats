export const card =
    'grow rounded-lg border border-[#e3e3e0] bg-white px-4 py-4 dark:border-[#3E3E3A] dark:bg-[#161615]';
export const tip =
    'rounded-md border border-[#e3e3e0] bg-white px-3 py-2 text-xs shadow-lg dark:border-[#3E3E3A] dark:bg-[#1a1a19]';
export const muted = 'text-[#706f6c] dark:text-[#A1A09A]';
export const tick = { fill: 'currentColor', fontSize: 12 };

export function formatPace(seconds: number): string {
    const t = Math.round(seconds);
    return `${Math.floor(t / 60)}:${String(t % 60).padStart(2, '0')}`;
}

export function formatClock(seconds: number): string {
    const t = Math.round(seconds);
    const h = Math.floor(t / 3600);
    const m = Math.floor((t % 3600) / 60);
    const s = t % 60;
    return h > 0
        ? `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
        : `${m}:${String(s).padStart(2, '0')}`;
}

export type TimeMode = 'moving' | 'elapsed';

export interface Pause {
    start: number; // seconds since session start
    duration: number;
}
