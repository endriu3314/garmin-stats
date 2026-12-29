import { sportBadge } from './activityStyles';

const pill = 'cursor-pointer rounded-full px-3 py-1 text-xs font-medium transition-colors';
const idle =
    'border border-[#e3e3e0] text-[#706f6c] hover:border-[#c9c9c4] hover:text-[#1b1b18] dark:border-[#3E3E3A] dark:text-[#A1A09A] dark:hover:border-[#5a5a55] dark:hover:text-[#EDEDEC]';
const selected = 'bg-[#1b1b18] text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]';

export function togglePill(active: boolean, activeStyle = selected): string {
    return `${pill} ${active ? activeStyle : idle}`;
}

interface Props {
    activities: { sport: string }[];
    sport: string;
    onChange: (sport: string) => void;
}

export default function SportFilters({ activities, sport, onChange }: Props) {
    if (activities.length === 0) return null;

    const sportCounts = new Map<string, number>();
    for (const a of activities) {
        sportCounts.set(a.sport, (sportCounts.get(a.sport) ?? 0) + 1);
    }
    const filters = [...sportCounts.entries()].sort((a, b) => b[1] - a[1]);

    return (
        <div role="group" aria-label="Sport" className="flex flex-wrap items-center gap-2">
            <button
                type="button"
                aria-pressed={sport === 'all'}
                onClick={() => onChange('all')}
                className={togglePill(sport === 'all')}
            >
                All {activities.length}
            </button>
            {filters.map(([name, count]) => (
                <button
                    key={name}
                    type="button"
                    aria-pressed={sport === name}
                    onClick={() => onChange(name)}
                    className={togglePill(sport === name, sportBadge(name))}
                >
                    {name} {count}
                </button>
            ))}
        </div>
    );
}
