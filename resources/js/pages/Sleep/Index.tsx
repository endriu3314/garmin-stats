import SleepCharts, { type SleepNight } from '../../components/SleepCharts';
import { Head, Link } from '@inertiajs/react';
import { Fragment, useState } from 'react';

interface SkippedFile {
    file: string;
    error: string;
}

interface Props {
    nights: SleepNight[];
    skipped: SkippedFile[];
}

const qualityBadge: Record<string, string> = {
    excellent: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-500/15 dark:text-emerald-300',
    good: 'bg-sky-100 text-sky-800 dark:bg-sky-500/15 dark:text-sky-300',
    fair: 'bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300',
    poor: 'bg-rose-100 text-rose-800 dark:bg-rose-500/15 dark:text-rose-300',
};

const badgeFallback = 'bg-zinc-100 text-zinc-700 dark:bg-zinc-500/15 dark:text-zinc-300';

const WEEKDAYS = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat'];
const MONTHS = [
    'January',
    'February',
    'March',
    'April',
    'May',
    'June',
    'July',
    'August',
    'September',
    'October',
    'November',
    'December',
];

const pad = (n: number) => String(n).padStart(2, '0');

function formatDate(iso: string): string {
    const [year, month, day] = iso.split('-').map(Number);
    const d = new Date(Date.UTC(year, month - 1, day));
    return `${WEEKDAYS[d.getUTCDay()]} ${day} ${MONTHS[month - 1].slice(0, 3)}`;
}

function monthLabel(key: string): string {
    const [year, month] = key.split('-').map(Number);
    return `${MONTHS[month - 1]} ${year}`;
}

function formatDuration(minutes: number): string {
    const rounded = Math.round(minutes);
    const h = Math.floor(rounded / 60);
    const m = rounded % 60;
    return h > 0 ? `${h}h ${pad(m)}m` : `${m}m`;
}

function formatSigned(v: number | null): string {
    if (v == null) return '-';
    return v > 0 ? `+${v}` : String(v);
}

function average(values: (number | null)[]): number | null {
    const present = values.filter((v): v is number => v !== null);
    if (present.length === 0) return null;
    return present.reduce((sum, v) => sum + v, 0) / present.length;
}

