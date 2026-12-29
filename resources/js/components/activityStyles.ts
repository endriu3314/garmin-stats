const sports: Record<string, string> = {
    cycling: 'bg-emerald-100 text-emerald-800 dark:bg-emerald-500/15 dark:text-emerald-300',
    swimming: 'bg-sky-100 text-sky-800 dark:bg-sky-500/15 dark:text-sky-300',
    walking: 'bg-amber-100 text-amber-800 dark:bg-amber-500/15 dark:text-amber-300',
    running: 'bg-rose-100 text-rose-800 dark:bg-rose-500/15 dark:text-rose-300',
};

export function sportBadge(sport: string): string {
    return sports[sport] ?? 'bg-zinc-100 text-zinc-700 dark:bg-zinc-500/15 dark:text-zinc-300';
}
