import { Head, Link } from '@inertiajs/react';
import { useState } from 'react';
import { Bar, BarChart, CartesianGrid, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { card, muted, tick, tip } from '../../components/charts';
import SportFilters, { togglePill } from '../../components/SportFilters';
import { sportBadge } from '../../components/activityStyles';
import TrainingNavigation from '../../components/TrainingNavigation';

interface Activity {
    id: string;
    sport: string;
    startedAt: string;
    durationSeconds: number;
    distanceMeters: number;
    elevationMeters: number;
    hrZoneSeconds: number[];
}

const bestKeys = [
    'swim-50m',
    'swim-100m',
    'swim-200m',
    'swim-400m',
    'swim-1000m',
    'swim-1500m',
    'distance-1k',
    'distance-5k',
    'distance-10k',
    'power-20m',
    'power-5m',
] as const;
type BestKey = (typeof bestKeys)[number];

interface PersonalBest {
    key: BestKey;
    label: string;
    sport: string;
    value: string;
    rawValue: number;
    detail: string;
    activityId: string;
    startedAt: string;
}

interface Props {
    activities: Activity[];
    personalBests: PersonalBest[];
    skipped: { file: string; error: string }[];
}

type Period = 'Weekly' | 'Monthly';
const periods = ['Weekly', 'Monthly'] as const;
const zones = [
    { label: 'Z0', color: '#a1a1aa' },
    { label: 'Z1', color: '#0ea5e9' },
    { label: 'Z2', color: '#10b981' },
    { label: 'Z3', color: '#f59e0b' },
    { label: 'Z4', color: '#f97316' },
    { label: 'Z5', color: '#ef4444' },
] as const;

const day = 86400000;
const number = new Intl.NumberFormat('en', { maximumFractionDigits: 1 });
const shortDate = new Intl.DateTimeFormat('en', { month: 'short', day: 'numeric', timeZone: 'UTC' });
const fullDate = new Intl.DateTimeFormat('en', {
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    timeZone: 'UTC',
});
const monthDate = new Intl.DateTimeFormat('en', { month: 'short', year: 'numeric', timeZone: 'UTC' });

function formatDuration(seconds: number): string {
    if (seconds > 0 && seconds < 60) return `${seconds}s`;
    const minutes = Math.round(seconds / 60);
    const hours = Math.floor(minutes / 60);
    return hours > 0 ? `${hours}h ${minutes % 60}m` : `${minutes}m`;
}

const volumeMetrics = [
    {
        label: 'Distance',
        key: 'distanceMeters',
        unit: 'km',
        scale: 1000,
        format: (meters: number) => `${number.format(meters / 1000)} km`,
    },
    { label: 'Time', key: 'durationSeconds', unit: 'h', scale: 3600, format: formatDuration },
    {
        label: 'Elevation',
        key: 'elevationMeters',
        unit: 'm',
        scale: 1,
        format: (meters: number) => `${number.format(meters)} m`,
    },
] as const;
type Metric = (typeof volumeMetrics)[number];

function totals() {
    return { durationSeconds: 0, distanceMeters: 0, elevationMeters: 0, hrZoneSeconds: zones.map(() => 0) };
}

type Bucket = ReturnType<typeof totals> & { start: number };

function addActivity(target: ReturnType<typeof totals>, activity: Activity) {
    target.durationSeconds += activity.durationSeconds;
    target.distanceMeters += activity.distanceMeters;
    target.elevationMeters += activity.elevationMeters;
    for (let i = 0; i < zones.length; i++) {
        target.hrZoneSeconds[i] += activity.hrZoneSeconds[i] ?? 0;
    }
}

function bucketStart(startedAt: string, period: Period): number {
    const date = new Date(startedAt);
    date.setUTCHours(0, 0, 0, 0);
    if (period === 'Monthly') return date.setUTCDate(1);
    return date.setUTCDate(date.getUTCDate() - ((date.getUTCDay() + 6) % 7));
}

function nextBucket(start: number, period: Period): number {
    if (period === 'Weekly') return start + 7 * day;
    const date = new Date(start);
    return date.setUTCMonth(date.getUTCMonth() + 1);
}

function aggregate(activities: Activity[], period: Period) {
    const summary = totals();
    const byStart = new Map<number, Bucket>();
    for (const activity of activities) {
        addActivity(summary, activity);
        const start = bucketStart(activity.startedAt, period);
        if (!Number.isFinite(start) || activity.startedAt.startsWith('0001-')) continue;
        const bucket = byStart.get(start) ?? { start, ...totals() };
        addActivity(bucket, activity);
        byStart.set(start, bucket);
    }

    const starts = [...byStart.keys()].sort((a, b) => a - b);
    const buckets: Bucket[] = [];
    for (let start = starts[0]; start <= starts[starts.length - 1]; start = nextBucket(start, period)) {
        buckets.push(byStart.get(start) ?? { start, ...totals() });
    }
    return { summary, buckets };
}

function bestsBySport(bests: PersonalBest[], sport: string) {
    return [...new Set(bests.map((best) => best.sport))]
        .filter((name) => sport === 'all' || sport === name)
        .sort()
        .map((name) => ({
            sport: name,
            bests: bestKeys.flatMap((key) => bests.find((best) => best.sport === name && best.key === key) ?? []),
        }));
}

function periodLabel(start: number, period: Period): string {
    return period === 'Weekly' ? `Week of ${fullDate.format(start)}` : monthDate.format(start);
}

interface ChartTipProps {
    active?: boolean;
    payload?: ReadonlyArray<{ payload?: unknown }>;
    period: Period;
}

function VolumeTooltip({ active, payload, period, metric }: ChartTipProps & { metric: Metric }) {
    const bucket = payload?.[0]?.payload as Bucket | undefined;
    if (!active || !bucket) return null;
    return (
        <div className={tip}>
            <p className="font-medium">{periodLabel(bucket.start, period)}</p>
            <p className={muted}>{metric.format(bucket[metric.key])}</p>
        </div>
    );
}

function ZoneTooltip({ active, payload, period }: ChartTipProps) {
    const bucket = payload?.[0]?.payload as Bucket | undefined;
    if (!active || !bucket) return null;
    const total = bucket.hrZoneSeconds.reduce((sum, seconds) => sum + seconds, 0);
    return (
        <div className={tip}>
            <p className="font-medium">{periodLabel(bucket.start, period)}</p>
            {total === 0 ? (
                <p className={muted}>No zone time</p>
            ) : (
                <ul className="mt-1">
                    {zones.map(({ label, color }, i) => (
                        <li key={label} className="flex items-center justify-between gap-4">
                            <span className="flex items-center gap-1.5">
                                <span className="size-2 rounded-full" style={{ backgroundColor: color }} />
                                {label}
                            </span>
                            <span className={`${muted} tabular-nums`}>
                                {formatDuration(bucket.hrZoneSeconds[i])} ·{' '}
                                {Math.round((bucket.hrZoneSeconds[i] / total) * 100)}%
                            </span>
                        </li>
                    ))}
                </ul>
            )}
        </div>
    );
}

function VolumeChart({ buckets, period, metric }: { buckets: Bucket[]; period: Period; metric: Metric }) {
    return (
        <div className="h-64">
            <ResponsiveContainer width="100%" height="100%">
                <BarChart data={buckets} margin={{ top: 10, right: 12 }}>
                    <CartesianGrid vertical={false} stroke="currentColor" strokeOpacity={0.13} />
                    <XAxis
                        dataKey="start"
                        interval="preserveStartEnd"
                        minTickGap={20}
                        tick={tick}
                        tickFormatter={(start: number) =>
                            period === 'Weekly' ? shortDate.format(start) : monthDate.format(start)
                        }
                    />
                    <YAxis
                        width={58}
                        tick={tick}
                        tickFormatter={(value: number) => `${number.format(value / metric.scale)} ${metric.unit}`}
                    />
                    <Tooltip
                        content={<VolumeTooltip period={period} metric={metric} />}
                        cursor={{ fill: 'currentColor', fillOpacity: 0.06 }}
                    />
                    <Bar dataKey={metric.key} fill="#0d9488" maxBarSize={42} radius={[3, 3, 0, 0]} />
                </BarChart>
            </ResponsiveContainer>
        </div>
    );
}

function ZoneChart({ buckets, period }: { buckets: Bucket[]; period: Period }) {
    return (
        <>
            <div className="h-64">
                <ResponsiveContainer width="100%" height="100%">
                    <BarChart data={buckets} margin={{ top: 10, right: 12 }}>
                        <CartesianGrid vertical={false} stroke="currentColor" strokeOpacity={0.13} />
                        <XAxis
                            dataKey="start"
                            interval="preserveStartEnd"
                            minTickGap={20}
                            tick={tick}
                            tickFormatter={(start: number) =>
                                period === 'Weekly' ? shortDate.format(start) : monthDate.format(start)
                            }
                        />
                        <YAxis width={58} tick={tick} tickFormatter={formatDuration} />
                        <Tooltip
                            content={<ZoneTooltip period={period} />}
                            cursor={{ fill: 'currentColor', fillOpacity: 0.06 }}
                        />
                        {zones.map(({ label, color }, i) => (
                            <Bar
                                key={label}
                                dataKey={(bucket: Bucket) => bucket.hrZoneSeconds[i]}
                                name={label}
                                fill={color}
                                stackId="zones"
                                maxBarSize={42}
                            />
                        ))}
                    </BarChart>
                </ResponsiveContainer>
            </div>
            <ul
                aria-label="Heart-rate zone legend"
                className={`mt-3 flex flex-wrap justify-center gap-4 text-xs ${muted}`}
            >
                {zones.map(({ label, color }) => (
                    <li key={label} className="flex items-center gap-1.5">
                        <span className="size-2.5 rounded-full" style={{ backgroundColor: color }} />
                        {label}
                    </li>
                ))}
            </ul>
        </>
    );
}

export default function Index({ activities, personalBests, skipped }: Props) {
    const [sport, setSport] = useState('all');
    const [period, setPeriod] = useState<Period>('Weekly');
    const [metric, setMetric] = useState<Metric>(volumeMetrics[0]);
    const filtered = sport === 'all' ? activities : activities.filter((a) => a.sport === sport);
    const { summary, buckets } = aggregate(filtered, period);
    const hasZoneTime = buckets.some((bucket) => bucket.hrZoneSeconds.some((seconds) => seconds > 0));
    const bestGroups = bestsBySport(personalBests, sport);
    const summaryItems = [
        { label: 'Activities', value: filtered.length },
        ...volumeMetrics.map((m) => ({ label: m.label, value: m.format(summary[m.key]) })),
    ];

    return (
        <>
            <Head title="Trends" />
            <div className="min-h-screen bg-[#FDFDFC] p-6 text-[#1b1b18] lg:p-10 dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex w-full max-w-6xl flex-col gap-6">
                    <header className="flex flex-wrap items-center justify-between gap-3">
                        <h1 className="text-2xl font-medium">Trends</h1>
                        <TrainingNavigation current="Trends" />
                    </header>

                    {skipped.length > 0 && (
                        <div className="rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-300">
                            <p className="font-medium">Some files could not be read:</p>
                            <ul className="mt-1 list-inside list-disc">
                                {skipped.map((file) => (
                                    <li key={file.file}>
                                        <span className="font-mono">{file.file}</span>: {file.error}
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}

                    {activities.length > 0 && (
                        <div className="flex flex-wrap items-center justify-between gap-3">
                            <SportFilters activities={activities} sport={sport} onChange={setSport} />
                            <div role="group" aria-label="Period" className="flex gap-2">
                                {periods.map((option) => (
                                    <button
                                        key={option}
                                        type="button"
                                        aria-pressed={period === option}
                                        onClick={() => setPeriod(option)}
                                        className={togglePill(period === option)}
                                    >
                                        {option}
                                    </button>
                                ))}
                            </div>
                        </div>
                    )}

                    <section aria-labelledby="volume-heading" className="flex flex-col gap-3">
                        <h2 id="volume-heading" className="text-lg font-medium">
                            Training volume
                        </h2>
                        <dl className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                            {summaryItems.map(({ label, value }) => (
                                <div key={label} className={card}>
                                    <dt className={`text-xs tracking-wide uppercase ${muted}`}>{label}</dt>
                                    <dd className="mt-1 text-lg font-medium tabular-nums">{value}</dd>
                                </div>
                            ))}
                        </dl>
                        {buckets.length === 0 ? (
                            <p className={`text-sm ${muted}`}>
                                {activities.length === 0 ? 'No FIT files found.' : 'No dated activities to chart.'}
                            </p>
                        ) : (
                            <div className={card}>
                                <div role="group" aria-label="Volume metric" className="mb-3 flex flex-wrap gap-2">
                                    {volumeMetrics.map((option) => (
                                        <button
                                            key={option.key}
                                            type="button"
                                            aria-pressed={metric.key === option.key}
                                            onClick={() => setMetric(option)}
                                            className={togglePill(metric.key === option.key)}
                                        >
                                            {option.label}
                                        </button>
                                    ))}
                                </div>
                                <VolumeChart buckets={buckets} period={period} metric={metric} />
                            </div>
                        )}
                    </section>

                    <section aria-labelledby="zones-heading" className="flex flex-col gap-3">
                        <h2 id="zones-heading" className="text-lg font-medium">
                            Heart-rate zone distribution over time
                        </h2>
                        {hasZoneTime ? (
                            <div className={card}>
                                <ZoneChart buckets={buckets} period={period} />
                            </div>
                        ) : (
                            <p className={`text-sm ${muted}`}>No heart-rate zone time for this selection.</p>
                        )}
                    </section>

                    <section aria-labelledby="bests-heading" className="flex flex-col gap-3">
                        <h2 id="bests-heading" className="text-lg font-medium">
                            Personal bests
                        </h2>
                        {bestGroups.length === 0 ? (
                            <p className={`text-sm ${muted}`}>No qualifying efforts for this selection.</p>
                        ) : (
                            bestGroups.map((group) => (
                                <div key={group.sport} className="flex flex-col gap-3">
                                    <h3>
                                        <span
                                            className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${sportBadge(group.sport)}`}
                                        >
                                            {group.sport}
                                        </span>
                                    </h3>
                                    <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
                                        {group.bests.map((best) => (
                                            <li key={best.key} className={card}>
                                                <h4 className="text-sm font-medium">
                                                    <Link
                                                        href={`/activities/${encodeURIComponent(best.activityId)}`}
                                                        className="underline-offset-4 hover:underline"
                                                    >
                                                        {best.label}
                                                    </Link>
                                                </h4>
                                                <p className="mt-2 text-xl font-medium tabular-nums">{best.value}</p>
                                                <p className={`mt-1 text-xs ${muted}`}>
                                                    {best.detail} ·{' '}
                                                    <time dateTime={best.startedAt}>
                                                        {fullDate.format(new Date(best.startedAt))}
                                                    </time>
                                                </p>
                                            </li>
                                        ))}
                                    </ul>
                                </div>
                            ))
                        )}
                    </section>
                </main>
            </div>
        </>
    );
}
