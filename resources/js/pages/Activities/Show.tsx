import { Head, Link } from '@inertiajs/react';

interface Summary {
    start: string;
    duration: string;
    elapsed: string;
    distance: number;
    pace: string;
    avgHeartRate: number;
    maxHeartRate: number;
    avgCadence: number;
    maxCadence: number;
    ascent: number;
    descent: number;
    calories: number;
}

interface Session extends Summary {
    sport: string;
}

interface Props {
    activity: {
        id: string;
        sessions: Session[];
        laps: Summary[];
    };
}

const sportBadge: Record<string, string> = {
    cycling: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-500/15 dark:text-emerald-300',
    swimming: 'bg-sky-100 text-sky-800 dark:bg-sky-500/15 dark:text-sky-300',
    walking: 'bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300',
};

export default function Show({ activity }: Props) {
    const first = activity.sessions[0];
    const numeric = 'px-4 py-2.5 text-right tabular-nums whitespace-nowrap';

    const stats = (s: Summary) =>
        [
            { label: 'Duration', value: s.duration },
            { label: 'Elapsed', value: s.elapsed },
            { label: 'Distance (km)', value: s.distance.toFixed(2) },
            { label: 'Pace / Speed', value: s.pace },
            { label: 'Avg HR', value: `${s.avgHeartRate}`, hidden: s.avgHeartRate === 0 },
            { label: 'Max HR', value: `${s.maxHeartRate}`, hidden: s.maxHeartRate === 0 },
            { label: 'Avg cadence', value: `${s.avgCadence}`, hidden: s.avgCadence === 0 },
            {
                label: 'Ascent / Descent (m)',
                value: `${s.ascent} / ${s.descent}`,
                hidden: s.ascent === 0 && s.descent === 0,
            },
            { label: 'Calories', value: `${s.calories}`, hidden: s.calories === 0 },
        ].filter((stat) => !stat.hidden);

    return (
        <>
            <Head title={first ? `${first.sport} ${first.start}` : activity.id} />

            <div className="min-h-screen bg-[#FDFDFC] p-6 text-[#1b1b18] lg:p-10 dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto w-full max-w-6xl">
                    <Link href="/activities" className="text-sm text-[#706f6c] hover:underline dark:text-[#A1A09A]">
                        &larr; All activities
                    </Link>

                    <div className="mt-4 flex items-center gap-3">
                        {first && (
                            <span
                                className={`inline-block rounded-full px-3 py-1 text-sm font-medium ${sportBadge[first.sport] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-500/15 dark:text-zinc-300'}`}
                            >
                                {first.sport}
                            </span>
                        )}
                        <h1 className="text-2xl font-medium">{first ? first.start : activity.id}</h1>
                    </div>
                    <p className="mt-1 font-mono text-xs text-[#706f6c] dark:text-[#A1A09A]">{activity.id}</p>

                    {activity.sessions.map((s, i) => (
                        <section key={i} className="mt-6">
                            <div className="grid grid-cols-2 gap-3 sm:grid-cols-3 lg:grid-cols-5">
                                {stats(s).map((stat) => (
                                    <div
                                        key={stat.label}
                                        className="rounded-lg border border-[#e3e3e0] bg-white px-4 py-3 dark:border-[#3E3E3A] dark:bg-[#161615]"
                                    >
                                        <p className="text-xs tracking-wide text-[#706f6c] uppercase dark:text-[#A1A09A]">
                                            {stat.label}
                                        </p>
                                        <p className="mt-1 text-lg font-medium tabular-nums">{stat.value}</p>
                                    </div>
                                ))}
                            </div>
                        </section>
                    ))}

                    {activity.laps.length > 0 && (
                        <section className="mt-8">
                            <h2 className="text-lg font-medium">Laps</h2>
                            <div className="mt-3 overflow-x-auto rounded-lg border border-[#e3e3e0] bg-white dark:border-[#3E3E3A] dark:bg-[#161615]">
                                <table className="w-full min-w-[680px] text-sm">
                                    <thead>
                                        <tr className="border-b border-[#e3e3e0] text-left text-xs tracking-wide text-[#706f6c] uppercase dark:border-[#3E3E3A] dark:text-[#A1A09A]">
                                            <th className="px-4 py-3 font-medium">#</th>
                                            <th className="px-4 py-3 font-medium">Start</th>
                                            <th className={`${numeric} font-medium`}>Duration</th>
                                            <th className={`${numeric} font-medium`}>Distance (km)</th>
                                            <th className={`${numeric} font-medium`}>Pace / Speed</th>
                                            <th className={`${numeric} font-medium`}>Avg HR</th>
                                            <th className={`${numeric} font-medium`}>Max HR</th>
                                            <th className={`${numeric} font-medium`}>Calories</th>
                                        </tr>
                                    </thead>
                                    <tbody>
                                        {activity.laps.map((lap, i) => (
                                            <tr
                                                key={i}
                                                className="border-b border-[#e3e3e0] last:border-0 odd:bg-[#FDFDFC] even:bg-white hover:bg-[#f6f6f4] dark:border-[#3E3E3A] dark:odd:bg-[#161615] dark:even:bg-[#1a1a19] dark:hover:bg-[#232322]"
                                            >
                                                <td className="px-4 py-2.5">{i + 1}</td>
                                                <td className="px-4 py-2.5 whitespace-nowrap">{lap.start}</td>
                                                <td className={numeric}>{lap.duration}</td>
                                                <td className={numeric}>{lap.distance.toFixed(2)}</td>
                                                <td className={numeric}>{lap.pace}</td>
                                                <td className={numeric}>{lap.avgHeartRate}</td>
                                                <td className={numeric}>{lap.maxHeartRate}</td>
                                                <td className={numeric}>{lap.calories}</td>
                                            </tr>
                                        ))}
                                    </tbody>
                                </table>
                            </div>
                        </section>
                    )}
                </main>
            </div>
        </>
    );
}
