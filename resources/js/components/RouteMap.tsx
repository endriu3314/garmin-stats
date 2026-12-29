import 'leaflet/dist/leaflet.css';
import { useEffect, useRef } from 'react';
import type { Map } from 'leaflet';

export default function RouteMap({ route }: { route: [number, number][] }) {
    const ref = useRef<HTMLDivElement>(null);

    useEffect(() => {
        if (!ref.current || route.length < 2) return;
        let map: Map | undefined;
        let cancelled = false;

        void import('leaflet').then((L) => {
            if (cancelled || !ref.current) return;
            map = L.map(ref.current);
            L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
                attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
                maxZoom: 19,
            }).addTo(map);
            const line = L.polyline(route, { color: '#f53003', weight: 4 }).addTo(map);
            L.circleMarker(route[0], {
                radius: 6,
                color: '#ffffff',
                weight: 2,
                fillColor: '#22c55e',
                fillOpacity: 1,
            }).addTo(map);
            L.circleMarker(route[route.length - 1], {
                radius: 6,
                color: '#ffffff',
                weight: 2,
                fillColor: '#ef4444',
                fillOpacity: 1,
            }).addTo(map);
            map.fitBounds(line.getBounds(), { padding: [24, 24] });
        });

        return () => {
            cancelled = true;
            map?.remove();
        };
    }, [route]);

    return <div ref={ref} className="h-96 w-full" />;
}
