import 'leaflet/dist/leaflet.css';
import { useEffect, useMemo, useRef, useState } from 'react';
import type * as Leaflet from 'leaflet';
import type { LayerGroup, Map } from 'leaflet';

interface RouteGradient {
    key: string;
    label: string;
    unit: string;
    invert: boolean;
    values: (number | null)[];
}

interface Route {
    points: [number, number][];
    time: number[];
    gradients: RouteGradient[];
}

interface Props {
    route: Route;
    hoveredTime?: number | null;
    focusInterval?: { start: number; end: number } | null;
    onClearFocus?: () => void;
}

const GRAY = '#9ca3af';
const SOLID = '#f53003';
const BINS = 32;

// Muting OSM tiles with a filter avoids depending on a keyed basemap provider.
const TILE_FILTER = {
    light: 'grayscale(0.85) contrast(0.9) brightness(1.04)',
    dark: 'invert(1) hue-rotate(180deg) grayscale(0.85) brightness(0.85) contrast(0.85)',
};
const DARK_QUERY = '(prefers-color-scheme: dark)';

export function addRouteTiles(L: typeof Leaflet, map: Map) {
    const scheme = window.matchMedia(DARK_QUERY);
    const tilePane = map.getPane('tilePane');
    L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
        attribution: '&copy; <a href="https://www.openstreetmap.org/copyright">OpenStreetMap</a> contributors',
        maxZoom: 19,
    }).addTo(map);

    const onSchemeChange = () => {
        const dark = scheme.matches;
        if (tilePane) tilePane.style.filter = dark ? TILE_FILTER.dark : TILE_FILTER.light;
        map.getContainer().style.background = dark ? '#262626' : '#f2f2f0';
    };
    onSchemeChange();
    scheme.addEventListener('change', onSchemeChange);
    return () => scheme.removeEventListener('change', onSchemeChange);
}

// blue -> cyan -> green -> yellow -> red
const STOPS: [number, [number, number, number]][] = [
    [0, [37, 99, 235]],
    [1 / 3, [6, 182, 212]],
    [0.5, [34, 197, 94]],
    [0.75, [234, 179, 8]],
    [1, [220, 38, 38]],
];

function colorAt(t: number): string {
    let i = 1;
    while (i < STOPS.length - 1 && STOPS[i][0] < t) i++;
    const [t0, c0] = STOPS[i - 1];
    const [t1, c1] = STOPS[i];
    const f = t1 === t0 ? 0 : (t - t0) / (t1 - t0);
    const c = c0.map((a, k) => Math.round(a + (c1[k] - a) * f));
    return `rgb(${c[0]},${c[1]},${c[2]})`;
}

function percentile(sorted: number[], p: number): number {
    const i = Math.min(sorted.length - 1, Math.max(0, Math.round(((sorted.length - 1) * p) / 100)));
    return sorted[i];
}

// Colors span p1–p99 so a lone GPS spike can't flatten the scale; min/max stay exact for the legend.
function scale(gradient: RouteGradient) {
    const present = gradient.values.filter((v): v is number => v !== null).sort((a, b) => a - b);
    return {
        lo: percentile(present, 1),
        hi: percentile(present, 99),
        min: present[0],
        max: present[present.length - 1],
    };
}

function formatValue(v: number, unit: string): string {
    if (unit === '/km') {
        const s = Math.round(v);
        return `${Math.floor(s / 60)}:${String(s % 60).padStart(2, '0')} /km`;
    }
    if (unit === 'km/h') return `${v.toFixed(1)} ${unit}`;
    return `${Math.round(v)} ${unit}`;
}

function drawRoute(L: typeof Leaflet, layer: LayerGroup, points: [number, number][], gradient: RouteGradient | null) {
    layer.clearLayers();
    if (!gradient) {
        L.polyline(points, { color: SOLID, weight: 4 }).addTo(layer);
        return;
    }
    const { lo, hi } = scale(gradient);
    const bin = (v: number): number => {
        let t = hi === lo ? 0.5 : Math.min(1, Math.max(0, (v - lo) / (hi - lo)));
        if (gradient.invert) t = 1 - t;
        return Math.min(BINS - 1, Math.floor(t * BINS));
    };
    // Merge consecutive segments sharing a bin into one polyline (sharing endpoints).
    let run: [number, number][] = [points[0]];
    let runBin = -1;
    let runGray: boolean | null = null;
    const flush = () => {
        if (run.length > 1) {
            const color = runGray ? GRAY : colorAt((runBin + 0.5) / BINS);
            L.polyline(run, { color, weight: 4 }).addTo(layer);
        }
    };
    for (let i = 0; i + 1 < points.length; i++) {
        const v = gradient.values[i];
        const gray = v === null;
        const b = gray ? -1 : bin(v);
        if (run.length > 1 && (gray !== runGray || (!gray && b !== runBin))) {
            flush();
            run = [points[i]];
        }
        run.push(points[i + 1]);
        runBin = b;
        runGray = gray;
    }
    flush();
}

function nearestPoint(times: number[], time: number): number {
    let lo = 0;
    let hi = times.length;
    while (lo < hi) {
        const mid = Math.floor((lo + hi) / 2);
        if (times[mid] < time) lo = mid + 1;
        else hi = mid;
    }
    return lo > 0 && (lo === times.length || time - times[lo - 1] <= times[lo] - time) ? lo - 1 : lo;
}

