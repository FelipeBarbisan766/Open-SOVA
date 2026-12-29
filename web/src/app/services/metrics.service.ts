import { HttpClient } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable, catchError, exhaustMap, of, timer } from 'rxjs';
import { Metric, MetricHistoryPoint } from '../models/metric';
import { environment } from '../../environments/environment.development';

const LATEST_INTERVAL_MS = 2_000;
const HISTORY_INTERVAL_MS = 60_000;

@Injectable({ providedIn: 'root' })
export class MetricsService {
  private readonly http = inject(HttpClient);

  watchLatest(): Observable<Metric | null> {
    return this.poll<Metric>('/api/metrics/latest', LATEST_INTERVAL_MS);
  }

  watchHistory(): Observable<MetricHistoryPoint[] | null> {
    return this.poll<MetricHistoryPoint[]>('/api/metrics/history', HISTORY_INTERVAL_MS);
  }

  // null means the request failed; the timer keeps running and tries again.
  private poll<T>(url: string, intervalMs: number): Observable<T | null> {
    return timer(0, intervalMs).pipe(
      exhaustMap(() =>
        this.http.get<T>(`${environment.apiUrl}${url}`).pipe(catchError(() => of(null))),
      ),
    );
  }
}

// Dates read back from SQLite may arrive without "Z" and would be read as local time.
export function parseUtc(value: string): number {
  const hasZone = /(Z|[+-]\d{2}:\d{2})$/.test(value);
  return Date.parse(hasZone ? value : `${value}Z`);
}
