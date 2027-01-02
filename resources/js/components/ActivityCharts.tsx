import { useId, useState } from 'react';
import { Area, AreaChart, CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { card, formatClock, formatPace, muted, tick, tip } from './charts';

export interface SeriesChannel {
    key: string;
    label: string;
    unit: string;
    invert: boolean;
    values: (number | null)[];
}

export interface Series {
    time: number[]; // seconds since session start
    distance: number[]; // km
    channels: SeriesChannel[];
}

const COLORS: Record<string, string> = {
    speed: '#0ea5e9',
    pace: '#0ea5e9',
    heartRate: '#ef4444',
    elevation: '#a1a1aa',
    cadence: '#8b5cf6',
    power: '#f59e0b',
    temperature: '#0d9488',
};
const AREA_CHANNELS = new Set(['elevation', 'heartRate']);

function percentile(sorted: number[], p: number): number {
    const i = Math.min(sorted.length - 1, Math.max(0, Math.round(((sorted.length - 1) * p) / 100)));
    return sorted[i];
}

function presentValues(channel: SeriesChannel): number[] {
    return channel.values.filter((v): v is number => v !== null).sort((a, b) => a - b);
}

// p1–p99 with a little padding, so a lone spike can't flatten the chart.
function yDomain(present: number[]): [number, number] {
    const lo = percentile(present, 1);
    const hi = percentile(present, 99);
    const pad = Math.max((hi - lo) * 0.05, 0.5);
    return [lo - pad, hi + pad];
}

function formatChannel(v: number, unit: string): string {
    if (unit === '/km') return `${formatPace(v)} /km`;
    if (unit === 'km/h') return `${v.toFixed(1)} ${unit}`;
    return `${Math.round(v)} ${unit}`;
}

function formatKm(km: number): string {
    return `${Number(km.toFixed(1))} km`;
}

interface Point {
    time: number;
    distance: number | null;
    [key: string]: number | null;
}

interface TipProps {
    active?: boolean;
    payload?: ReadonlyArray<{ payload?: unknown }>;
}

function ChannelTooltip({ channel, active, payload }: TipProps & { channel: SeriesChannel }) {
    const p = payload?.[0]?.payload as Point | undefined;
    const v = p?.[channel.key];
    if (!active || !p || v == null) return null;
    const at =
        p.distance != null && p.distance > 0 ? `${formatKm(p.distance)} · ${formatClock(p.time)}` : formatClock(p.time);
    return (
        <div className={`${tip} tabular-nums`}>
            {at} · <span className="font-medium">{formatChannel(v, channel.unit)}</span>
        </div>
    );
}

export default function ActivityCharts({ series }: { series: Series }) {
    const syncId = useId();
    const hasDistance = series.distance.length > 0 && series.distance[series.distance.length - 1] > 0;
    const [mode, setMode] = useState<'distance' | 'time'>(hasDistance ? 'distance' : 'time');

    if (series.channels.length === 0 || series.time.length === 0) return null;

    const data: Point[] = series.time.map((t, i) => {
        const p: Point = { time: t, distance: series.distance[i] ?? null };
        for (const c of series.channels) p[c.key] = c.values[i] ?? null;
        return p;
    });
    const xTick = mode === 'distance' ? formatKm : formatClock;

    return (
        <div className="flex flex-col">
            <h3 className="text-lg font-medium">Charts</h3>
            <div className={`${card} mt-3`}>
                {hasDistance && (
                    <div className="flex gap-1">
                        {(['distance', 'time'] as const).map((m) => (
                            <button
                                key={m}
                                type="button"
                                aria-pressed={mode === m}
                                onClick={() => setMode(m)}
                                className={`rounded-md px-2.5 py-1 text-xs font-medium ${
                                    mode === m
                                        ? 'bg-[#1b1b18] text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]'
                                        : 'text-[#706f6c] hover:bg-[#f0efec] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:bg-[#232322] dark:hover:text-[#EDEDEC]'
                                }`}
                            >
                                {m === 'distance' ? 'Distance' : 'Time'}
                            </button>
                        ))}
                    </div>
                )}
                {series.channels.map((c, i) => {
                    const present = presentValues(c);
                    const avg = present.reduce((a, b) => a + b, 0) / present.length;
                    const extreme = c.invert ? present[0] : present[present.length - 1];
                    const color = COLORS[c.key] ?? '#0ea5e9';
                    const area = AREA_CHANNELS.has(c.key);
                    const hasIsolatedPoint = c.values.some(
                        (value, index) => value != null && c.values[index - 1] == null && c.values[index + 1] == null,
                    );
                    const Chart = area ? AreaChart : LineChart;
                    return (
                        <div key={c.key} className={hasDistance || i > 0 ? 'mt-3' : ''}>
                            <div className="flex items-baseline justify-between text-xs">
                                <span className="font-medium">{c.label}</span>
                                <span className={muted}>
                                    avg {formatChannel(avg, c.unit)} · {c.invert ? 'best' : 'max'}{' '}
                                    {formatChannel(extreme, c.unit)}
                                </span>
                            </div>
                            <div className={muted}>
                                <ResponsiveContainer width="100%" height={112}>
                                    <Chart
                                        data={data}
                                        syncId={syncId}
                                        margin={{ top: 4, right: 0, bottom: 0, left: 0 }}
                                    >
                                        <CartesianGrid stroke="currentColor" strokeOpacity={0.12} vertical={false} />
                                        <XAxis
                                            dataKey={mode}
                                            type="number"
                                            domain={['dataMin', 'dataMax']}
                                            hide={i < series.channels.length - 1}
                                            tickFormatter={xTick}
                                            tick={tick}
                                            tickLine={false}
                                            axisLine={false}
                                            minTickGap={48}
                                        />
                                        <YAxis
                                            domain={yDomain(present)}
                                            allowDataOverflow
                                            reversed={c.invert}
                                            tickFormatter={
                                                c.unit === '/km' ? formatPace : (v: number) => `${Math.round(v)}`
                                            }
                                            tick={tick}
                                            tickLine={false}
                                            axisLine={false}
                                            width={36}
                                        />
                                        <Tooltip content={<ChannelTooltip channel={c} />} />
                                        {area ? (
                                            <Area
                                                type="monotone"
                                                dataKey={c.key}
                                                stroke={color}
                                                strokeWidth={1.5}
                                                fill={color}
                                                fillOpacity={0.2}
                                                dot={false}
                                                isAnimationActive={false}
                                            />
                                        ) : (
                                            <Line
                                                type="monotone"
                                                dataKey={c.key}
                                                stroke={color}
                                                strokeWidth={1.5}
                                                dot={hasIsolatedPoint ? { r: 2 } : false}
                                                isAnimationActive={false}
                                            />
                                        )}
                                    </Chart>
                                </ResponsiveContainer>
                            </div>
                        </div>
                    );
                })}
            </div>
        </div>
    );
}
