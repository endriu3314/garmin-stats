import { Head, Link } from '@inertiajs/react';

const sports = [
    { name: 'Cycling', className: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-500/15 dark:text-emerald-300' },
    { name: 'Swimming', className: 'bg-sky-100 text-sky-800 dark:bg-sky-500/15 dark:text-sky-300' },
    { name: 'Walking', className: 'bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300' },
    { name: 'Sleep', className: 'bg-indigo-100 text-indigo-800 dark:bg-indigo-500/15 dark:text-indigo-300' },
];

export default function Welcome() {
    return (
        <>
            <Head title="Garmin Stats" />

            <div className="flex min-h-screen items-center justify-center bg-[#FDFDFC] p-6 text-[#1b1b18] dark:bg-[#0a0a0a] dark:text-[#EDEDEC]">
                <main className="w-full max-w-xl rounded-lg border border-[#e3e3e0] bg-white p-8 lg:p-12 dark:border-[#3E3E3A] dark:bg-[#161615]">
                    <h1 className="text-3xl font-semibold tracking-tight">Garmin Stats</h1>
                    <p className="mt-3 text-[#706f6c] dark:text-[#A1A09A]">
                        Your Garmin activities and sleep history, decoded straight from .FIT and .CSV exports.
                    </p>

                    <div className="mt-6 flex flex-wrap gap-2">
                        {sports.map((sport) => (
                            <span
                                key={sport.name}
                                className={`rounded-full px-3 py-1 text-xs font-medium ${sport.className}`}
                            >
                                {sport.name}
                            </span>
                        ))}
                    </div>

                    <div className="mt-8 flex flex-wrap gap-3">
                        <Link
                            href="/activities"
                            className="inline-flex items-center gap-2 rounded-md bg-[#1b1b18] px-5 py-2.5 text-sm font-medium text-white hover:bg-black dark:bg-[#EDEDEC] dark:text-[#1b1b18] dark:hover:bg-white"
                        >
                            View activities
                            <span aria-hidden="true">→</span>
                        </Link>
                        <Link
                            href="/sleep"
                            className="inline-flex items-center gap-2 rounded-md border border-[#e3e3e0] px-5 py-2.5 text-sm font-medium text-[#1b1b18] hover:border-[#c9c9c4] dark:border-[#3E3E3A] dark:text-[#EDEDEC] dark:hover:border-[#5a5a55]"
                        >
                            View sleep
                            <span aria-hidden="true">→</span>
                        </Link>
                    </div>
                </main>
            </div>
        </>
    );
}
