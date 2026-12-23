package sender

import "time"

type Payload struct {
	Hostname    string        `json:"hostname"`
	CollectedAt time.Time     `json:"collectedAt"`
	CPU         CPUMetrics    `json:"cpu"`
	Memory      MemoryMetrics `json:"memory"`
}

type CPUMetrics struct {
	UsagePercent   float64 `json:"usagePercent"`
	AveragePercent float64 `json:"averagePercent"`
}

type MemoryMetrics struct {
	TotalBytes  uint64  `json:"totalBytes"`
	UsedBytes   uint64  `json:"usedBytes"`
	UsedPercent float64 `json:"usedPercent"`
}
