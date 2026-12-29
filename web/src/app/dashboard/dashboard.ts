import { DatePipe, DecimalPipe } from '@angular/common';
import { Component, computed, inject } from '@angular/core';
import { toSignal } from '@angular/core/rxjs-interop';
import { scan } from 'rxjs';
import { HistoryChart } from '../history-chart/history-chart';
import { Metric, MetricHistoryPoint } from '../models/metric';
import { MetricsService, parseUtc } from '../services/metrics.service';

const STALE_AFTER_MS = 15_000;
const BYTES_PER_GIB = 1024 ** 3;

@Component({
  selector: 'app-dashboard',
  imports: [DatePipe, DecimalPipe, HistoryChart],
  templateUrl: './dashboard.html',
  styleUrl: './dashboard.css',
})
export class Dashboard {
  private readonly metricsService = inject(MetricsService);

  // Keeps the last good reading when a request fails.
  private readonly latestState = toSignal(
    this.metricsService.watchLatest().pipe(
      scan(
        (state, metric) => ({
          metric: metric ?? state.metric,
          hasError: metric === null,
          checkedAt: Date.now(),
        }),
        { metric: null as Metric | null, hasError: false, checkedAt: 0 },
      ),
    ),
  );

  private readonly history = toSignal(
    this.metricsService.watchHistory().pipe(
      scan((previous, next) => next ?? previous, [] as MetricHistoryPoint[]),
    ),
    { initialValue: [] as MetricHistoryPoint[] },
  );

  protected readonly metric = computed(() => this.latestState()?.metric ?? null);

  protected readonly status = computed(() => {
    const state = this.latestState();
    if (!state) return 'Conectando…';
    if (state.hasError) return 'Sem resposta da API';
    const age = state.checkedAt - parseUtc(state.metric!.collectedAtUtc);
    return age > STALE_AFTER_MS ? 'Agente sem enviar dados' : 'Ao vivo';
  });

  private readonly sortedHistory = computed(() =>
    this.history()
      .map((point) => ({ ...point, time: parseUtc(point.timestamp) }))
      .sort((a, b) => a.time - b.time),
  );

  protected readonly cpuPoints = computed(() =>
    this.sortedHistory().map((point) => ({ time: point.time, value: point.averageCpu })),
  );

  protected readonly memoryPoints = computed(() =>
    this.sortedHistory().map((point) => ({ time: point.time, value: point.averageMemory })),
  );

  protected toGib(bytes: number): number {
    return bytes / BYTES_PER_GIB;
  }
}
