import { Head, Link } from '@inertiajs/react';

interface Activity {
    id: string;
    file: string;
    sport: string;
    start: string;
    duration: string;
    distance: string;
    pace: string;
    swolf: string;
    avgHeartRate: number;
    maxHeartRate: number;
    calories: number;
}

interface SkippedFile {
    file: string;
    error: string;
}

interface Props {
    activities: Activity[];
    skipped: SkippedFile[];
}

const sportBadge: Record<string, string> = {
    cycling: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-500/15 dark:text-emerald-300',
    swimming: 'bg-sky-100 text-sky-800 dark:bg-sky-500/15 dark:text-sky-300',
    walking: 'bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300',
    running: 'bg-rose-100 text-rose-800 dark:bg-rose-500/15 dark:text-rose-300',
};

export default function Index({ activities, skipped }: Props) {
    const counts = { cycling: 0, swimming: 0, walking: 0, other: 0 };
    for (const a of activities) {
        if (a.sport === 'cycling' || a.sport === 'swimming' || a.sport === 'walking') {
            counts[a.sport]++;
        } else {
            counts.other++;
        }
    }
    const summary =
        `${activities.length} ${activities.length === 1 ? 'activity' : 'activities'}: ` +
        `${counts.cycling} cycling, ${counts.swimming} swimming, ${counts.walking} walking` +
        (counts.other > 0 ? `, ${counts.other} other` : '');

    const showSwolf = activities.some((a) => a.swolf !== '');

    const numeric = 'px-4 py-2.5 text-right tabular-nums whitespace-nowrap';

    return (
        <>
            <Head title="Activities" />

            <div className="min-h-screen bg-[#FDFDFC] p-6 text-[#1b1b18] lg:p-10 dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="mx-auto w-full max-w-6xl">
                    <h1 className="text-2xl font-medium">Activities</h1>
                    <p className="mt-1 text-sm text-[#706f6c] dark:text-[#A1A09A]">{summary}</p>

                    {skipped.length > 0 && (
                        <div className="mt-4 rounded-lg border border-amber-200 bg-amber-50 px-4 py-3 text-sm text-amber-800 dark:border-amber-500/30 dark:bg-amber-500/10 dark:text-amber-300">
                            <p className="font-medium">Some files could not be read:</p>
                            <ul className="mt-1 list-inside list-disc">
                                {skipped.map((s) => (
                                    <li key={s.file}>
                                        <span className="font-mono">{s.file}</span>: {s.error}
                                    </li>
                                ))}
                            </ul>
                        </div>
                    )}

                    {activities.length === 0 ? (
                        <p className="mt-8 text-[#706f6c] dark:text-[#A1A09A]">No FIT files found.</p>
                    ) : (
                        <div className="mt-6 overflow-x-auto rounded-lg border border-[#e3e3e0] bg-white dark:border-[#3E3E3A] dark:bg-[#161615]">
                            <table className="w-full min-w-[760px] text-sm">
                                <thead>
                                    <tr className="border-b border-[#e3e3e0] text-left text-xs tracking-wide text-[#706f6c] uppercase dark:border-[#3E3E3A] dark:text-[#A1A09A]">
                                        <th className="px-4 py-3 font-medium">File</th>
                                        <th className="px-4 py-3 font-medium">Sport</th>
                                        <th className="px-4 py-3 font-medium">Start</th>
                                        <th className={`${numeric} font-medium`}>Duration</th>
                                        <th className={`${numeric} font-medium`}>Distance</th>
                                        <th className={`${numeric} font-medium`}>Pace / Speed</th>
                                        {showSwolf && <th className={`${numeric} font-medium`}>SWOLF</th>}
                                        <th className={`${numeric} font-medium`}>Avg HR</th>
                                        <th className={`${numeric} font-medium`}>Max HR</th>
                                        <th className={`${numeric} font-medium`}>Calories</th>
                                    </tr>
                                </thead>
                                <tbody>
                                    {activities.map((a) => (
                                        <tr
                                            key={a.file + a.start}
                                            className="border-b border-[#e3e3e0] last:border-0 odd:bg-[#FDFDFC] even:bg-white hover:bg-[#f6f6f4] dark:border-[#3E3E3A] dark:odd:bg-[#161615] dark:even:bg-[#1a1a19] dark:hover:bg-[#232322]"
                                        >
                                            <td className="px-4 py-2.5 font-mono text-xs whitespace-nowrap">
                                                <Link href={`/activities/${a.id}`} className="hover:underline">
                                                    {a.file}
                                                </Link>
                                            </td>
                                            <td className="px-4 py-2.5 whitespace-nowrap">
                                                <span
                                                    className={`inline-block rounded-full px-2.5 py-0.5 text-xs font-medium ${sportBadge[a.sport] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-500/15 dark:text-zinc-300'}`}
                                                >
                                                    {a.sport}
                                                </span>
                                            </td>
                                            <td className="px-4 py-2.5 whitespace-nowrap">{a.start}</td>
                                            <td className={numeric}>{a.duration}</td>
                                            <td className={numeric}>{a.distance}</td>
                                            <td className={numeric}>{a.pace}</td>
                                            {showSwolf && <td className={numeric}>{a.swolf || '-'}</td>}
                                            <td className={numeric}>{a.avgHeartRate}</td>
                                            <td className={numeric}>{a.maxHeartRate}</td>
                                            <td className={numeric}>{a.calories}</td>
                                        </tr>
                                    ))}
                                </tbody>
                            </table>
                        </div>
                    )}
                </main>
            </div>
        </>
    );
}
