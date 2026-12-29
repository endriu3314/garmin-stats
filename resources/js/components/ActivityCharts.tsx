import { useId, useMemo, useState } from 'react';
import { Area, AreaChart, CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { card, formatClock, formatPace, muted, tick, tip } from './charts';

export interface SeriesChannel {
    key: string;
    label: string;
    unit: string;
    invert: boolean;
    avg: number;
    max: number;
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

function presentValues(data: Point[], key: string): number[] {
    return data
        .map((p) => p[key])
        .filter((v): v is number => v !== null)
        .sort((a, b) => a - b);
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

interface Props {
    series: Series;
    onHoverTime?: (time: number | null) => void;
    focusInterval?: { lap: number; start: number; end: number } | null;
    onClearFocus?: () => void;
}

export default function ActivityCharts({ series, onHoverTime, focusInterval, onClearFocus }: Props) {
    const syncId = useId();
    const hasDistance = series.distance.length > 0 && series.distance[series.distance.length - 1] > 0;
    const [mode, setMode] = useState<'distance' | 'time'>(hasDistance ? 'distance' : 'time');
    const { start, end } = focusInterval ?? {};

    const allData = useMemo(
        () =>
            series.time.map((t, i) => {
                const p: Point = { time: t, distance: series.distance[i] ?? null };
                for (const c of series.channels) p[c.key] = c.values[i] ?? null;
                return p;
            }),
        [series],
    );
    const focusedData = useMemo(
        () => (start == null || end == null ? null : allData.filter((p) => p.time >= start && p.time <= end)),
        [allData, start, end],
    );
    const data = focusedData?.length ? focusedData : allData;
    const values = useMemo(() => series.channels.map((c) => presentValues(data, c.key)), [series.channels, data]);

    if (series.channels.length === 0 || data.length === 0) return null;
    const xTick = mode === 'distance' ? formatKm : formatClock;

    return (
        <div className="flex flex-col">
            <div className="flex flex-wrap items-center gap-3">
                <h3 className="text-lg font-medium">Charts</h3>
                {focusInterval && (
                    <div className={`flex items-center gap-2 text-xs ${muted}`}>
                        <span>
                            Lap {focusInterval.lap}
                            {focusedData?.length === 0 && ' · No chart samples'}
                        </span>
                        {onClearFocus && (
                            <button type="button" onClick={onClearFocus} className="font-medium underline">
                                Reset zoom
                            </button>
                        )}
                    </div>
                )}
            </div>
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
                    const present = values[i];
                    const stats = focusedData?.length
                        ? {
                              avg: present.reduce((a, b) => a + b, 0) / present.length,
                              max: c.invert ? present[0] : present[present.length - 1],
                          }
                        : c;
                    const color = COLORS[c.key] ?? '#0ea5e9';
                    const area = AREA_CHANNELS.has(c.key);
                    const hasIsolatedPoint = data.some(
                        (point, index) =>
                            point[c.key] != null &&
                            data[index - 1]?.[c.key] == null &&
                            data[index + 1]?.[c.key] == null,
                    );
                    const Chart = area ? AreaChart : LineChart;
                    return (
                        <div key={c.key} className={hasDistance || i > 0 ? 'mt-3' : ''}>
                            <div className="flex items-baseline justify-between text-xs">
                                <span className="font-medium">{c.label}</span>
                                <span className={muted}>
                                    {present.length
                                        ? `avg ${formatChannel(stats.avg, c.unit)} · ${c.invert ? 'best' : 'max'} ${formatChannel(stats.max, c.unit)}`
                                        : 'No samples'}
                                </span>
                            </div>
                            <div className={muted}>
                                <ResponsiveContainer width="100%" height={112}>
                                    <Chart
                                        data={data}
                                        syncId={syncId}
                                        onMouseMove={({ activeTooltipIndex, isTooltipActive }) =>
                                            onHoverTime?.(
                                                isTooltipActive && activeTooltipIndex != null
                                                    ? (data[Number(activeTooltipIndex)]?.time ?? null)
                                                    : null,
                                            )
                                        }
                                        onMouseLeave={() => onHoverTime?.(null)}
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
                                            domain={present.length ? yDomain(present) : undefined}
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
                                                dot={data.length === 1}
                                                isAnimationActive={false}
                                            />
                                        ) : (
                                            <Line
                                                type="monotone"
                                                dataKey={c.key}
                                                stroke={color}
                                                strokeWidth={1.5}
                                                dot={data.length === 1 || (hasIsolatedPoint ? { r: 2 } : false)}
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
