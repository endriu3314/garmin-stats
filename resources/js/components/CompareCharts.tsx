import { useId, useState } from 'react';
import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import type { Series, SeriesChannel } from './ActivityCharts';
import type { Swim } from './SwimCharts';
import { card, formatClock, formatPace, muted, tick, tip } from './charts';
import { unionKeys, workouts } from './comparison';

type Axis = 'distance' | 'time';
type Samples = Map<number, number | null>;

interface Point {
    x: number;
    a: number | null;
    b: number | null;
}

function channelId(channel: SeriesChannel): string {
    return `${channel.key}:${channel.unit}`;
}

function channelSamples(series: Series, id: string, axis: Axis): Samples {
    const samples: Samples = new Map();
    const channel = series.channels.find((c) => channelId(c) === id);
    if (channel) {
        series[axis].forEach((x, i) => {
            const value = channel.values[i] ?? null;
            if (value !== null || !samples.has(x)) samples.set(x, value);
        });
    }
    return samples;
}

function interpolator(samples: Samples) {
    const points = [...samples].sort(([a], [b]) => a - b);
    let i = 0;
    return (x: number) => {
        while (i < points.length && points[i][0] < x) i++;
        const before = points[i - 1];
        const after = points[i];
        if (after?.[0] === x) return after[1];
        if (!before || !after || before[1] === null || after[1] === null) return null;
        return before[1] + ((after[1] - before[1]) * (x - before[0])) / (after[0] - before[0]);
    };
}

function align(a: Samples, b: Samples): Point[] {
    const left = interpolator(a);
    const right = interpolator(b);
    return [...new Set([...a.keys(), ...b.keys()])].sort((x, y) => x - y).map((x) => ({ x, a: left(x), b: right(x) }));
}

function chartValue(value: number, unit: string): string {
    if (unit === '/km' || unit === '/100m') return `${formatPace(value)} ${unit}`;
    return `${unit === 'km/h' ? value.toFixed(1) : Math.round(value)} ${unit}`.trim();
}

interface ChartProps {
    data: Point[];
    label: string;
    unit: string;
    xTick: (x: number) => string;
    reversed?: boolean;
    syncId: string;
    allowDecimals?: boolean;
}

function OverlayChart({ data, label, unit, xTick, reversed, syncId, allowDecimals }: ChartProps) {
    if (!data.some(({ a, b }) => a !== null || b !== null)) {
        return <p className={`text-xs ${muted}`}>{label}: no recorded values.</p>;
    }

    return (
        <div>
            <h3 className="text-xs font-medium">{label}</h3>
            <div className={muted}>
                <ResponsiveContainer width="100%" height={150}>
                    <LineChart
                        data={data}
                        syncId={syncId}
                        syncMethod="value"
                        margin={{ top: 6, right: 16, bottom: 0, left: 0 }}
                    >
                        <CartesianGrid stroke="currentColor" strokeOpacity={0.12} vertical={false} />
                        <XAxis
                            dataKey="x"
                            type="number"
                            domain={['dataMin', 'dataMax']}
                            tickFormatter={xTick}
                            allowDecimals={allowDecimals}
                            tick={tick}
                            tickLine={false}
                            axisLine={false}
                            minTickGap={30}
                        />
                        <YAxis
                            domain={['dataMin', 'dataMax']}
                            reversed={reversed}
                            tickFormatter={unit === '/km' || unit === '/100m' ? formatPace : undefined}
                            tick={tick}
                            tickLine={false}
                            axisLine={false}
                            width={44}
                        />
                        <Tooltip
                            content={({ active, payload }) => {
                                const point = payload?.[0]?.payload as Point | undefined;
                                if (!active || !point) return null;
                                return (
                                    <div className={`${tip} tabular-nums`}>
                                        <p className="font-medium">{xTick(point.x)}</p>
                                        {workouts.map(({ key, label, color }) => (
                                            <p key={key} className="flex items-center gap-1.5">
                                                <span
                                                    className="size-2 rounded-full"
                                                    style={{ backgroundColor: color }}
                                                />
                                                {label}: {point[key] === null ? '—' : chartValue(point[key], unit)}
                                            </p>
                                        ))}
                                    </div>
                                );
                            }}
                        />
                        {workouts.map(({ key, label, color }) => (
                            <Line
                                key={key}
                                name={label}
                                dataKey={key}
                                type="linear"
                                stroke={color}
                                strokeWidth={2}
                                strokeDasharray={key === 'b' ? '4 3' : undefined}
                                dot={data.length <= 12 || data.filter((p) => p[key] !== null).length === 1}
                                isAnimationActive={false}
                            />
                        ))}
                    </LineChart>
                </ResponsiveContainer>
            </div>
        </div>
    );
}

