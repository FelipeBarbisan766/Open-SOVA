package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"open-sova/agent/collector"
	"open-sova/agent/sender"
)

const (
	defaultInterval = 2 * time.Second
	defaultAPIURL   = "http://localhost:8080/api/metrics"
	bytesPerKib     = 1024
	kibPerMib       = 1024
	averageWindow   = 5
)

func main() {
	interval := flag.Duration("interval", defaultInterval, "collect and send interval")
	apiURL := flag.String("api-url", defaultAPIURL, "metrics endpoint")
	flag.Parse()

	if *interval <= 0 {
		log.Fatal("interval must be positive")
	}

	hostname, err := os.Hostname()
	if err != nil {
		log.Fatalf("read hostname: %v", err)
	}

	previousCPU, err := collector.ReadCPUTimes()
	if err != nil {
		log.Fatalf("read cpu: %v", err)
	}

	cpuAverage := collector.NewMovingAverage(averageWindow)
	metricsSender := sender.New(*apiURL)

	ticker := time.NewTicker(*interval)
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

		payload := sender.Payload{
			Hostname:    hostname,
			CollectedAt: time.Now().UTC(),
			CPU: sender.CPUMetrics{
				UsagePercent: collector.CPUUsagePercent(previousCPU, currentCPU),
			},
			Memory: sender.MemoryMetrics{
				TotalBytes:  uint64(memory.Total) * bytesPerKib,
				UsedBytes:   uint64(memory.Used()) * bytesPerKib,
				UsedPercent: memory.UsagePercent(),
			},
		}
		payload.CPU.AveragePercent = cpuAverage.Add(payload.CPU.UsagePercent)
		previousCPU = currentCPU

		fmt.Printf("CPU: %5.1f%% (avg %5.1f%%) | Memory: %5.1f%% (%d / %d MiB)\n",
			payload.CPU.UsagePercent,
			payload.CPU.AveragePercent,
			payload.Memory.UsedPercent,
			memory.Used()/kibPerMib,
			memory.Total/kibPerMib)

		if err := metricsSender.Send(payload); err != nil {
			log.Printf("sample dropped: %v", err)
		}
	}
}