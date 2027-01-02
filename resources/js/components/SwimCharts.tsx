import {
    Area,
    AreaChart,
    Bar,
    BarChart,
    CartesianGrid,
    Cell,
    ComposedChart,
    Line,
    ReferenceArea,
    ResponsiveContainer,
    Tooltip,
    XAxis,
    YAxis,
} from 'recharts';
import { card, formatClock, formatPace, muted, tick, tip, type Pause, type TimeMode } from './charts';

export interface SwimLength {
    index: number;
    lap: number;
    start: number;
    duration: number;
    pace: number;
    strokes: number;
    swolf: number;
    stroke: string;
    elapsedDuration: number;
    elapsedPace: number;
}

export interface SwimInterval {
    start: number;
    duration: number;
    rest: boolean;
    paused: boolean;
    stroke: string;
    movingStart: number;
    movingDuration: number;
}

export interface SwimHeartRate {
    t: number;
    movingT: number;
    paused: boolean;
    bpm: number | null;
}

export interface SwimStrokeTotal {
    stroke: string;
    lengths: number;
    distance: number;
    duration: number;
    elapsedDuration: number;
}

export interface Swim {
    lengths: SwimLength[];
    intervals: SwimInterval[];
    heartRate: SwimHeartRate[];
    strokes: SwimStrokeTotal[];
}

const STROKE_COLORS: Record<string, string> = {
    freestyle: '#0ea5e9', // sky-500
    backstroke: '#10b981', // emerald-500
    breaststroke: '#f59e0b', // amber-500
    butterfly: '#8b5cf6', // violet-500
    drill: '#14b8a6', // teal-500
    mixed: '#f43f5e', // rose-500
    im: '#d946ef', // fuchsia-500
};
// Hatched "empty" look for rest periods, legible on light and dark cards.
const REST_COLOR = '#a1a1aa';
const REST_PATTERN = 'repeating-linear-gradient(-45deg, rgba(161,161,170,0.55) 0 3px, rgba(161,161,170,0.15) 3px 8px)';
const PAUSED_COLOR = '#52525b';
const SWOLF_COLOR = '#f53003';
const HR_COLOR = '#ef4444';

function strokeColor(stroke: string): string {
    return STROKE_COLORS[stroke.toLowerCase()] ?? '#78716c';
}

function strokeLabel(stroke: string): string {
    return stroke === '' ? 'unknown' : stroke;
}

function inTimeMode(swim: Swim, timeMode: TimeMode): Swim {
    if (timeMode === 'elapsed') return swim;
    return {
        lengths: swim.lengths,
        intervals: swim.intervals
            .filter((i) => !i.paused && i.movingDuration > 0)
            .map((i) => ({ ...i, start: i.movingStart, duration: i.movingDuration })),
        heartRate: swim.heartRate.filter((p) => !p.paused).map((p) => ({ ...p, t: p.movingT })),
        strokes: swim.strokes,
    };
}

function sessionEnd(swim: Swim): number {
    return Math.max(0, ...swim.intervals.map((i) => i.start + i.duration), ...swim.heartRate.map((p) => p.t));
}

function intervalStrokes(swim: Swim): string[] {
    return [...new Set(swim.intervals.filter((i) => !i.rest && !i.paused).map((i) => i.stroke))];
}

function intervalLabel(i: SwimInterval): string {
    if (i.paused) return 'Paused';
    return i.rest ? 'Rest' : strokeLabel(i.stroke);
}

function intervalColor(i: SwimInterval): string {
    if (i.paused) return PAUSED_COLOR;
    return i.rest ? REST_PATTERN : strokeColor(i.stroke);
}

export function hasSwimHeartRate(swim: Swim): boolean {
    return swim.heartRate.filter((p) => p.bpm !== null).length > 1;
}

interface TipProps {
    active?: boolean;
    payload?: ReadonlyArray<{ payload?: unknown }>;
}

