import { Component, computed, input } from '@angular/core';

export interface ChartPoint {
  time: number;
  value: number;
}

const MAX_GAP_MS = 2 * 60_000;

@Component({
  selector: 'app-history-chart',
  template: `
    <svg viewBox="0 0 100 100" preserveAspectRatio="none" role="img" [attr.aria-label]="label()">
      <path [attr.d]="path()" />
    </svg>
  `,
  styles: `
    svg { width: 100%; height: 9rem; border-block: 1px solid var(--line); }
    path { fill: none; stroke: var(--accent); stroke-width: 2; vector-effect: non-scaling-stroke; stroke-linecap: round; }
  `,
})
export class HistoryChart {
  readonly points = input.required<ChartPoint[]>();
  readonly label = input.required<string>();

  // X is real time and Y is 0–100%. A gap in the data lifts the "pen".
  protected readonly path = computed(() => {
    const points = this.points();
    if (points.length === 0) return '';
    const start = points[0].time;
    const range = points[points.length - 1].time - start || 1;

    return points
      .map((point, index) => {
        const isNewLine = index === 0 || point.time - points[index - 1].time > MAX_GAP_MS;
        const x = ((point.time - start) / range) * 100;
        return `${isNewLine ? 'M' : 'L'}${x} ${100 - point.value}`;
      })
      .join(' ');
  });
}
