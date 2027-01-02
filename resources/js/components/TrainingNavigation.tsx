import { Link } from '@inertiajs/react';

const pages = [
    { name: 'Activities', href: '/activities' },
    { name: 'Trends', href: '/trends' },
] as const;

export default function TrainingNavigation({ current }: { current: (typeof pages)[number]['name'] }) {
    return (
        <nav aria-label="Training" className="flex items-center gap-4 text-sm text-[#706f6c] dark:text-[#A1A09A]">
            {pages.map(({ name, href }) => (
                <Link
                    key={name}
                    href={href}
                    aria-current={current === name ? 'page' : undefined}
                    className="underline-offset-4 hover:underline aria-[current=page]:font-medium aria-[current=page]:text-[#1b1b18] aria-[current=page]:underline dark:aria-[current=page]:text-[#EDEDEC]"
                >
                    {name}
                </Link>
            ))}
        </nav>
    );
}
