import { Head, Link, router } from '@inertiajs/react';
import { Fragment, useState } from 'react';
import CompareCharts, { CompareSwimCharts } from '../../components/CompareCharts';
import CompareRouteMap from '../../components/CompareRouteMap';
import { sportBadge } from '../../components/activityStyles';
import { card, formatClock, muted } from '../../components/charts';
import { unionKeys, workouts } from '../../components/comparison';
import type { ActivityDetail, ActivityRow, ActivitySession, HeartRateZone } from '../../types/activities';

interface Props {
    activities: ActivityRow[];
    left: ActivityDetail | null;
    right: ActivityDetail | null;
}

const button =
    'rounded-md border border-[#e3e3e0] bg-white px-3 py-1.5 text-sm font-medium hover:bg-[#f6f6f4] disabled:opacity-50 dark:border-[#3E3E3A] dark:bg-[#161615] dark:hover:bg-[#232322]';
const panel = 'overflow-x-auto rounded-lg border border-[#e3e3e0] bg-white dark:border-[#3E3E3A] dark:bg-[#161615]';
const row = 'border-b border-[#e3e3e0] dark:border-[#3E3E3A]';
const header = `${row} text-xs tracking-wide uppercase ${muted}`;
const labelCell = 'px-4 py-2.5 text-left font-medium whitespace-nowrap';
const dataCell = 'px-4 py-2.5 text-right tabular-nums whitespace-nowrap';
const sideText = { a: 'text-sky-700 dark:text-sky-300', b: 'text-[#b32608] dark:text-[#ff886c]' };
const missing = '—';