function LengthTooltip({ active, payload }: TipProps) {
    const l = payload?.[0]?.payload as SwimLength | undefined;
    if (!active || !l) return null;
    return (
        <div className={tip}>
            <p className="font-medium">
                Length {l.index}
                {l.lap > 0 && <span className={muted}> · lap {l.lap}</span>}
            </p>
            <p className={muted}>{strokeLabel(l.stroke)}</p>
            <p className="mt-1 tabular-nums">
                {formatPace(l.duration)} · {l.pace > 0 ? `${formatPace(l.pace)} /100m` : 'no pace'} · {l.strokes}{' '}
                strokes
                {l.swolf > 0 && ` · SWOLF ${l.swolf}`}
            </p>
        </div>
    );
}

function HeartRateTooltip({ active, payload }: TipProps) {
    const p = payload?.[0]?.payload as SwimHeartRate | undefined;
    if (!active || p?.bpm == null) return null;
    return (
        <div className={`${tip} tabular-nums`}>
            {formatClock(p.t)} · <span className="font-medium">{p.bpm} bpm</span>
        </div>
    );
}

function StrokeTooltip({ active, payload }: TipProps) {
    const s = payload?.[0]?.payload as SwimStrokeTotal | undefined;
    if (!active || !s) return null;
    return (
        <div className={`${tip} tabular-nums`}>
            <p className="font-medium">{strokeLabel(s.stroke)}</p>
            <p className={muted}>
                {s.distance.toFixed(0)} m · {s.lengths} lengths · {formatClock(s.duration)}
            </p>
        </div>
    );
}

export function SwimTimeline({ swim: recorded, timeMode }: { swim: Swim; timeMode: TimeMode }) {
    const swim = inTimeMode(recorded, timeMode);
    const intervalTotal = swim.intervals.reduce((sum, i) => sum + i.duration, 0);
    if (intervalTotal <= 0) return null;
    return (
        <div className="flex flex-col">
            <h3 className="text-lg font-medium">Timeline</h3>
            <div className={`${card} mt-3`}>
                <div className="flex h-8 w-full overflow-hidden rounded-md">
                    {swim.intervals.map((i) => (
                        <div
                            key={i.start}
                            title={`${intervalLabel(i)} · ${formatClock(i.duration)}`}
                            className="h-full min-w-[2px]"
                            style={{
                                flexGrow: i.duration,
                                background: intervalColor(i),
                            }}
                        />
                    ))}
                </div>
                <div className={`mt-3 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs ${muted}`}>
                    <span>0:00</span>
                    <span className="flex items-center gap-1.5">
                        <span className="h-2.5 w-2.5 rounded-sm" style={{ background: REST_PATTERN }} />
                        rest
                    </span>
                    {swim.intervals.some((i) => i.paused) && (
                        <span className="flex items-center gap-1.5">
                            <span className="h-2.5 w-2.5 rounded-sm" style={{ background: PAUSED_COLOR }} />
                            paused
                        </span>
                    )}
                    {intervalStrokes(swim).map((s) => (
                        <span key={s} className="flex items-center gap-1.5">
                            <span className="h-2.5 w-2.5 rounded-sm" style={{ background: strokeColor(s) }} />
                            {strokeLabel(s)}
                        </span>
                    ))}
                    <span className="ml-auto tabular-nums">{formatClock(sessionEnd(swim))}</span>
                </div>
            </div>
        </div>
    );
}

