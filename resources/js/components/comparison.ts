export const workouts = [
    { key: 'a', label: 'Workout A', color: '#0ea5e9' },
    { key: 'b', label: 'Workout B', color: '#f53003' },
] as const;

export function unionKeys<T>(left: T[], right: T[], key: (item: T) => string): T[] {
    const items = new Map<string, T>();
    for (const item of [...left, ...right]) {
        const id = key(item);
        if (!items.has(id)) items.set(id, item);
    }
    return [...items.values()];
}
