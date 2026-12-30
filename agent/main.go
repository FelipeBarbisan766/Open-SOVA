package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"time"
	"context"

	"open-sova/agent/collector"
	"open-sova/agent/sender"
	"open-sova/agent/logs"
)

const (
	defaultInterval = 2 * time.Second
	defaultAPIURL   = "http://192.168.76.50:5080/api/metrics"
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

	follower := logs.Follower{
		CursorPath: "login.cursor",
		RetryDelay: 5 * time.Second,
		Deliver: func(_ context.Context, event logs.LoginEvent) error {
			fmt.Printf("LOGIN %s | %s | user=%s | ip=%s | success=%t\n",
				event.OccurredAtUtc.Local().Format("02/01 15:04:05"),
				event.Service, event.Username, event.SourceIp, event.IsSuccess)
			return nil
		},
	}

	go func() {
		if err := follower.Run(context.Background()); err != nil {
			log.Println("login follower:", err)
		}
	}()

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