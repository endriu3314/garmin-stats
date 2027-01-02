import { useId } from 'react';
import { Area, AreaChart, CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { card, muted, tick, tip } from './charts';

export interface SleepNight {
    date: string;
    file: string;
    variant: string;
    score: number | null;
    restingHeartRate: number | null;
    bodyBattery: number | null;
    pulseOx: number | null;
    respiration: number | null;
    hrvStatus: string;
    quality: string;
    duration: string;
    durationMinutes: number | null;
    sleepNeed: string;
    sleepNeedMinutes: number | null;
    bedtime: string;
    wakeTime: string;
}

interface ChartPoint {
    date: string;
    score: number | null;
    durationHours: number | null;
    sleepNeedHours: number | null;
    restingHeartRate: number | null;
    bodyBattery: number | null;
    pulseOx: number | null;
    respiration: number | null;
}

interface TipProps {
    active?: boolean;
    payload?: ReadonlyArray<{ payload?: unknown }>;
}

const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

function shortDate(iso: string): string {
    const [, m, d] = iso.split('-').map(Number);
    return `${d} ${MONTHS[m - 1]}`;
}

function formatHours(hours: number): string {
    const totalMinutes = Math.round(hours * 60);
    const h = Math.floor(totalMinutes / 60);
    const m = totalMinutes % 60;
    return h > 0 ? `${h}h ${String(m).padStart(2, '0')}m` : `${m}m`;
}

function average(values: (number | null)[]): number | null {
    const present = values.filter((v): v is number => v !== null);
    if (present.length === 0) return null;
    return present.reduce((sum, v) => sum + v, 0) / present.length;
}

function yDomain(values: (number | null)[], minSpan = 2): [number, number] {
    const present = values.filter((v): v is number => v !== null);
    const lo = Math.min(...present);
    const hi = Math.max(...present);
    const pad = Math.max((hi - lo) * 0.1, minSpan / 2);
    return [Math.floor(lo - pad), Math.ceil(hi + pad)];
}

function SimpleTooltip({
    active,
    payload,
    field,
    format,
}: TipProps & { field: keyof ChartPoint; format: (v: number) => string }) {
    const p = payload?.[0]?.payload as ChartPoint | undefined;
    const v = p?.[field];
    if (!active || !p || typeof v !== 'number') return null;
    return (
        <div className={`${tip} tabular-nums`}>
            {shortDate(p.date)} · <span className="font-medium">{format(v)}</span>
        </div>
    );
}

function DurationTooltip({ active, payload }: TipProps) {
    const p = payload?.[0]?.payload as ChartPoint | undefined;
    if (!active || !p || (p.durationHours == null && p.sleepNeedHours == null)) return null;
    return (
        <div className={`${tip} tabular-nums`}>
            <div className={muted}>{shortDate(p.date)}</div>
            {p.durationHours != null && (
                <div>
                    Duration: <span className="font-medium">{formatHours(p.durationHours)}</span>
                </div>
            )}
            {p.sleepNeedHours != null && (
                <div>
                    Need: <span className="font-medium">{formatHours(p.sleepNeedHours)}</span>
                </div>
            )}
        </div>
    );
}

export default function SleepCharts({ nights }: { nights: SleepNight[] }) {
    const syncId = useId();
    if (nights.length === 0) return null;

    const ordered = [...nights].reverse();
    const data: ChartPoint[] = ordered.map((n) => ({
        date: n.date,
        score: n.score,
        durationHours: n.durationMinutes != null ? Number((n.durationMinutes / 60).toFixed(2)) : null,
        sleepNeedHours: n.sleepNeedMinutes != null ? Number((n.sleepNeedMinutes / 60).toFixed(2)) : null,
        restingHeartRate: n.restingHeartRate,
        bodyBattery: n.bodyBattery,
        pulseOx: n.pulseOx,
        respiration: n.respiration,
    }));

    const hasScore = data.some((d) => d.score !== null);
    const hasDuration = data.some((d) => d.durationHours !== null || d.sleepNeedHours !== null);
    const hasNeed = data.some((d) => d.sleepNeedHours !== null);
    const hasRhr = data.some((d) => d.restingHeartRate !== null);
    const hasBb = data.some((d) => d.bodyBattery !== null);
    const hasPulseOx = data.some((d) => d.pulseOx !== null);
    const hasResp = data.some((d) => d.respiration !== null);

    if (!hasScore && !hasDuration && !hasRhr && !hasBb && !hasPulseOx && !hasResp) {
        return null;
    }

    const avgScore = average(data.map((d) => d.score));
    const avgDur = average(data.map((d) => d.durationHours));
    const avgRhr = average(data.map((d) => d.restingHeartRate));
    const avgBb = average(data.map((d) => d.bodyBattery));
    const avgPulseOx = average(data.map((d) => d.pulseOx));
    const avgResp = average(data.map((d) => d.respiration));

    const chartKeys = [
        hasScore ? 'score' : null,
        hasDuration ? 'duration' : null,
        hasRhr ? 'rhr' : null,
        hasBb ? 'bb' : null,
        hasPulseOx ? 'pulseOx' : null,
        hasResp ? 'resp' : null,
    ].filter((k): k is string => k !== null);
    const lastKey = chartKeys[chartKeys.length - 1];

    const section = (index: number) => (index > 0 ? 'mt-4 border-t border-[#e3e3e0] pt-4 dark:border-[#3E3E3A]' : '');

    return (
        <div className={`${card} mt-6`}>
            {hasScore && (
                <div className={section(chartKeys.indexOf('score'))}>
                    <div className="mb-1 flex items-baseline justify-between text-xs">
                        <span className="font-medium">Sleep Score</span>
                        {avgScore != null && (
                            <span className={`${muted} tabular-nums`}>avg {Math.round(avgScore)}</span>
                        )}
                    </div>
                    <ResponsiveContainer width="100%" height={140}>
                        <AreaChart data={data} syncId={syncId} margin={{ top: 4, right: 8, bottom: 0, left: 0 }}>
                            <CartesianGrid strokeDasharray="3 3" stroke="currentColor" strokeOpacity={0.1} />
                            <XAxis
                                dataKey="date"
                                tick={tick}
                                tickFormatter={shortDate}
                                hide={lastKey !== 'score'}
                                minTickGap={40}
                            />
                            <YAxis tick={tick} domain={[0, 100]} width={44} />
                            <Tooltip content={<SimpleTooltip field="score" format={(v) => `${Math.round(v)}`} />} />
                            <Area
                                type="monotone"
                                dataKey="score"
                                stroke="#6366f1"
                                fill="#6366f1"
                                fillOpacity={0.15}
                                strokeWidth={1.75}
                                connectNulls={false}
                                isAnimationActive={false}
                            />
                        </AreaChart>
                    </ResponsiveContainer>
                </div>
            )}

            {hasDuration && (
                <div className={section(chartKeys.indexOf('duration'))}>
                    <div className="mb-1 flex items-baseline justify-between text-xs">
                        <span className="font-medium">Duration{hasNeed ? ' vs Sleep Need' : ''}</span>
                        {avgDur != null && <span className={`${muted} tabular-nums`}>avg {formatHours(avgDur)}</span>}
                    </div>
                    <ResponsiveContainer width="100%" height={140}>
                        <LineChart data={data} syncId={syncId} margin={{ top: 4, right: 8, bottom: 0, left: 0 }}>
                            <CartesianGrid strokeDasharray="3 3" stroke="currentColor" strokeOpacity={0.1} />
                            <XAxis
                                dataKey="date"
                                tick={tick}
                                tickFormatter={shortDate}
                                hide={lastKey !== 'duration'}
                                minTickGap={40}
                            />
                            <YAxis
                                tick={tick}
                                tickFormatter={(v: number) => `${v}h`}
                                domain={yDomain(
                                    data.flatMap((d) => [d.durationHours, d.sleepNeedHours]),
                                    1,
                                )}
                                width={44}
                            />
                            <Tooltip content={<DurationTooltip />} />
                            <Line
                                type="monotone"
                                dataKey="durationHours"
                                stroke="#0ea5e9"
                                strokeWidth={1.75}
                                dot={{ r: 2 }}
                                connectNulls={false}
                                isAnimationActive={false}
                            />
                            {hasNeed && (
                                <Line
                                    type="monotone"
                                    dataKey="sleepNeedHours"
                                    stroke="#a1a1aa"
                                    strokeWidth={1.5}
                                    strokeDasharray="4 4"
                                    dot={false}
                                    connectNulls={false}
                                    isAnimationActive={false}
                                />
                            )}
                        </LineChart>
                    </ResponsiveContainer>
                </div>
            )}

            {hasRhr && (
                <div className={section(chartKeys.indexOf('rhr'))}>
                    <div className="mb-1 flex items-baseline justify-between text-xs">
                        <span className="font-medium">Resting Heart Rate</span>
                        {avgRhr != null && (
                            <span className={`${muted} tabular-nums`}>avg {Math.round(avgRhr)} bpm</span>
                        )}
                    </div>
                    <ResponsiveContainer width="100%" height={120}>
                        <AreaChart data={data} syncId={syncId} margin={{ top: 4, right: 8, bottom: 0, left: 0 }}>
                            <CartesianGrid strokeDasharray="3 3" stroke="currentColor" strokeOpacity={0.1} />
                            <XAxis
                                dataKey="date"
                                tick={tick}
                                tickFormatter={shortDate}
                                hide={lastKey !== 'rhr'}
                                minTickGap={40}
                            />
                            <YAxis
                                tick={tick}
                                domain={yDomain(
                                    data.map((d) => d.restingHeartRate),
                                    4,
                                )}
                                width={44}
                            />
                            <Tooltip
                                content={
                                    <SimpleTooltip field="restingHeartRate" format={(v) => `${Math.round(v)} bpm`} />
                                }
                            />
                            <Area
                                type="monotone"
                                dataKey="restingHeartRate"
                                stroke="#ef4444"
                                fill="#ef4444"
                                fillOpacity={0.15}
                                strokeWidth={1.75}
                                connectNulls={false}
                                isAnimationActive={false}
                            />
                        </AreaChart>
                    </ResponsiveContainer>
                </div>
            )}

            {hasBb && (
                <div className={section(chartKeys.indexOf('bb'))}>
                    <div className="mb-1 flex items-baseline justify-between text-xs">
                        <span className="font-medium">Body Battery</span>
                        {avgBb != null && (
                            <span className={`${muted} tabular-nums`}>
                                avg {avgBb > 0 ? `+${Math.round(avgBb)}` : Math.round(avgBb)}
                            </span>
                        )}
                    </div>
                    <ResponsiveContainer width="100%" height={120}>
                        <LineChart data={data} syncId={syncId} margin={{ top: 4, right: 8, bottom: 0, left: 0 }}>
                            <CartesianGrid strokeDasharray="3 3" stroke="currentColor" strokeOpacity={0.1} />
                            <XAxis
                                dataKey="date"
                                tick={tick}
                                tickFormatter={shortDate}
                                hide={lastKey !== 'bb'}
                                minTickGap={40}
                            />
                            <YAxis
                                tick={tick}
                                domain={yDomain(
                                    data.map((d) => d.bodyBattery),
                                    10,
                                )}
                                width={44}
                            />
                            <Tooltip
                                content={
                                    <SimpleTooltip
                                        field="bodyBattery"
                                        format={(v) => (v > 0 ? `+${Math.round(v)}` : `${Math.round(v)}`)}
                                    />
                                }
                            />
                            <Line
                                type="monotone"
                                dataKey="bodyBattery"
                                stroke="#10b981"
                                strokeWidth={1.75}
                                dot={{ r: 2 }}
                                connectNulls={false}
                                isAnimationActive={false}
                            />
                        </LineChart>
                    </ResponsiveContainer>
                </div>
            )}

            {hasPulseOx && (
                <div className={section(chartKeys.indexOf('pulseOx'))}>
                    <div className="mb-1 flex items-baseline justify-between text-xs">
                        <span className="font-medium">Pulse Ox</span>
                        {avgPulseOx != null && (
                            <span className={`${muted} tabular-nums`}>avg {avgPulseOx.toFixed(1)}%</span>
                        )}
                    </div>
                    <ResponsiveContainer width="100%" height={110}>
                        <LineChart data={data} syncId={syncId} margin={{ top: 4, right: 8, bottom: 0, left: 0 }}>
                            <CartesianGrid strokeDasharray="3 3" stroke="currentColor" strokeOpacity={0.1} />
                            <XAxis
                                dataKey="date"
                                tick={tick}
                                tickFormatter={shortDate}
                                hide={lastKey !== 'pulseOx'}
                                minTickGap={40}
                            />
                            <YAxis
                                tick={tick}
                                tickFormatter={(v: number) => `${v}%`}
                                domain={yDomain(
                                    data.map((d) => d.pulseOx),
                                    2,
                                )}
                                width={44}
                            />
                            <Tooltip content={<SimpleTooltip field="pulseOx" format={(v) => `${v}%`} />} />
                            <Line
                                type="monotone"
                                dataKey="pulseOx"
                                stroke="#8b5cf6"
                                strokeWidth={1.75}
                                dot={{ r: 2 }}
                                connectNulls={false}
                                isAnimationActive={false}
                            />
                        </LineChart>
                    </ResponsiveContainer>
                </div>
            )}

            {hasResp && (
                <div className={section(chartKeys.indexOf('resp'))}>
                    <div className="mb-1 flex items-baseline justify-between text-xs">
                        <span className="font-medium">Respiration</span>
                        {avgResp != null && (
                            <span className={`${muted} tabular-nums`}>avg {avgResp.toFixed(1)} brpm</span>
                        )}
                    </div>
                    <ResponsiveContainer width="100%" height={110}>
                        <LineChart data={data} syncId={syncId} margin={{ top: 4, right: 8, bottom: 0, left: 0 }}>
                            <CartesianGrid strokeDasharray="3 3" stroke="currentColor" strokeOpacity={0.1} />
                            <XAxis
                                dataKey="date"
                                tick={tick}
                                tickFormatter={shortDate}
                                hide={lastKey !== 'resp'}
                                minTickGap={40}
                            />
                            <YAxis
                                tick={tick}
                                domain={yDomain(
                                    data.map((d) => d.respiration),
                                    2,
                                )}
                                width={44}
                            />
                            <Tooltip content={<SimpleTooltip field="respiration" format={(v) => `${v} brpm`} />} />
                            <Line
                                type="monotone"
                                dataKey="respiration"
                                stroke="#f59e0b"
                                strokeWidth={1.75}
                                dot={{ r: 2 }}
                                connectNulls={false}
                                isAnimationActive={false}
                            />
                        </LineChart>
                    </ResponsiveContainer>
                </div>
            )}
        </div>
    );
}