export default function Index({ nights, skipped }: Props) {
    const [quality, setQuality] = useState('all');

    const qualityCounts = new Map<string, number>();
    for (const n of nights) {
        if (!n.quality) continue;
        qualityCounts.set(n.quality, (qualityCounts.get(n.quality) ?? 0) + 1);
    }
    const qualityFilters = [...qualityCounts.entries()].sort((a, b) => b[1] - a[1]);

    const filtered = quality === 'all' ? nights : nights.filter((n) => n.quality === quality);

    const avgScore = average(filtered.map((n) => n.score));
    const avgDuration = average(filtered.map((n) => n.durationMinutes));
    const avgRhr = average(filtered.map((n) => n.restingHeartRate));

    const months: { key: string; rows: SleepNight[] }[] = [];
    for (const n of filtered) {
        const key = n.date.slice(0, 7);
        const last = months[months.length - 1];
        if (last && last.key === key) {
            last.rows.push(n);
        } else {
            months.push({ key, rows: [n] });
        }
    }

    const numeric = 'px-4 py-2.5 text-right tabular-nums whitespace-nowrap';
    const pill = 'rounded-full px-3 py-1 text-xs font-medium transition-colors cursor-pointer';
    const pillIdle =
        'border border-[#e3e3e0] text-[#706f6c] hover:border-[#c9c9c4] hover:text-[#1b1b18] dark:border-[#3E3E3A] dark:text-[#A1A09A] dark:hover:border-[#5a5a55] dark:hover:text-[#EDEDEC]';

    return (
        <>
            <Head title="Sleep" />

            <div className="min-h-screen bg-[#FDFDFC] p-6 text-[#1b1b18] lg:p-10 dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto w-full max-w-6xl">
                    <div className="flex items-baseline justify-between gap-4">
                        <h1 className="text-2xl font-medium">Sleep</h1>
                        <Link
                            href="/activities"
                            className="text-sm text-[#706f6c] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:text-[#EDEDEC]"
                        >
                            Activities →
                        </Link>
                    </div>

                    {nights.length > 0 && qualityFilters.length > 0 && (
                        <div className="mt-3 flex flex-wrap items-center gap-2">
                            <button
                                type="button"
                                aria-pressed={quality === 'all'}
                                onClick={() => setQuality('all')}
                                className={`${pill} ${
                                    quality === 'all'
                                        ? 'bg-[#1b1b18] text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]'
                                        : pillIdle
                                }`}
                            >
                                All {nights.length}
                            </button>
                            {qualityFilters.map(([name, count]) => (
                                <button
                                    key={name}
                                    type="button"
                                    aria-pressed={quality === name}
                                    onClick={() => setQuality(name)}
                                    className={`${pill} ${
                                        quality === name
                                            ? (qualityBadge[name.toLowerCase()] ?? badgeFallback)
                                            : pillIdle
                                    }`}
                                >
                                    {name} {count}
                                </button>
                            ))}
                        </div>
                    )}

                    {skipped.length > 0 && (
                        <div className="mt-4 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-300">
                            <p className="font-medium">Some files could not be read:</p>
                            <ul className="mt-1 list-inside list-disc">
                                {skipped.map((s) => (
                                    <li key={s.file}>
                                        <span className="font-mono">{s.file}</span>: {s.error}
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}

                    {nights.length === 0 ? (
                        <p className="mt-8 text-[#706f6c] dark:text-[#A1A09A]">No sleep CSV files found.</p>
                    ) : (
                        <>
                            <div className="mt-5 grid grid-cols-2 gap-3 sm:grid-cols-4">
                                <div className="rounded-lg border border-[#e3e3e0] bg-white px-4 py-3 dark:border-[#3E3E3A] dark:bg-[#161615]">
                                    <p className="text-xs tracking-wide text-[#706f6c] uppercase dark:text-[#A1A09A]">
                                        Nights
                                    </p>
                                    <p className="mt-1 text-lg font-medium tabular-nums">{filtered.length}</p>
                                </div>
                                <div className="rounded-lg border border-[#e3e3e0] bg-white px-4 py-3 dark:border-[#3E3E3A] dark:bg-[#161615]">
                                    <p className="text-xs tracking-wide text-[#706f6c] uppercase dark:text-[#A1A09A]">
                                        Avg Score
                                    </p>
                                    <p className="mt-1 text-lg font-medium tabular-nums">
                                        {avgScore != null ? Math.round(avgScore) : '-'}
                                    </p>
                                </div>
                                <div className="rounded-lg border border-[#e3e3e0] bg-white px-4 py-3 dark:border-[#3E3E3A] dark:bg-[#161615]">
                                    <p className="text-xs tracking-wide text-[#706f6c] uppercase dark:text-[#A1A09A]">
                                        Avg Duration
                                    </p>
                                    <p className="mt-1 text-lg font-medium tabular-nums">
                                        {avgDuration != null ? formatDuration(avgDuration) : '-'}
                                    </p>
                                </div>
                                <div className="rounded-lg border border-[#e3e3e0] bg-white px-4 py-3 dark:border-[#3E3E3A] dark:bg-[#161615]">
                                    <p className="text-xs tracking-wide text-[#706f6c] uppercase dark:text-[#A1A09A]">
                                        Avg Resting HR
                                    </p>
                                    <p className="mt-1 text-lg font-medium tabular-nums">
                                        {avgRhr != null ? `${Math.round(avgRhr)} bpm` : '-'}
                                    </p>
                                </div>
                            </div>

                            <SleepCharts nights={filtered} />

                            <div className="mt-6 overflow-x-auto rounded-lg border border-[#e3e3e0] bg-white dark:border-[#3E3E3A] dark:bg-[#161615]">
                                <table className="w-full min-w-[980px] text-sm">
                                    <thead>
                                        <tr className="border-b border-[#e3e3e0] text-left text-xs tracking-wide text-[#706f6c] uppercase dark:border-[#3E3E3A] dark:text-[#A1A09A]">
                                            <th className="px-4 py-3 font-medium">Date</th>
                                            <th className={`${numeric} font-medium`}>Score</th>
                                            <th className="px-4 py-3 font-medium">Quality</th>
                                            <th className={`${numeric} font-medium`}>Duration</th>
                                            <th className={`${numeric} font-medium`}>Sleep Need</th>
                                            <th className={`${numeric} font-medium`}>Bedtime</th>
                                            <th className={`${numeric} font-medium`}>Wake Time</th>
                                            <th className={`${numeric} font-medium`}>RHR</th>
                                            <th className={`${numeric} font-medium`}>Body Battery</th>
                                            <th className={`${numeric} font-medium`}>Pulse Ox</th>
                                            <th className={`${numeric} font-medium`}>Respiration</th>
                                            <th className="px-4 py-3 font-medium">HRV Status</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {months.map((month) => {
                                            const monthScore = average(month.rows.map((n) => n.score));
                                            const monthDuration = average(month.rows.map((n) => n.durationMinutes));
                                            return (
                                                <Fragment key={month.key}>
                                                    <tr className="border-b border-[#e3e3e0] bg-[#f6f6f4] dark:border-[#3E3E3A] dark:bg-[#1a1a19]">
                                                        <td colSpan={12} className="px-4 py-2">
                                                            <div className="flex items-baseline justify-between gap-4">
                                                                <span className="text-xs font-medium tracking-wide uppercase">
                                                                    {monthLabel(month.key)}
                                                                </span>
                                                                <span className="text-xs text-[#706f6c] dark:text-[#A1A09A]">
                                                                    {month.rows.length}{' '}
                                                                    {month.rows.length === 1 ? 'night' : 'nights'}
                                                                    {monthScore != null
                                                                        ? ` · avg score ${Math.round(monthScore)}`
                                                                        : ''}
                                                                    {monthDuration != null
                                                                        ? ` · avg ${formatDuration(monthDuration)}`
                                                                        : ''}
                                                                </span>
                                                            </div>
                                                        </td>
                                                    </tr>
                                                    {month.rows.map((n) => (
                                                        <tr
                                                            key={n.date}
                                                            className="border-b border-[#e3e3e0] last:border-0 odd:bg-[#FDFDFC] even:bg-white dark:border-[#3E3E3A] dark:odd:bg-[#161615] dark:even:bg-[#1a1a19]"
                                                        >
                                                            <td className="px-4 py-2.5 whitespace-nowrap">
                                                                <div className="font-medium">{formatDate(n.date)}</div>
                                                                <div className="mt-0.5 font-mono text-xs text-[#706f6c] dark:text-[#A1A09A]">
                                                                    {n.file}
                                                                </div>
                                                            </td>
                                                            <td className={`${numeric} font-medium`}>
                                                                {n.score != null ? n.score : '-'}
                                                            </td>
                                                            <td className="px-4 py-2.5 whitespace-nowrap">
                                                                {n.quality ? (
                                                                    <span
                                                                        className={`inline-block rounded-full px-2.5 py-0.5 text-xs font-medium ${qualityBadge[n.quality.toLowerCase()] ?? badgeFallback}`}
                                                                    >
                                                                        {n.quality}
                                                                    </span>
                                                                ) : (
                                                                    <span className="text-[#706f6c] dark:text-[#A1A09A]">
                                                                        -
                                                                    </span>
                                                                )}
                                                            </td>
                                                            <td className={numeric}>{n.duration || '-'}</td>
                                                            <td className={numeric}>{n.sleepNeed || '-'}</td>
                                                            <td className={numeric}>{n.bedtime || '-'}</td>
                                                            <td className={numeric}>{n.wakeTime || '-'}</td>
                                                            <td className={numeric}>
                                                                {n.restingHeartRate != null ? n.restingHeartRate : '-'}
                                                            </td>
                                                            <td className={numeric}>{formatSigned(n.bodyBattery)}</td>
                                                            <td className={numeric}>
                                                                {n.pulseOx != null ? `${n.pulseOx}%` : '-'}
                                                            </td>
                                                            <td className={numeric}>
                                                                {n.respiration != null ? n.respiration : '-'}
                                                            </td>
                                                            <td className="px-4 py-2.5 whitespace-nowrap">
                                                                {n.hrvStatus || '-'}
                                                            </td>
                                                        </tr>
                                                    ))}
                                                </Fragment>
                                            );
                                        })}
                                    </tbody>
                                </table>
                            </div>
                        </>
                    )}
                </main>
            </div>
        </>
    );
}
