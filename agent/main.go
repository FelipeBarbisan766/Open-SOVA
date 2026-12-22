package main

import (
	"fmt"
	"log"
	"time"

	"open-sova/agent/collector"
)

const (
	collectInterval = 2 * time.Second
	kibPerMib       = 1024
	averageWindow   = 5
)

func main() {
	previousCPU, err := collector.ReadCPUTimes()
	if err != nil {
		log.Fatalf("read cpu: %v", err)
	}

	cpuAverage := collector.NewMovingAverage(averageWindow)

	ticker := time.NewTicker(collectInterval)
	defer ticker.Stop()

	for range ticker.C {
		currentCPU, err := collector.ReadCPUTimes()
		if err != nil {
			log.Printf("read cpu: %v", err)
			continue
		}

		memory, err := collector.ReadMemoryStats()
		if err != nil {
			log.Printf("read memory: %v", err)
			continue
		}

		cpuUsage := collector.CPUUsagePercent(previousCPU, currentCPU)

		fmt.Printf("CPU: %5.1f%% (avg %5.1f%%) | Memory: %5.1f%% (%d / %d MiB)\n",
			cpuUsage,
			cpuAverage.Add(cpuUsage),
			memory.UsagePercent(),
			memory.Used()/kibPerMib,
			memory.Total/kibPerMib)

		previousCPU = currentCPU
	}
}
