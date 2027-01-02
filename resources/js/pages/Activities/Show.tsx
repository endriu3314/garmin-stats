import ActivityCharts, { type Series } from '../../components/ActivityCharts';
import RouteMap from '../../components/RouteMap';
import {
    hasSwimHeartRate,
    SwimHeartRateChart,
    SwimLengthsChart,
    SwimStrokeBreakdown,
    SwimTimeline,
    type Swim,
} from '../../components/SwimCharts';
import { Head, Link } from '@inertiajs/react';
import { Fragment, useState } from 'react';

interface MetricValue {
    key: string;
    label: string;
    value: string;
}

interface LapColumn {
    key: string;
    label: string;
}

interface HeartRateZone {
    zone: number;
    range: string;
    time: string;
    percent: number;
}

interface Session {
    sport: string;
    subSport: string;
    start: string;
    metrics: MetricValue[];
    heartRateZones: HeartRateZone[];
    heartRateZonesSource: string;
    lapColumns: LapColumn[];
    laps: string[][];
    lapIntervals: { start: number; end: number }[];
    lengthColumns: LapColumn[];
    lapLengths: string[][][];
    route: {
        points: [number, number][];
        time: number[];
        gradients: RouteGradient[];
    };
    swim: Swim;
    series: Series;
}

interface RouteGradient {
    key: string;
    label: string;
    unit: string;
    invert: boolean;
    values: (number | null)[];
}

interface FileMetadata {
    manufacturer?: string;
    productName?: string;
    productId?: number;
    serialNumber?: number;
    createdAt?: string;
    fileType?: string;
}

interface Props {
    activity: {
        id: string;
        sessions: Session[];
        fileMetadata?: FileMetadata;
    };
}

const sportBadge: Record<string, string> = {
    cycling: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-500/15 dark:text-emerald-300',
    swimming: 'bg-sky-100 text-sky-800 dark:bg-sky-500/15 dark:text-sky-300',
    walking: 'bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300',
    running: 'bg-rose-100 text-rose-800 dark:bg-rose-500/15 dark:text-rose-300',
};

const zoneColors = [
    'bg-zinc-300 dark:bg-zinc-600',
    'bg-sky-400 dark:bg-sky-500',
    'bg-emerald-400 dark:bg-emerald-500',
    'bg-amber-400 dark:bg-amber-500',
    'bg-orange-400 dark:bg-orange-500',
    'bg-red-400 dark:bg-red-500',
];

function fileMetadataFields(metadata?: FileMetadata) {
    if (!metadata) return [];
    return [
        { label: 'Manufacturer', value: metadata.manufacturer },
        { label: 'Product', value: metadata.productName },
        { label: 'Product ID', value: metadata.productId },
        { label: 'Serial number', value: metadata.serialNumber },
        { label: 'File created', value: metadata.createdAt },
        { label: 'File type', value: metadata.fileType },
    ].filter(({ value }) => value !== undefined);
}

function toMarkdown(activity: Props['activity']): string {
    const lines = [`Below is a Garmin activity (${activity.id}) exported from my FIT file. Please analyze it.`, ''];
    const metadata = fileMetadataFields(activity.fileMetadata);
    if (metadata.length > 0) {
        lines.push('## Device / FIT file', '');
        for (const { label, value } of metadata) lines.push(`- ${label}: ${value}`);
        lines.push('');
    }
    for (const s of activity.sessions) {
        const sport = s.subSport ? `${s.sport} (${s.subSport})` : s.sport;
        lines.push(`## ${sport} — ${s.start} (UTC)`, '');
        for (const m of s.metrics) lines.push(`- ${m.label}: ${m.value}`);
        if (s.heartRateZones.length > 0) {
            lines.push('', '### Heart rate zones', '');
            lines.push('| Zone | Range | Time | % |');
            lines.push('|---|---|---|---|');
            for (const z of s.heartRateZones)
                lines.push(`| Zone ${z.zone} | ${z.range} | ${z.time} | ${z.percent.toFixed(1)} |`);
            if (s.heartRateZonesSource) lines.push('', `_${s.heartRateZonesSource}_`);
        }
        if (s.laps.length > 0) {
            lines.push('', '### Laps', '');
            lines.push(`| # | ${s.lapColumns.map((c) => c.label).join(' | ')} |`);
            lines.push(`|---|${s.lapColumns.map(() => '---').join('|')}|`);
            s.laps.forEach((lap, i) => lines.push(`| ${i + 1} | ${lap.join(' | ')} |`));
            if (s.lapLengths.some((lengths) => lengths.length > 0)) {
                lines.push('', '### Lengths', '');
                lines.push(`| Lap | # | ${s.lengthColumns.map((c) => c.label).join(' | ')} |`);
                lines.push(`|---|---|${s.lengthColumns.map(() => '---').join('|')}|`);
                s.lapLengths.forEach((lengths, i) =>
                    lengths.forEach((len, j) => lines.push(`| ${i + 1} | ${j + 1} | ${len.join(' | ')} |`)),
                );
            }
        }
        lines.push('');
    }
    return lines.join('\n').trimEnd() + '\n';
}

