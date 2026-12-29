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

export interface SwimLength {
    index: number;
    lap: number;
    start: number;
    duration: number;
    pace: number;
    strokes: number;
    swolf: number;
    stroke: string;
}

export interface SwimInterval {
    start: number;
    duration: number;
    rest: boolean;
    stroke: string;
}

export interface SwimHeartRate {
    t: number;
    bpm: number;
}

export interface SwimStrokeTotal {
    stroke: string;
    lengths: number;
    distance: number;
    duration: number;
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
const SWOLF_COLOR = '#f53003';
const HR_COLOR = '#ef4444';

function strokeColor(stroke: string): string {
    return STROKE_COLORS[stroke.toLowerCase()] ?? '#78716c';
}

function strokeLabel(stroke: string): string {
    return stroke === '' ? 'unknown' : stroke;
}

function formatPace(seconds: number): string {
    const t = Math.round(seconds);
    return `${Math.floor(t / 60)}:${String(t % 60).padStart(2, '0')}`;
}

function formatClock(seconds: number): string {
    const t = Math.round(seconds);
    const h = Math.floor(t / 3600);
    const m = Math.floor((t % 3600) / 60);
    const s = t % 60;
    return h > 0
        ? `${h}:${String(m).padStart(2, '0')}:${String(s).padStart(2, '0')}`
        : `${m}:${String(s).padStart(2, '0')}`;
}

function sessionEnd(swim: Swim): number {
    return Math.max(0, ...swim.intervals.map((i) => i.start + i.duration), ...swim.heartRate.map((p) => p.t));
}

function intervalStrokes(swim: Swim): string[] {
    return [...new Set(swim.intervals.filter((i) => !i.rest).map((i) => i.stroke))];
}

const card = 'grow rounded-lg border border-[#e3e3e0] bg-white px-4 py-4 dark:border-[#3E3E3A] dark:bg-[#161615]';
const tip =
    'rounded-md border border-[#e3e3e0] bg-white px-3 py-2 text-xs shadow-lg dark:border-[#3E3E3A] dark:bg-[#1a1a19]';
const muted = 'text-[#706f6c] dark:text-[#A1A09A]';
const tick = { fill: 'currentColor', fontSize: 12 };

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
    if (!active || !p) return null;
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

export function SwimTimeline({ swim }: { swim: Swim }) {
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
                            title={`${i.rest ? 'Rest' : strokeLabel(i.stroke)} · ${formatClock(i.duration)}`}
                            className="h-full min-w-[2px]"
                            style={{
                                flexGrow: i.duration,
                                background: i.rest ? REST_PATTERN : strokeColor(i.stroke),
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

export function SwimLengthsChart({ swim }: { swim: Swim }) {
    if (swim.lengths.length === 0) return null;
    const data = swim.lengths.map((l) => ({ ...l, swolfLine: l.swolf > 0 ? l.swolf : null }));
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
                        <Bar yAxisId="pace" dataKey="pace" name="Pace" isAnimationActive={false}>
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
                            connectNulls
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

export function SwimStrokeBreakdown({ swim }: { swim: Swim }) {
    if (swim.strokes.length === 0) return null;
    return (
        <div className="flex h-full flex-col">
            <h3 className="text-lg font-medium">Stroke breakdown</h3>
            <div className={`${card} mt-3 ${muted}`}>
                <ResponsiveContainer width="100%" height={Math.max(90, swim.strokes.length * 36)}>
                    <BarChart data={swim.strokes} layout="vertical" margin={{ top: 0, right: 8, bottom: 0, left: 8 }}>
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
                            {swim.strokes.map((s) => (
                                <Cell key={s.stroke} fill={strokeColor(s.stroke)} />
                            ))}
                        </Bar>
                    </BarChart>
                </ResponsiveContainer>
                <div className="mt-3 space-y-1 text-xs tabular-nums">
                    {swim.strokes.map((s) => (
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

export function SwimHeartRateChart({ swim }: { swim: Swim }) {
    if (swim.heartRate.length <= 1) return null;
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
                        <Tooltip content={<HeartRateTooltip />} />
                        <Area
                            type="monotone"
                            dataKey="bpm"
                            stroke={HR_COLOR}
                            strokeWidth={1.5}
                            fill={HR_COLOR}
                            fillOpacity={0.15}
                            dot={false}
                            isAnimationActive={false}
                        />
                    </AreaChart>
                </ResponsiveContainer>
                <p className="mt-2 text-xs">Shaded bands are rest intervals.</p>
            </div>
        </div>
    );
}