export default function RouteMap({ route, hoveredTime, focusInterval, onClearFocus }: Props) {
    const ref = useRef<HTMLDivElement>(null);
    const [ctx, setCtx] = useState<{
        L: typeof Leaflet;
        map: Map;
        layer: LayerGroup;
        markers: Leaflet.CircleMarker[];
        hoverMarker: Leaflet.CircleMarker;
        fitPoints: (points: Route['points']) => void;
    } | null>(null);
    const [selected, setSelected] = useState<string | null>(null);
    const active = selected ?? route.gradients[0]?.key ?? 'solid';
    const gradient = route.gradients.find((g) => g.key === active) ?? null;
    const legend = useMemo(() => (gradient ? scale(gradient) : null), [gradient]);
    const { start, end } = focusInterval ?? {};
    const focusedPoints = useMemo(
        () =>
            start == null || end == null
                ? null
                : route.points.filter((_, i) => route.time[i] >= start && route.time[i] <= end),
        [route.points, route.time, start, end],
    );

    useEffect(() => {
        if (!ref.current || route.points.length < 2) return;
        let cancelled = false;
        let map: Map | undefined;
        let removeTileListener: (() => void) | undefined;

        void import('leaflet').then((L) => {
            if (cancelled || !ref.current) return;
            const instance = L.map(ref.current, { preferCanvas: true });
            map = instance;
            removeTileListener = addRouteTiles(L, instance);
            let fittedPoints: Route['points'] | undefined;
            const fitPoints = (points: Route['points']) => {
                if (points.length === 0 || points === fittedPoints) return;
                if (points.length === 1) {
                    instance.setView(points[0], instance.getMaxZoom());
                } else {
                    instance.fitBounds(L.latLngBounds(points), { padding: [24, 24] });
                }
                fittedPoints = points;
            };
            fitPoints(route.points);
            const layer = L.layerGroup().addTo(instance);
            const opts = { radius: 6, color: '#ffffff', weight: 2, fillOpacity: 1 };
            const markers = [
                L.circleMarker(route.points[0], { ...opts, fillColor: '#22c55e' }).addTo(instance),
                L.circleMarker(route.points[route.points.length - 1], { ...opts, fillColor: '#ef4444' }).addTo(
                    instance,
                ),
            ];
            const hoverMarker = L.circleMarker(route.points[0], {
                ...opts,
                radius: 8,
                fillColor: '#2563eb',
                interactive: false,
            });
            setCtx({ L, map: instance, layer, markers, hoverMarker, fitPoints });
        });

        return () => {
            cancelled = true;
            removeTileListener?.();
            setCtx(null);
            map?.remove();
        };
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, []);

    useEffect(() => {
        if (!ctx || route.points.length < 2) return;
        drawRoute(ctx.L, ctx.layer, route.points, gradient);
        ctx.markers.forEach((m) => m.bringToFront());
        if (ctx.map.hasLayer(ctx.hoverMarker)) ctx.hoverMarker.bringToFront();
    }, [ctx, route.points, gradient]);

    useEffect(() => {
        ctx?.fitPoints(focusedPoints?.length ? focusedPoints : route.points);
    }, [ctx, focusedPoints, route.points]);

    useEffect(() => {
        if (!ctx) return;
        const point =
            hoveredTime == null || route.time.length === 0
                ? undefined
                : route.points[nearestPoint(route.time, hoveredTime)];
        if (point) {
            ctx.hoverMarker.setLatLng(point).addTo(ctx.map).bringToFront();
        } else {
            ctx.hoverMarker.remove();
        }
    }, [ctx, hoveredTime, route.points, route.time]);

    return (
        <div>
            <div className="flex flex-wrap gap-1 border-b border-[#e3e3e0] px-3 py-2 dark:border-[#3E3E3A]">
                {[{ key: 'solid', label: 'Solid' }, ...route.gradients].map((g) => (
                    <button
                        key={g.key}
                        type="button"
                        aria-pressed={active === g.key}
                        onClick={() => setSelected(g.key)}
                        className={`rounded-md px-2.5 py-1 text-xs font-medium ${
                            active === g.key
                                ? 'bg-[#1b1b18] text-white dark:bg-[#EDEDEC] dark:text-[#1b1b18]'
                                : 'text-[#706f6c] hover:bg-[#f0efec] hover:text-[#1b1b18] dark:text-[#A1A09A] dark:hover:bg-[#232322] dark:hover:text-[#EDEDEC]'
                        }`}
                    >
                        {g.label}
                    </button>
                ))}
                {focusedPoints?.length === 0 && (
                    <span className="self-center px-2 text-xs text-[#706f6c] dark:text-[#A1A09A]">
                        No GPS points in lap
                    </span>
                )}
                {focusInterval && onClearFocus && (
                    <button
                        type="button"
                        onClick={onClearFocus}
                        className="ml-auto rounded-md px-2.5 py-1 text-xs font-medium underline"
                    >
                        Reset zoom
                    </button>
                )}
            </div>
            <div ref={ref} className="h-96 w-full" />
            {gradient && legend && (
                <div className="flex items-center gap-3 border-t border-[#e3e3e0] px-4 py-2.5 text-xs text-[#706f6c] tabular-nums dark:border-[#3E3E3A] dark:text-[#A1A09A]">
                    <span>{formatValue(gradient.invert ? legend.hi : legend.lo, gradient.unit)}</span>
                    <span
                        className="h-2 min-w-0 flex-1 rounded-full"
                        style={{
                            background: `linear-gradient(to right, ${STOPS.map(([t, c]) => `rgb(${c[0]},${c[1]},${c[2]}) ${t * 100}%`).join(', ')})`,
                        }}
                    />
                    <span>{formatValue(gradient.invert ? legend.lo : legend.hi, gradient.unit)}</span>
                    <span className="whitespace-nowrap">
                        · min {formatValue(legend.min, gradient.unit)} · max {formatValue(legend.max, gradient.unit)}
                    </span>
                </div>
            )}
        </div>
    );
}
