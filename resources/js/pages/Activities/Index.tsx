import { Head, Link, router } from '@inertiajs/react';
import { Fragment, useState } from 'react';
import { sportBadge } from '../../components/activityStyles';
import type { ActivityRow } from '../../types/activities';

interface SkippedFile {
    file: string;
    error: string;
}

interface Props {
    activities: ActivityRow[];
    skipped: SkippedFile[];
}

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
    const d = new Date(iso);
    return `${WEEKDAYS[d.getUTCDay()]} ${d.getUTCDate()} ${MONTHS[d.getUTCMonth()].slice(0, 3)} · ${pad(d.getUTCHours())}:${pad(d.getUTCMinutes())}`;
}

function formatDuration(seconds: number): string {
    const h = Math.floor(seconds / 3600);
    const m = Math.floor((seconds % 3600) / 60);
    const s = seconds % 60;
    return h > 0 ? `${h}:${pad(m)}:${pad(s)}` : `${m}:${pad(s)}`;
}

function formatKm(meters: number): string {
    return `${(meters / 1000).toFixed(1)} km`;
}

function formatHm(seconds: number): string {
    const minutes = Math.round(seconds / 60);
    const h = Math.floor(minutes / 60);
    const m = minutes % 60;
    return h > 0 ? `${h}h ${pad(m)}m` : `${m}m`;
}

function monthLabel(key: string): string {
    const [year, month] = key.split('-').map(Number);
    return `${MONTHS[month - 1]} ${year}`;
}

