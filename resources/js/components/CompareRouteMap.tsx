import { useEffect, useRef } from 'react';
import type { Map } from 'leaflet';
import { addRouteTiles } from './RouteMap';
import { muted } from './charts';
import { workouts } from './comparison';

type Route = [number, number][];

export default function CompareRouteMap({ left, right }: { left: Route; right: Route }) {
    const ref = useRef<HTMLDivElement>(null);

    useEffect(() => {
        let cancelled = false;
        let map: Map | undefined;
        let removeTileListener: (() => void) | undefined;

        void import('leaflet').then((L) => {
            if (cancelled || !ref.current) return;
            map = L.map(ref.current, { preferCanvas: true, scrollWheelZoom: false });
            removeTileListener = addRouteTiles(L, map);
            const bounds = L.latLngBounds([]);
            for (const { key, color } of workouts) {
                const points = key === 'a' ? left : right;
                if (points.length < 2) continue;
                const line = L.polyline(points, { color, weight: 4, dashArray: key === 'b' ? '6 6' : undefined });
                line.addTo(map);
                bounds.extend(line.getBounds());
            }
            if (bounds.isValid()) map.fitBounds(bounds, { padding: [24, 24], maxZoom: 19 });
        });

        return () => {
            cancelled = true;
            removeTileListener?.();
            map?.remove();
        };
    }, [left, right]);

    return (
        <section className="flex flex-col gap-3">
            <h2 className="text-lg font-medium">Route map</h2>
            <div className="relative z-0 isolate overflow-hidden rounded-lg border border-[#e3e3e0] bg-white dark:border-[#3E3E3A] dark:bg-[#161615]">
                <div
                    ref={ref}
                    className="h-72 w-full bg-[#f2f2f0] sm:h-96 dark:bg-[#262626]"
                    aria-label="Workout routes"
                />
                <div className={`flex flex-wrap gap-4 px-4 py-3 text-xs ${muted}`}>
                    {workouts.map(({ key, label, color }) => (
                        <span key={key} className="flex items-center gap-1.5">
                            <span
                                className={`w-4 border-t-2 ${key === 'b' ? 'border-dashed' : ''}`}
                                style={{ borderColor: color }}
                            />
                            {label}
                            {(key === 'a' ? left : right).length < 2 && ' · no route'}
                        </span>
                    ))}
                </div>
            </div>
        </section>
    );
}