export function SwimLengthsChart({ swim, timeMode }: { swim: Swim; timeMode: TimeMode }) {
    if (swim.lengths.length === 0) return null;
    const data = swim.lengths.map((l) => {
        const shown = timeMode === 'elapsed' ? { ...l, duration: l.elapsedDuration, pace: l.elapsedPace } : l;
        return {
            ...shown,
            paceBar: shown.pace > 0 ? shown.pace : null,
            swolfLine: l.swolf > 0 ? l.swolf : null,
        };
    });
    const strokesUsed = [...new Set(swim.lengths.map((l) => l.stroke))];
    return (
        <div className="flex h-full flex-col">
            <h3 className="text-lg font-medium">Lengths</h3>
            <div className={`${card} mt-3 ${muted}`}>
                <ResponsiveContainer width="100%" height={160}>
                    <ComposedChart data={data} margin={{ top: 8, right: 0, bottom: 0, left: 0 }}>
                        <CartesianGrid stroke="currentColor" strokeOpacity={0.12} vertical={false} />
                        <XAxis dataKey="index" tick={tick} tickLine={false} axisLine={false} minTickGap={24} />
                        <YAxis
                            yAxisId="pace"
                            domain={[
                                (min: number) => Math.max(0, Math.floor((min - 10) / 15) * 15),
                                (max: number) => Math.ceil((max + 5) / 15) * 15,
                            ]}
                            allowDataOverflow
                            tickFormatter={formatPace}
                            tick={tick}
                            tickLine={false}
                            axisLine={false}
                            width={40}
                        />
                        <YAxis
                            yAxisId="swolf"
                            orientation="right"
                            domain={['dataMin - 5', 'dataMax + 5']}
                            tick={tick}
                            tickLine={false}
                            axisLine={false}
                            width={32}
                        />
                        <Tooltip content={<LengthTooltip />} cursor={{ fill: 'currentColor', fillOpacity: 0.06 }} />
                        <Bar yAxisId="pace" dataKey="paceBar" name="Pace" isAnimationActive={false}>
                            {data.map((l) => (
                                <Cell key={l.index} fill={strokeColor(l.stroke)} />
                            ))}
                        </Bar>
                        <Line
                            yAxisId="swolf"
                            dataKey="swolfLine"
                            name="SWOLF"
                            stroke={SWOLF_COLOR}
                            strokeWidth={2}
                            dot={false}
                            isAnimationActive={false}
                        />
                    </ComposedChart>
                </ResponsiveContainer>
                <div className="mt-3 flex flex-wrap items-center gap-x-4 gap-y-1.5 text-xs">
                    {strokesUsed.map((s) => (
                        <span key={s} className="flex items-center gap-1.5">
                            <span className="h-2.5 w-2.5 rounded-sm" style={{ background: strokeColor(s) }} />
                            {strokeLabel(s)}
                        </span>
                    ))}
                    <span className="flex items-center gap-1.5">
                        <span className="h-0.5 w-4 rounded-full" style={{ background: SWOLF_COLOR }} />
                        SWOLF
                    </span>
                    <span className="ml-auto">Pace /100m — shorter bar is faster</span>
                </div>
            </div>
        </div>
    );
}

export function SwimStrokeBreakdown({ swim, timeMode }: { swim: Swim; timeMode: TimeMode }) {
    if (swim.strokes.length === 0) return null;
    const strokes = swim.strokes.map((s) => ({
        ...s,
        duration: timeMode === 'elapsed' ? s.elapsedDuration : s.duration,
    }));
    return (
        <div className="flex h-full flex-col">
            <h3 className="text-lg font-medium">Stroke breakdown</h3>
            <div className={`${card} mt-3 ${muted}`}>
                <ResponsiveContainer width="100%" height={Math.max(90, strokes.length * 36)}>
                    <BarChart data={strokes} layout="vertical" margin={{ top: 0, right: 8, bottom: 0, left: 8 }}>
                        <CartesianGrid stroke="currentColor" strokeOpacity={0.12} horizontal={false} />
                        <XAxis
                            type="number"
                            tickFormatter={(v: number) => `${v.toFixed(0)} m`}
                            tick={tick}
                            tickLine={false}
                            axisLine={false}
                        />
                        <YAxis
                            type="category"
                            dataKey="stroke"
                            tickFormatter={strokeLabel}
                            tick={tick}
                            tickLine={false}
                            axisLine={false}
                            width={80}
                        />
                        <Tooltip content={<StrokeTooltip />} cursor={{ fill: 'currentColor', fillOpacity: 0.06 }} />
                        <Bar dataKey="distance" name="Distance" isAnimationActive={false}>
                            {strokes.map((s) => (
                                <Cell key={s.stroke} fill={strokeColor(s.stroke)} />
                            ))}
                        </Bar>
                    </BarChart>
                </ResponsiveContainer>
                <div className="mt-3 space-y-1 text-xs tabular-nums">
                    {strokes.map((s) => (
                        <p key={s.stroke}>
                            <span
                                className="mr-1.5 inline-block h-2.5 w-2.5 rounded-sm align-middle"
                                style={{ background: strokeColor(s.stroke) }}
                            />
                            <span className="font-medium text-[#1b1b18] dark:text-[#EDEDEC]">
                                {strokeLabel(s.stroke)}
                            </span>
                            {' — '}
                            {s.distance.toFixed(0)} m · {s.lengths} lengths · {formatClock(s.duration)}
                        </p>
                    ))}
                </div>
            </div>
        </div>
    );
}

