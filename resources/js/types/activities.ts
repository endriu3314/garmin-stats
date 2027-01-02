import type { ChannelStats, Series, SeriesChannel } from '../components/ActivityCharts';
import type { Pause } from '../components/charts';
import type { Swim } from '../components/SwimCharts';

export interface ActivityRow {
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
    startedAt: string;
    durationSeconds: number;
    distanceMeters: number;
}

interface LapColumn {
    key: string;
    label: string;
}

export interface HeartRateZone {
    zone: number;
    range: string;
    time: string;
    percent: number;
}

export interface ActivitySession {
    sport: string;
    subSport: string;
    start: string;
    metrics: (LapColumn & { value: string })[];
    heartRateZones: HeartRateZone[];
    heartRateZonesSource: string;
    lapColumns: LapColumn[];
    laps: string[][];
    lapIntervals: { start: number; end: number }[];
    lapStats: Record<string, ChannelStats>[];
    lengthColumns: LapColumn[];
    lapLengths: string[][][];
    route: {
        points: [number, number][];
        time: number[];
        gradients: Omit<SeriesChannel, 'avg' | 'max' | 'elapsed'>[];
    };
    swim: Swim;
    series: Series;
    elapsedMetrics: (LapColumn & { value: string })[];
    elapsedLaps: string[][];
    elapsedLapLengths: string[][][];
    elapsedLapStats: Record<string, ChannelStats>[];
    pauses: Pause[];
    pausedTime: string;
}

export interface FileMetadata {
    manufacturer?: string;
    productName?: string;
    productId?: number;
    serialNumber?: number;
    createdAt?: string;
    fileType?: string;
}

export interface ActivityDetail {
    id: string;
    sessions: ActivitySession[];
    fileMetadata?: FileMetadata;
}
