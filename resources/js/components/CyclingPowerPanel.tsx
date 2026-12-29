import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { card, formatClock, muted, tick } from './charts';

export interface CyclingPower {
    normalizedPower?: number;
    leftBalance?: number;
    curve: { seconds: number; watts: number }[];
    zones: { range: string; time: string; percent: number }[];
    zonesSource?: string;
    functionalThresholdPower?: number;
    laps?: { number: number; normalizedPower?: number; leftBalance?: number }[];
}

export default function CyclingPowerPanel({ power }: { power: CyclingPower }) {
    const { normalizedPower, leftBalance, curve, zones } = power;
    return (
        <section className="mt-6">
            <h3 className="text-lg font-medium">Cycling &amp; Power</h3>
            <div className={`${card} mt-3 space-y-4`}>
                {normalizedPower != null && (
                    <p className="text-sm">
                        Normalized power: <strong>{normalizedPower} W</strong>
                    </p>
                )}
                {leftBalance != null && (
                    <div className="max-w-md text-sm">
                        <h4 className="font-medium">Left/right balance</h4>
                        <div className="mt-1 flex justify-between tabular-nums">
                            <span>Left {leftBalance.toFixed(1)}%</span>
                            <span>Right {(100 - leftBalance).toFixed(1)}%</span>
                        </div>
                        <div aria-hidden className="mt-1 h-2 overflow-hidden rounded-full bg-sky-500">
                            <div className="h-full bg-emerald-500" style={{ width: `${leftBalance}%` }} />
                        </div>
                    </div>
                )}
                {power.laps && (
                    <div>
                        <h4 className="text-sm font-medium">Lap power metrics</h4>
                        <ul className="mt-1 space-y-1 text-sm tabular-nums">
                            {power.laps.map((lap) => (
                                <li key={lap.number} className="flex flex-wrap gap-x-3">
                                    <strong>Lap {lap.number}</strong>
                                    {lap.normalizedPower != null && (
                                        <span>Normalized power: {lap.normalizedPower} W</span>
                                    )}
                                    {lap.leftBalance != null && (
                                        <span>
                                            Left {lap.leftBalance.toFixed(1)}% · Right{' '}
                                            {(100 - lap.leftBalance).toFixed(1)}%
                                        </span>
                                    )}
                                </li>
                            ))}
                        </ul>
                    </div>
                )}
                {curve.length > 0 && (
                    <div>
                        <h4 className="text-sm font-medium">Power curve</h4>
                        {curve.length === 1 && (
                            <p className={`text-sm ${muted}`}>
                                {formatClock(curve[0].seconds)} · {Math.round(curve[0].watts)} W
                            </p>
                        )}
                        <ResponsiveContainer width="100%" height={200}>
                            <LineChart data={curve}>
                                <CartesianGrid vertical={false} stroke="currentColor" opacity={0.15} />
                                <XAxis dataKey="seconds" tickFormatter={formatClock} tick={tick} />
                                <YAxis tick={tick} unit=" W" width={58} />
                                <Tooltip
                                    labelFormatter={(value) => formatClock(Number(value))}
                                    formatter={(value) => [`${Math.round(Number(value))} W`, 'Best average']}
                                />
                                <Line type="monotone" dataKey="watts" stroke="#d97706" strokeWidth={2} dot />
                            </LineChart>
                        </ResponsiveContainer>
                    </div>
                )}
                {zones.length > 0 && (
                    <div>
                        <h4 className="mb-2 text-sm font-medium">Power zones</h4>
                        <ul className="space-y-2 text-sm">
                            {zones.map((zone, i) => (
                                <li key={i} className="flex flex-wrap items-center gap-x-3 gap-y-1 tabular-nums">
                                    <span className="w-14 shrink-0 font-medium">Zone {i + 1}</span>
                                    {zone.range && <span className={`w-24 shrink-0 ${muted}`}>{zone.range}</span>}
                                    <div
                                        aria-hidden
                                        className="h-2 min-w-10 flex-1 overflow-hidden rounded-full bg-[#f0efec] dark:bg-[#232322]"
                                    >
                                        <div className="h-full bg-amber-500" style={{ width: `${zone.percent}%` }} />
                                    </div>
                                    <span className="w-20 text-right">{zone.time}</span>
                                    <span className={`w-14 text-right ${muted}`}>{zone.percent.toFixed(1)}%</span>
                                </li>
                            ))}
                        </ul>
                        {power.functionalThresholdPower != null && (
                            <p className="mt-2 text-sm">
                                Functional threshold power: {power.functionalThresholdPower} W
                            </p>
                        )}
                        {power.zonesSource && <p className={`mt-2 text-xs ${muted}`}>{power.zonesSource}</p>}
                    </div>
                )}
            </div>
        </section>
    );
}