export default function Index({ activities, skipped }: Props) {
    const [sport, setSport] = useState('all');
    const [selected, setSelected] = useState<string[]>([]);

    const toggleSelected = (id: string) => {
        setSelected((previous) =>
            previous.includes(id) ? previous.filter((value) => value !== id) : [...previous, id].slice(0, 2),
        );
    };

    const sportCounts = new Map<string, number>();
    for (const a of activities) {
        sportCounts.set(a.sport, (sportCounts.get(a.sport) ?? 0) + 1);
    }
    const sportFilters = [...sportCounts.entries()].sort((a, b) => b[1] - a[1]);

    const filtered = sport === 'all' ? activities : activities.filter((a) => a.sport === sport);

    const totalDistance = filtered.reduce((sum, a) => sum + a.distanceMeters, 0);
    const totalSeconds = filtered.reduce((sum, a) => sum + a.durationSeconds, 0);

    const months: { key: string; rows: ActivityRow[] }[] = [];
    for (const a of filtered) {
        const key = a.startedAt.slice(0, 7);
        const last = months[months.length - 1];
        if (last && last.key === key) {
            last.rows.push(a);
        } else {
            months.push({ key, rows: [a] });
        }
    }

    const showSwolf = filtered.some((a) => a.swolf !== '');
    const columnCount = showSwolf ? 10 : 9;

    const numeric = 'px-4 py-2.5 text-right tabular-nums whitespace-nowrap';
    const pill = 'rounded-full px-3 py-1 text-xs font-medium transition-colors cursor-pointer';
    const pillIdle =
        'border border-[#e3e3e0] text-[#706f6c] hover:border-[#c9c9c4] hover:text-[#1b1b18] dark:border-[#3E3E3A] dark:text-[#A1A09A] dark:hover:border-[#5a5a55] dark:hover:text-[#EDEDEC]';

    return (
        <>
            <Head title="Activities" />

            <div className="min-h-screen bg-[#FDFDFC] p-6 text-[#1b1b18] lg:p-10 dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto w-full max-w-6xl">
                    <div className="flex flex-wrap items-center justify-between gap-3">
                        <h1 className="text-2xl font-medium">Activities</h1>
                        <div className="flex flex-wrap items-center gap-2">
                            {selected.length === 2 && (
                                <Link
                                    href={`/activities/compare?${new URLSearchParams({ a: selected[0], b: selected[1] })}`}
                                    className="rounded-md bg-[#1b1b18] px-3 py-1.5 text-sm font-medium text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]"
                                >
                                    Compare selected
                                </Link>
                            )}
                            <Link
                                href="/activities/compare"
                                className="rounded-md border border-[#e3e3e0] bg-white px-3 py-1.5 text-sm font-medium hover:bg-[#f6f6f4] dark:border-[#3E3E3A] dark:bg-[#161615] dark:hover:bg-[#232322]"
                            >
                                Compare
                            </Link>
                        </div>
                    </div>

                    {activities.length > 0 && (
                        <div className="mt-3 flex flex-wrap items-center gap-2">
                            <button
                                type="button"
                                aria-pressed={sport === 'all'}
                                onClick={() => setSport('all')}
                                className={`${pill} ${
                                    sport === 'all'
                                        ? 'bg-[#1b1b18] text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]'
                                        : pillIdle
                                }`}
                            >
                                All {activities.length}
                            </button>
                            {sportFilters.map(([name, count]) => (
                                <button
                                    key={name}
                                    type="button"
                                    aria-pressed={sport === name}
                                    onClick={() => setSport(name)}
                                    className={`${pill} ${sport === name ? sportBadge(name) : pillIdle}`}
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

                    {activities.length === 0 ? (
                        <p className="mt-8 text-[#706f6c] dark:text-[#A1A09A]">No FIT files found.</p>
                    ) : (
                        <>
                            <div className="mt-5 grid grid-cols-3 gap-3">
                                <div className="rounded-lg border border-[#e3e3e0] bg-white px-4 py-3 dark:border-[#3E3E3A] dark:bg-[#161615]">
                                    <p className="text-xs tracking-wide text-[#706f6c] uppercase dark:text-[#A1A09A]">
                                        Activities
                                    </p>
                                    <p className="mt-1 text-lg font-medium tabular-nums">{filtered.length}</p>
                                </div>
                                <div className="rounded-lg border border-[#e3e3e0] bg-white px-4 py-3 dark:border-[#3E3E3A] dark:bg-[#161615]">
                                    <p className="text-xs tracking-wide text-[#706f6c] uppercase dark:text-[#A1A09A]">
                                        Distance
                                    </p>
                                    <p className="mt-1 text-lg font-medium tabular-nums">{formatKm(totalDistance)}</p>
                                </div>
                                <div className="rounded-lg border border-[#e3e3e0] bg-white px-4 py-3 dark:border-[#3E3E3A] dark:bg-[#161615]">
                                    <p className="text-xs tracking-wide text-[#706f6c] uppercase dark:text-[#A1A09A]">
                                        Time
                                    </p>
                                    <p className="mt-1 text-lg font-medium tabular-nums">{formatHm(totalSeconds)}</p>
                                </div>
                            </div>

                            <div className="mt-6 overflow-x-auto rounded-lg border border-[#e3e3e0] bg-white dark:border-[#3E3E3A] dark:bg-[#161615]">
                                <table className="w-full min-w-[760px] text-sm">
                                    <thead>
                                        <tr className="border-b border-[#e3e3e0] text-left text-xs tracking-wide text-[#706f6c] uppercase dark:border-[#3E3E3A] dark:text-[#A1A09A]">
                                            <th scope="col" className="px-4 py-3 font-medium">
                                                Compare
                                            </th>
                                            <th className="px-4 py-3 font-medium">Date</th>
                                            <th className="px-4 py-3 font-medium">Sport</th>
                                            <th className={`${numeric} font-medium`}>Duration</th>
                                            <th className={`${numeric} font-medium`}>Distance</th>
                                            <th className={`${numeric} font-medium`}>Pace / Speed</th>
                                            {showSwolf && <th className={`${numeric} font-medium`}>SWOLF</th>}
                                            <th className={`${numeric} font-medium`}>Avg HR</th>
                                            <th className={`${numeric} font-medium`}>Max HR</th>
                                            <th className={`${numeric} font-medium`}>Calories</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {months.map((month) => {
                                            const monthDistance = month.rows.reduce(
                                                (sum, a) => sum + a.distanceMeters,
                                                0,
                                            );
                                            const monthSeconds = month.rows.reduce(
                                                (sum, a) => sum + a.durationSeconds,
                                                0,
                                            );
                                            return (
                                                <Fragment key={month.key}>
                                                    <tr className="border-b border-[#e3e3e0] bg-[#f6f6f4] dark:border-[#3E3E3A] dark:bg-[#1a1a19]">
                                                        <td colSpan={columnCount} className="px-4 py-2">
                                                            <div className="flex items-baseline justify-between gap-4">
                                                                <span className="text-xs font-medium tracking-wide uppercase">
                                                                    {monthLabel(month.key)}
                                                                </span>
                                                                <span className="text-xs text-[#706f6c] dark:text-[#A1A09A]">
                                                                    {month.rows.length}{' '}
                                                                    {month.rows.length === 1
                                                                        ? 'activity'
                                                                        : 'activities'}{' '}
                                                                    · {formatKm(monthDistance)} ·{' '}
                                                                    {formatHm(monthSeconds)}
                                                                </span>
                                                            </div>
                                                        </td>
                                                    </tr>
                                                    {month.rows.map((a) => (
                                                        <tr
                                                            key={a.id}
                                                            onClick={(e) => {
                                                                if ((e.target as HTMLElement).closest('a, input'))
                                                                    return;
                                                                router.visit(`/activities/${a.id}`);
                                                            }}
                                                            className="cursor-pointer border-b border-[#e3e3e0] last:border-0 odd:bg-[#FDFDFC] even:bg-white hover:bg-[#f6f6f4] dark:border-[#3E3E3A] dark:odd:bg-[#161615] dark:even:bg-[#1a1a19] dark:hover:bg-[#232322]"
                                                        >
                                                            <td className="px-4 py-2.5 text-center">
                                                                <input
                                                                    type="checkbox"
                                                                    aria-label={`Select ${a.sport} on ${formatDate(a.startedAt)} (${a.file}) for comparison`}
                                                                    checked={selected.includes(a.id)}
                                                                    disabled={
                                                                        selected.length === 2 &&
                                                                        !selected.includes(a.id)
                                                                    }
                                                                    onClick={(e) => e.stopPropagation()}
                                                                    onChange={() => toggleSelected(a.id)}
                                                                />
                                                            </td>
                                                            <td className="px-4 py-2.5 whitespace-nowrap">
                                                                <Link
                                                                    href={`/activities/${a.id}`}
                                                                    className="font-medium hover:underline"
                                                                >
                                                                    {formatDate(a.startedAt)}
                                                                </Link>
                                                                <div className="mt-0.5 font-mono text-xs text-[#706f6c] dark:text-[#A1A09A]">
                                                                    {a.file}
                                                                </div>
                                                            </td>
                                                            <td className="px-4 py-2.5 whitespace-nowrap">
                                                                <span
                                                                    className={`inline-block rounded-full px-2.5 py-0.5 text-xs font-medium ${sportBadge(a.sport)}`}
                                                                >
                                                                    {a.sport}
                                                                </span>
                                                            </td>
                                                            <td className={numeric}>
                                                                {formatDuration(a.durationSeconds)}
                                                            </td>
                                                            <td className={numeric}>{a.distance}</td>
                                                            <td className={numeric}>{a.pace}</td>
                                                            {showSwolf && <td className={numeric}>{a.swolf || '-'}</td>}
                                                            <td className={numeric}>{a.avgHeartRate || '-'}</td>
                                                            <td className={numeric}>{a.maxHeartRate || '-'}</td>
                                                            <td className={numeric}>{a.calories || '-'}</td>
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