export default function Show({ activity }: Props) {
    const first = activity.sessions[0];
    const metadata = fileMetadataFields(activity.fileMetadata);
    const [copied, setCopied] = useState(false);
    const [expanded, setExpanded] = useState<Set<string>>(new Set());
    const [hoveredTime, setHoveredTime] = useState<Record<number, number | null>>({});
    const [selectedLap, setSelectedLap] = useState<Record<number, number | null>>({});

    const hoverSession = (session: number, time: number | null) =>
        setHoveredTime((prev) => ((prev[session] ?? null) === time ? prev : { ...prev, [session]: time }));

    const focusLap = (session: number, lap: number | null) => {
        hoverSession(session, null);
        setSelectedLap((prev) => ({ ...prev, [session]: prev[session] === lap ? null : lap }));
    };

    const toggleLap = (key: string) =>
        setExpanded((prev) => {
            const next = new Set(prev);
            if (next.has(key)) {
                next.delete(key);
            } else {
                next.add(key);
            }
            return next;
        });

    const copy = async () => {
        await navigator.clipboard.writeText(toMarkdown(activity));
        setCopied(true);
        setTimeout(() => setCopied(false), 2000);
    };
    const numeric = 'px-4 py-2.5 text-right tabular-nums whitespace-nowrap';

    const sportLabel = (s: Session) => (
        <span className="inline-flex flex-wrap items-center gap-2">
            <span
                className={`rounded-full px-3 py-1 text-sm font-medium ${sportBadge[s.sport] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-500/15 dark:text-zinc-300'}`}
            >
                {s.sport}
            </span>
            {s.subSport && <span className="text-sm text-[#706f6c] dark:text-[#A1A09A]">{s.subSport}</span>}
        </span>
    );

    return (
        <>
            <Head title={first ? `${first.sport} ${first.start}` : activity.id} />

            <div className="min-h-screen bg-[#FDFDFC] p-6 text-[#1b1b18] lg:p-10 dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto w-full max-w-6xl">
                    <Link href="/activities" className="text-sm text-[#706f6c] hover:underline dark:text-[#A1A09A]">
                        &larr; All activities
                    </Link>

                    <div className="mt-4 flex items-center gap-3">
                        {first && sportLabel(first)}
                        <h1 className="text-2xl font-medium">{first ? first.start : activity.id}</h1>
                        <button
                            type="button"
                            onClick={copy}
                            className="ml-auto rounded-md border border-[#e3e3e0] bg-white px-3 py-1.5 text-sm font-medium hover:bg-[#f6f6f4] dark:border-[#3E3E3A] dark:bg-[#161615] dark:hover:bg-[#232322]"
                        >
                            {copied ? 'Copied!' : 'Copy for Claude'}
                        </button>
                    </div>
                    <p className="mt-1 font-mono text-xs text-[#706f6c] dark:text-[#A1A09A]">{activity.id}</p>
                    {metadata.length > 0 && (
                        <dl
                            aria-label="Device and FIT file metadata"
                            className="mt-3 flex flex-wrap gap-x-4 gap-y-1 text-xs text-[#706f6c] dark:text-[#A1A09A]"
                        >
                            {metadata.map(({ label, value }) => (
                                <div key={label} className="flex gap-1">
                                    <dt className="font-medium">{label}:</dt>
                                    <dd>{value}</dd>
                                </div>
                            ))}
                        </dl>
                    )}

                    {activity.sessions.map((s, i) => {
                        const hasSwim = s.swim.lengths.length > 0;
                        const hasSwimHr = hasSwimHeartRate(s.swim);
                        const hasZones = s.heartRateZones.length > 0;
                        const hasMap = s.route.points.length > 1;
                        const hasCharts = s.series.channels.length > 0;
                        const focusedLap = selectedLap[i];
                        const interval = focusedLap == null ? null : s.lapIntervals[focusedLap];
                        const focusInterval =
                            interval && focusedLap != null ? { ...interval, lap: focusedLap + 1 } : null;
                        const clearFocus = () => focusLap(i, null);
                        return (
                            <section key={i} className="mt-6">
                                {activity.sessions.length > 1 && (
                                    <h2 className="mb-3 flex items-center gap-3 text-lg font-medium">
                                        {sportLabel(s)}
                                        {s.start}
                                    </h2>
                                )}
                                <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
                                    {s.metrics.map((m) => (
                                        <div
                                            key={m.key}
                                            className="rounded-lg border border-[#e3e3e0] bg-white px-4 py-3 dark:border-[#3E3E3A] dark:bg-[#161615]"
                                        >
                                            <p className="text-xs tracking-wide text-[#706f6c] uppercase dark:text-[#A1A09A]">
                                                {m.label}
                                            </p>
                                            <p className="mt-1 text-lg font-medium tabular-nums">{m.value}</p>
                                        </div>
                                    ))}
                                </div>

                                {s.swim.intervals.length > 0 && (
                                    <div className="mt-6">
                                        <SwimTimeline swim={s.swim} />
                                    </div>
                                )}

                                {hasSwim && (
                                    <div className="mt-6 grid grid-cols-1 gap-6 lg:grid-cols-3">
                                        <div className="lg:col-span-2">
                                            <SwimLengthsChart swim={s.swim} />
                                        </div>
                                        <SwimStrokeBreakdown swim={s.swim} />
                                    </div>
                                )}

                                {hasMap && (
                                    <div className="mt-6">
                                        <h3 className="text-lg font-medium">Map</h3>
                                        <div className="relative z-0 isolate mt-3 overflow-hidden rounded-lg border border-[#e3e3e0] dark:border-[#3E3E3A]">
                                            <RouteMap
                                                key={`${activity.id}-${i}`}
                                                route={s.route}
                                                hoveredTime={hoveredTime[i]}
                                                focusInterval={focusInterval}
                                                onClearFocus={clearFocus}
                                            />
                                        </div>
                                    </div>
                                )}

                                {hasCharts && (
                                    <div className="mt-6">
                                        <ActivityCharts
                                            series={s.series}
                                            onHoverTime={hasMap ? (time) => hoverSession(i, time) : undefined}
                                            focusInterval={focusInterval}
                                            onClearFocus={clearFocus}
                                        />
                                    </div>
                                )}

                                {(hasSwimHr || hasZones) && (
                                    <div
                                        className={`mt-6 grid grid-cols-1 gap-6 ${hasSwimHr && hasZones ? 'lg:grid-cols-2' : ''}`}
                                    >
                                        <SwimHeartRateChart swim={s.swim} />
                                        {hasZones && (
                                            <div className="flex flex-col">
                                                <h3 className="text-lg font-medium">Heart rate zones</h3>
                                                <div className="mt-3 grow rounded-lg border border-[#e3e3e0] bg-white px-4 py-4 dark:border-[#3E3E3A] dark:bg-[#161615]">
                                                    <div className="space-y-2.5">
                                                        {s.heartRateZones.map((z) => (
                                                            <div
                                                                key={z.zone}
                                                                className="flex items-center gap-3 text-sm"
                                                            >
                                                                <span className="w-14 shrink-0 font-medium whitespace-nowrap">
                                                                    Zone {z.zone}
                                                                </span>
                                                                <span className="w-24 shrink-0 tabular-nums whitespace-nowrap text-[#706f6c] dark:text-[#A1A09A]">
                                                                    {z.range}
                                                                </span>
                                                                <div className="h-2.5 min-w-0 flex-1 overflow-hidden rounded-full bg-[#f0efec] dark:bg-[#232322]">
                                                                    <div
                                                                        className={`h-full rounded-full ${zoneColors[z.zone] ?? zoneColors[zoneColors.length - 1]}`}
                                                                        style={{
                                                                            width: `${z.percent > 0 ? Math.max(z.percent, 1) : 0}%`,
                                                                        }}
                                                                    />
                                                                </div>
                                                                <span className="w-16 shrink-0 text-right tabular-nums">
                                                                    {z.time}
                                                                </span>
                                                                <span className="w-14 shrink-0 text-right tabular-nums text-[#706f6c] dark:text-[#A1A09A]">
                                                                    {z.percent.toFixed(1)}%
                                                                </span>
                                                            </div>
                                                        ))}
                                                    </div>
                                                    {s.heartRateZonesSource && (
                                                        <p className="mt-3 text-xs text-[#706f6c] dark:text-[#A1A09A]">
                                                            {s.heartRateZonesSource}
                                                        </p>
                                                    )}
                                                </div>
                                            </div>
                                        )}
                                    </div>
                                )}

                                {s.laps.length > 0 && (
                                    <div className="mt-6">
                                        <div className="flex items-center gap-3">
                                            <h3 className="text-lg font-medium">Laps</h3>
                                            {focusInterval && (
                                                <button
                                                    type="button"
                                                    onClick={clearFocus}
                                                    className="text-xs font-medium underline"
                                                >
                                                    Reset zoom
                                                </button>
                                            )}
                                        </div>
                                        <div className="mt-3 overflow-x-auto rounded-lg border border-[#e3e3e0] bg-white dark:border-[#3E3E3A] dark:bg-[#161615]">
                                            <table className="w-full min-w-[680px] text-sm">
                                                <thead>
                                                    <tr className="border-b border-[#e3e3e0] text-left text-xs tracking-wide text-[#706f6c] uppercase dark:border-[#3E3E3A] dark:text-[#A1A09A]">
                                                        <th className="px-4 py-3 font-medium">#</th>
                                                        {s.lapColumns.map((c) => (
                                                            <th
                                                                key={c.key}
                                                                className={`${c.key === 'start' ? 'px-4 py-2.5 whitespace-nowrap' : numeric} font-medium`}
                                                            >
                                                                {c.label}
                                                            </th>
                                                        ))}
                                                    </tr>
                                                </thead>
                                                <tbody>
                                                    {s.laps.map((lap, j) => {
                                                        const lengths = s.lapLengths[j] ?? [];
                                                        const expandable = lengths.length > 0;
                                                        const key = `${i}-${j}`;
                                                        const open = expanded.has(key);
                                                        const focusable = (hasMap || hasCharts) && !!s.lapIntervals[j];
                                                        const selected = focusedLap === j;
                                                        return (
                                                            <Fragment key={j}>
                                                                <tr
                                                                    onClick={
                                                                        focusable
                                                                            ? () => focusLap(i, j)
                                                                            : expandable
                                                                              ? () => toggleLap(key)
                                                                              : undefined
                                                                    }
                                                                    className={`border-b border-[#e3e3e0] last:border-0 dark:border-[#3E3E3A] ${selected ? 'bg-sky-100 dark:bg-sky-500/20' : 'odd:bg-[#FDFDFC] even:bg-white hover:bg-[#f6f6f4] dark:odd:bg-[#161615] dark:even:bg-[#1a1a19] dark:hover:bg-[#232322]'} ${focusable || expandable ? 'cursor-pointer' : ''}`}
                                                                >
                                                                    <td className="px-4 py-2.5">
                                                                        <span className="flex items-center gap-1.5">
                                                                            {expandable ? (
                                                                                <button
                                                                                    type="button"
                                                                                    aria-expanded={open}
                                                                                    aria-label={`Toggle lengths for lap ${j + 1}`}
                                                                                    onClick={(e) => {
                                                                                        e.stopPropagation();
                                                                                        toggleLap(key);
                                                                                    }}
                                                                                    className="flex w-2.5 text-[#706f6c] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:text-[#EDEDEC]"
                                                                                >
                                                                                    <svg
                                                                                        viewBox="0 0 8 8"
                                                                                        className={`h-2.5 w-2.5 transition-transform ${open ? 'rotate-90' : ''}`}
                                                                                        fill="currentColor"
                                                                                    >
                                                                                        <path d="M1 0l6 4-6 4z" />
                                                                                    </svg>
                                                                                </button>
                                                                            ) : (
                                                                                <span aria-hidden className="w-2.5" />
                                                                            )}
                                                                            {focusable ? (
                                                                                <button
                                                                                    type="button"
                                                                                    aria-label={`Focus lap ${j + 1}`}
                                                                                    aria-pressed={selected}
                                                                                    onClick={(e) => {
                                                                                        e.stopPropagation();
                                                                                        focusLap(i, j);
                                                                                    }}
                                                                                    className="font-medium hover:underline focus-visible:underline"
                                                                                >
                                                                                    {j + 1}
                                                                                </button>
                                                                            ) : (
                                                                                j + 1
                                                                            )}
                                                                        </span>
                                                                    </td>
                                                                    {lap.map((cell, k) => (
                                                                        <td
                                                                            key={k}
                                                                            className={
                                                                                s.lapColumns[k].key === 'start'
                                                                                    ? 'px-4 py-2.5 whitespace-nowrap'
                                                                                    : numeric
                                                                            }
                                                                        >
                                                                            {cell}
                                                                        </td>
                                                                    ))}
                                                                </tr>
                                                                {open && (
                                                                    <tr className="border-b border-[#e3e3e0] bg-[#f6f6f4] dark:border-[#3E3E3A] dark:bg-[#1a1a19]">
                                                                        <td
                                                                            colSpan={s.lapColumns.length + 1}
                                                                            className="px-4 py-3"
                                                                        >
                                                                            <table className="w-full text-sm">
                                                                                <thead>
                                                                                    <tr className="border-b border-[#e3e3e0] text-left text-xs tracking-wide text-[#706f6c] uppercase dark:border-[#3E3E3A] dark:text-[#A1A09A]">
                                                                                        <th className="px-4 py-2 font-medium">
                                                                                            #
                                                                                        </th>
                                                                                        {s.lengthColumns.map((c) => (
                                                                                            <th
                                                                                                key={c.key}
                                                                                                className={`${numeric} font-medium`}
                                                                                            >
                                                                                                {c.label}
                                                                                            </th>
                                                                                        ))}
                                                                                    </tr>
                                                                                </thead>
                                                                                <tbody>
                                                                                    {lengths.map((len, n) => (
                                                                                        <tr
                                                                                            key={n}
                                                                                            className={`border-b border-[#e3e3e0] last:border-0 dark:border-[#3E3E3A] ${len[0] === 'Rest' ? 'text-[#A1A09A] dark:text-[#706f6c]' : ''}`}
                                                                                        >
                                                                                            <td className="px-4 py-1.5">
                                                                                                {n + 1}
                                                                                            </td>
                                                                                            {len.map((cell, k) => (
                                                                                                <td
                                                                                                    key={k}
                                                                                                    className={`${numeric} py-1.5`}
                                                                                                >
                                                                                                    {cell}
                                                                                                </td>
                                                                                            ))}
                                                                                        </tr>
                                                                                    ))}
                                                                                </tbody>
                                                                            </table>
                                                                        </td>
                                                                    </tr>
                                                                )}
                                                            </Fragment>
                                                        );
                                                    })}
                                                </tbody>
                                            </table>
                                        </div>
                                    </div>
                                )}
                            </section>
                        );
                    })}
                </main>
            </div>
        </>
    );
}