function ComparisonTable({
    title,
    column,
    rows,
}: {
    title: string;
    column: string;
    rows: { key: string; label: string; values: (string | undefined)[] }[];
}) {
    return (
        <section className="flex flex-col gap-3">
            <h2 className="text-lg font-medium">{title}</h2>
            <div className={panel}>
                <table className="w-full text-sm" aria-label={title}>
                    <thead>
                        <tr className={header}>
                            <th scope="col" className={labelCell}>
                                {column}
                            </th>
                            {workouts.map(({ key, label }) => (
                                <th key={key} scope="col" className={`${dataCell} font-medium ${sideText[key]}`}>
                                    {label}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map(({ key, label, values }) => (
                            <tr key={key} className={`${row} last:border-0`}>
                                <th scope="row" className={labelCell}>
                                    {label}
                                </th>
                                <td className={dataCell}>{values[0] ?? missing}</td>
                                <td className={dataCell}>{values[1] ?? missing}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </section>
    );
}

function ZoneBar({ zone, color, label }: { zone?: HeartRateZone; color: string; label: string }) {
    return (
        <div className="flex min-w-0 flex-col gap-1" aria-label={label}>
            <div className="flex flex-wrap items-baseline justify-between gap-x-2 text-xs tabular-nums">
                <span className={muted}>{zone?.range ?? 'No data'}</span>
                <span>{zone ? `${zone.time} · ${zone.percent.toFixed(1)}%` : missing}</span>
            </div>
            <div className="h-2 overflow-hidden rounded-full bg-[#f0efec] dark:bg-[#232322]" aria-hidden="true">
                {zone && (
                    <div
                        className="h-full rounded-full"
                        style={{ width: `${zone.percent}%`, backgroundColor: color }}
                    />
                )}
            </div>
        </div>
    );
}

function CompareZones({ left, right }: { left: HeartRateZone[]; right: HeartRateZone[] }) {
    return (
        <section className="flex flex-col gap-3">
            <h2 className="text-lg font-medium">Heart rate zones</h2>
            <div className={`${card} grid grid-cols-[auto_1fr_1fr] items-center gap-x-4 gap-y-3`}>
                <span className="sr-only">Zone</span>
                {workouts.map(({ key, label }) => (
                    <span key={key} className={`text-xs font-medium ${sideText[key]}`}>
                        {label}
                    </span>
                ))}
                {Array.from({ length: 6 }, (_, i) => (
                    <Fragment key={i}>
                        <span className="text-xs font-medium whitespace-nowrap">Zone {i}</span>
                        {workouts.map(({ key, label, color }) => (
                            <ZoneBar
                                key={key}
                                zone={(key === 'a' ? left : right).find((zone) => zone.zone === i)}
                                color={color}
                                label={`${label}, Zone ${i}`}
                            />
                        ))}
                    </Fragment>
                ))}
            </div>
        </section>
    );
}

function comparisonColumns<T extends { key: string; label: string }>(left: T[], right: T[]) {
    return unionKeys(left, right, (c) => c.key).map(({ key, label }) => {
        const a = left.findIndex((c) => c.key === key);
        const b = right.findIndex((c) => c.key === key);
        const labelB = right[b]?.label;
        return {
            key,
            label: a >= 0 && labelB !== undefined && label !== labelB ? `${label} / ${labelB}` : label,
            a,
            b,
        };
    });
}

function CompareLaps({ left, right }: { left: ActivitySession; right: ActivitySession }) {
    const columns = comparisonColumns(left.lapColumns, right.lapColumns);

    return (
        <section className="flex flex-col gap-3">
            <h2 className="text-lg font-medium">Laps</h2>
            <div className={panel}>
                <table className="w-full text-sm" aria-label="Lap comparison">
                    <colgroup span={1} />
                    {columns.map(({ key }) => (
                        <colgroup key={key} span={2} />
                    ))}
                    <thead>
                        <tr className={header}>
                            <th scope="col" rowSpan={2} className={labelCell}>
                                Lap
                            </th>
                            {columns.map(({ key, label }) => (
                                <th
                                    key={key}
                                    scope="colgroup"
                                    colSpan={2}
                                    className={`${dataCell} border-l border-[#e3e3e0] text-center font-medium dark:border-[#3E3E3A]`}
                                >
                                    {label}
                                </th>
                            ))}
                        </tr>
                        <tr className={header}>
                            {columns.flatMap((c) =>
                                workouts.map(({ key, label }) => (
                                    <th
                                        key={`${c.key}-${key}`}
                                        scope="col"
                                        className={`${dataCell} font-medium ${sideText[key]} ${key === 'a' ? 'border-l border-[#e3e3e0] dark:border-[#3E3E3A]' : ''}`}
                                    >
                                        {label}
                                    </th>
                                )),
                            )}
                        </tr>
                    </thead>
                    <tbody>
                        {Array.from({ length: Math.max(left.laps.length, right.laps.length) }, (_, i) => (
                            <tr key={i} className={`${row} last:border-0`}>
                                <th scope="row" className={`${labelCell} tabular-nums`}>
                                    {i + 1}
                                </th>
                                {columns.map((c) => (
                                    <Fragment key={c.key}>
                                        <td className={`${dataCell} border-l border-[#e3e3e0] dark:border-[#3E3E3A]`}>
                                            {left.laps[i]?.[c.a] ?? missing}
                                        </td>
                                        <td className={dataCell}>{right.laps[i]?.[c.b] ?? missing}</td>
                                    </Fragment>
                                ))}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </section>
    );
}

function CompareSessions({ left, right }: { left: ActivitySession; right: ActivitySession }) {
    const summary = comparisonColumns(left.metrics, right.metrics).map(({ key, label, a, b }) => ({
        key,
        label,
        values: [left.metrics[a]?.value, right.metrics[b]?.value],
    }));
    const strokes = unionKeys(left.swim.strokes, right.swim.strokes, (s) => s.stroke).map(({ stroke }) => ({
        key: stroke,
        label: stroke || 'unknown',
        values: [left, right].map((session) => {
            const total = session.swim.strokes.find((s) => s.stroke === stroke);
            if (!total) return undefined;
            return `${total.lengths} ${total.lengths === 1 ? 'length' : 'lengths'} · ${Math.round(total.distance)} m · ${formatClock(total.duration)}`;
        }),
    }));

    return (
        <>
            <ComparisonTable title="Summary stats" column="Metric" rows={summary} />
            {(left.route.points.length > 1 || right.route.points.length > 1) && (
                <CompareRouteMap left={left.route.points} right={right.route.points} />
            )}
            {(left.series.channels.length > 0 || right.series.channels.length > 0) && (
                <CompareCharts left={left.series} right={right.series} />
            )}
            {(left.swim.lengths.length > 0 || right.swim.lengths.length > 0) && (
                <section className="flex flex-col gap-3">
                    <h2 className="text-lg font-medium">Pool lengths</h2>
                    <CompareSwimCharts left={left.swim} right={right.swim} />
                </section>
            )}
            {strokes.length > 0 && <ComparisonTable title="Stroke breakdown" column="Stroke" rows={strokes} />}
            {(left.heartRateZones.length > 0 || right.heartRateZones.length > 0) && (
                <CompareZones left={left.heartRateZones} right={right.heartRateZones} />
            )}
            {(left.laps.length > 0 || right.laps.length > 0) && <CompareLaps left={left} right={right} />}
        </>
    );
}

interface SessionSelection {
    id: string;
    index: number;
}

function sessionIndex(workout: ActivityDetail | null, selection: SessionSelection): number {
    return workout?.id === selection.id && selection.index < workout.sessions.length ? selection.index : 0;
}

export default function Compare({ activities, left, right }: Props) {
    const a = left?.id ?? '';
    const b = right?.id ?? '';
    const [selections, setSelections] = useState({ a: { id: a, index: 0 }, b: { id: b, index: 0 } });
    const [pending, setPending] = useState<typeof selections | null>(null);
    const loading = pending !== null;
    const active = pending?.a.id === a && pending.b.id === b ? pending : selections;
    const indexA = sessionIndex(left, active.a);
    const indexB = sessionIndex(right, active.b);
    const options = unionKeys(activities, [], (activity) => activity.id);
    const visit = (nextA: string, nextB: string, legA = nextA === a ? indexA : 0, legB = nextB === b ? indexB : 0) => {
        const next = { a: { id: nextA, index: legA }, b: { id: nextB, index: legB } };
        router.get(
            '/compare',
            { ...(nextA && { a: nextA }), ...(nextB && { b: nextB }) },
            {
                preserveState: true,
                replace: true,
                preserveScroll: true,
                onStart: () => setPending(next),
                onSuccess: () => {
                    setSelections(next);
                },
                onFinish: () => setPending(null),
            },
        );
    };
    const selectedA = left?.sessions[indexA];
    const selectedB = right?.sessions[indexB];

    return (
        <>
            <Head title="Compare activities" />
            <div className="min-h-screen bg-[#FDFDFC] p-6 text-[#1b1b18] lg:p-10 dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto flex w-full max-w-6xl flex-col gap-6">
                    <header>
                        <Link href="/activities" className={`text-sm hover:underline ${muted}`}>
                            &larr; All activities
                        </Link>
                        <h1 className="mt-4 text-2xl font-medium">Compare activities</h1>
                    </header>
                    <div
                        className={`${card} grid grid-cols-1 gap-3 sm:grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)]`}
                        aria-busy={loading}
                    >
                        {workouts.map(({ key, label, color }) => {
                            const id = key === 'a' ? a : b;
                            const other = key === 'a' ? b : a;
                            const sessions = (key === 'a' ? left : right)?.sessions ?? [];
                            const index = key === 'a' ? indexA : indexB;
                            const selected = sessions[index];
                            return (
                                <div
                                    key={key}
                                    className={`flex min-w-0 flex-col items-start gap-2 ${key === 'b' ? 'sm:order-last' : ''}`}
                                >
                                    <label
                                        htmlFor={`workout-${key}`}
                                        className="flex items-center gap-2 text-sm font-medium"
                                    >
                                        <span className="size-2.5 rounded-full" style={{ backgroundColor: color }} />
                                        {label}
                                    </label>
                                    <div className="flex w-full flex-wrap gap-2">
                                        <select
                                            id={`workout-${key}`}
                                            className={`${button} min-w-0 flex-1 basis-40 border-l-4`}
                                            style={{ borderLeftColor: color }}
                                            value={id}
                                            disabled={loading || options.length === 0}
                                            onChange={(event) =>
                                                key === 'a'
                                                    ? visit(event.target.value, b)
                                                    : visit(a, event.target.value)
                                            }
                                        >
                                            {id && !options.some((activity) => activity.id === id) && (
                                                <option value={id}>{id}</option>
                                            )}
                                            <option value="">Select a workout</option>
                                            {options.map((activity) => (
                                                <option
                                                    key={activity.id}
                                                    value={activity.id}
                                                    disabled={activity.id === other && activity.id !== id}
                                                >
                                                    {activity.start} · {activity.sport} · {activity.distance} ·{' '}
                                                    {activity.file}
                                                </option>
                                            ))}
                                        </select>
                                        {sessions.length > 1 && (
                                            <select
                                                aria-label={`${label} session`}
                                                className={`${button} max-w-full text-xs`}
                                                value={index}
                                                disabled={loading}
                                                onChange={(event) => {
                                                    const index = Number(event.target.value);
                                                    setSelections((previous) => ({
                                                        ...previous,
                                                        [key]: { id, index },
                                                    }));
                                                }}
                                            >
                                                {sessions.map((session, i) => (
                                                    <option key={i} value={i}>
                                                        Leg {i + 1} · {session.sport}
                                                    </option>
                                                ))}
                                            </select>
                                        )}
                                    </div>
                                    <div className="flex flex-wrap items-center gap-2">
                                        {selected && (
                                            <span
                                                className={`rounded-full px-2.5 py-0.5 text-xs font-medium ${sportBadge(selected.sport)}`}
                                            >
                                                {selected.sport}
                                            </span>
                                        )}
                                        {id && (
                                            <Link
                                                href={`/activities/${encodeURIComponent(id)}`}
                                                className={`text-xs hover:underline ${sideText[key]}`}
                                            >
                                                Open {label}
                                            </Link>
                                        )}
                                    </div>
                                </div>
                            );
                        })}
                        <button
                            type="button"
                            className={`${button} justify-self-start sm:mt-7 sm:self-start`}
                            disabled={loading || (!a && !b)}
                            onClick={() => visit(b, a, indexB, indexA)}
                        >
                            Swap
                        </button>
                    </div>

                    {selectedA && selectedB ? (
                        <CompareSessions left={selectedA} right={selectedB} />
                    ) : (
                        <p className={`text-sm ${muted}`}>
                            {a && b
                                ? 'One of the selected workouts has no session to compare.'
                                : 'Select two workouts to compare their stats, charts and laps.'}
                        </p>
                    )}
                </main>
            </div>
        </>
    );
}
