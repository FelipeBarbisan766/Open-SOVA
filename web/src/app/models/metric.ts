export interface Metric {
  id: number;
  hostname: string;
  collectedAtUtc: string;
  cpuUsagePercent: number;
  cpuAveragePercent: number;
  memoryTotalBytes: number;
  memoryUsedBytes: number;
  memoryUsedPercent: number;
}

export interface MetricHistoryPoint {
  timestamp: string;
  averageCpu: number;
  maxCpu: number;
  averageMemory: number;
  maxMemory: number;
}