export function SwimHeartRateChart({
    swim: recorded,
    timeMode,
    pauses,
}: {
    swim: Swim;
    timeMode: TimeMode;
    pauses: Pause[];
}) {
    const swim = inTimeMode(recorded, timeMode);
    if (!hasSwimHeartRate(swim)) return null;
    // A lone sample would not show as a line.
    const lone = swim.heartRate.map(
        (p, i) => p.bpm !== null && swim.heartRate[i - 1]?.bpm == null && swim.heartRate[i + 1]?.bpm == null,
    );
    const dot = ({ cx, cy, index = 0 }: { cx?: number | null; cy?: number | null; index?: number }) =>
        lone[index] ? <circle key={index} cx={cx ?? 0} cy={cy ?? 0} r={1.5} fill={HR_COLOR} /> : null;
    return (
        <div className="flex h-full flex-col">
            <h3 className="text-lg font-medium">Heart rate</h3>
            <div className={`${card} mt-3 ${muted}`}>
                <ResponsiveContainer width="100%" height={160}>
                    <AreaChart data={swim.heartRate} margin={{ top: 8, right: 0, bottom: 0, left: 0 }}>
                        <CartesianGrid stroke="currentColor" strokeOpacity={0.12} vertical={false} />
                        <XAxis
                            dataKey="t"
                            type="number"
                            domain={[0, sessionEnd(swim)]}
                            tickFormatter={formatClock}
                            tick={tick}
                            tickLine={false}
                            axisLine={false}
                            minTickGap={48}
                        />
                        <YAxis
                            domain={['dataMin - 5', 'dataMax + 5']}
                            tick={tick}
                            tickLine={false}
                            axisLine={false}
                            width={32}
                        />
                        {swim.intervals
                            .filter((i) => i.rest)
                            .map((i) => (
                                <ReferenceArea
                                    key={i.start}
                                    x1={i.start}
                                    x2={i.start + i.duration}
                                    fill={REST_COLOR}
                                    fillOpacity={0.22}
                                />
                            ))}
                        {timeMode === 'elapsed' &&
                            pauses.map((p) => (
                                <ReferenceArea
                                    key={`pause-${p.start}`}
                                    x1={p.start}
                                    x2={p.start + p.duration}
                                    ifOverflow="hidden"
                                    fill={PAUSED_COLOR}
                                    fillOpacity={0.4}
                                />
                            ))}
                        <Tooltip content={<HeartRateTooltip />} />
                        <Area
                            type="monotone"
                            dataKey="bpm"
                            stroke={HR_COLOR}
                            strokeWidth={1.5}
                            fill={HR_COLOR}
                            fillOpacity={0.15}
                            dot={lone.includes(true) && dot}
                            isAnimationActive={false}
                        />
                    </AreaChart>
                </ResponsiveContainer>
                <p className="mt-2 text-xs">
                    Shaded bands are rest intervals
                    {timeMode === 'elapsed' && pauses.length > 0 && '; darker bands are timer pauses'}.
                </p>
            </div>
        </div>
    );
}