function ChartLegend() {
    return (
        <div className={`flex flex-wrap gap-4 text-xs ${muted}`}>
            {workouts.map(({ key, label, color }) => (
                <span key={key} className="flex items-center gap-1.5">
                    <span
                        className={`w-4 border-t-2 ${key === 'b' ? 'border-dashed' : ''}`}
                        style={{ borderColor: color }}
                    />
                    {label}
                </span>
            ))}
        </div>
    );
}

export default function CompareCharts({ left, right }: { left: Series; right: Series }) {
    const syncId = useId();
    const [axis, setAxis] = useState<Axis>('distance');
    const hasDistance = [left, right].some((series) => series.channels.length && series.distance.some((x) => x > 0));
    const mode = hasDistance ? axis : 'time';
    const channels = unionKeys(left.channels, right.channels, channelId);
    const xTick = mode === 'distance' ? (km: number) => `${Number(km.toFixed(2))} km` : formatClock;
    const samples = (series: Series, id: string) =>
        mode === 'distance' && !series.distance.some((x) => x > 0) ? new Map() : channelSamples(series, id, mode);

    return (
        <section className="flex flex-col gap-3">
            <h2 className="text-lg font-medium">Metric charts</h2>
            <div className={`${card} flex flex-col gap-3`}>
                <div className="flex flex-wrap items-center justify-between gap-2">
                    <div className="flex gap-1">
                        {(['distance', 'time'] as const).map((value) => (
                            <button
                                key={value}
                                type="button"
                                aria-pressed={mode === value}
                                disabled={value === 'distance' && !hasDistance}
                                onClick={() => setAxis(value)}
                                className={`rounded-md px-2.5 py-1 text-xs font-medium disabled:opacity-50 ${mode === value ? 'bg-[#1b1b18] text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]' : `${muted} hover:bg-[#f0efec] dark:hover:bg-[#232322]`}`}
                            >
                                {value === 'distance' ? 'Distance' : 'Time'}
                            </button>
                        ))}
                    </div>
                    <ChartLegend />
                </div>
                {channels.map((c) => {
                    const id = channelId(c);
                    const mixedUnits = channels.some((other) => other.key === c.key && other.unit !== c.unit);
                    return (
                        <OverlayChart
                            key={id}
                            data={align(samples(left, id), samples(right, id))}
                            label={mixedUnits && c.unit ? `${c.label} (${c.unit})` : c.label}
                            unit={c.unit}
                            xTick={xTick}
                            reversed={c.invert}
                            syncId={syncId}
                        />
                    );
                })}
            </div>
        </section>
    );
}

export function CompareSwimCharts({ left, right }: { left: Swim; right: Swim }) {
    const syncId = useId();
    const series = (key: 'pace' | 'swolf'): Point[] =>
        Array.from({ length: Math.max(left.lengths.length, right.lengths.length) }, (_, i) => ({
            x: i + 1,
            a: left.lengths[i]?.[key] || null,
            b: right.lengths[i]?.[key] || null,
        }));
    const xTick = (x: number) => `Length ${x}`;

    return (
        <div className={`${card} flex flex-col gap-3`}>
            <ChartLegend />
            <OverlayChart
                data={series('pace')}
                label="Pace /100m"
                unit="/100m"
                xTick={xTick}
                reversed
                syncId={syncId}
                allowDecimals={false}
            />
            <OverlayChart
                data={series('swolf')}
                label="SWOLF"
                unit=""
                xTick={xTick}
                syncId={syncId}
                allowDecimals={false}
            />
        </div>
    );
}
