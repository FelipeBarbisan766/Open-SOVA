package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"open-sova/agent/collector"
	"open-sova/agent/logs"
	"open-sova/agent/sender"
)

const (
	defaultInterval    = 2 * time.Second
	defaultAPIURL      = "http://192.168.76.50:5080/api/metrics"
	bytesPerKib        = 1024
	kibPerMib          = 1024
	averageWindow      = 5
	defaultLoginAPIURL = "http://192.168.76.50:5080/api/login-events"
)

func main() {
	interval := flag.Duration("interval", defaultInterval, "collect and send interval")
	apiURL := flag.String("api-url", defaultAPIURL, "metrics endpoint")
	loginAPIURL := flag.String("login-api-url", defaultLoginAPIURL, "login events endpoint")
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

	loginSender := sender.NewLoginEventSender(*loginAPIURL)

	networkCollector := collector.NewNetworkCollector()

	reporter := &connectionReporter{}

	follower := logs.Follower{
		CursorPath: "login.cursor",
		RetryDelay: 5 * time.Second,
		Deliver:    loginSender.Send,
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

		// A network failure must not discard the CPU and memory sample.
		networkRates, err := networkCollector.Collect()
		if err != nil {
			log.Printf("collect network: %v", err)
		}

		reporter.Report()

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
			NetworkInterfaces: toNetworkMetrics(networkRates),
		}
		payload.CPU.AveragePercent = cpuAverage.Add(payload.CPU.UsagePercent)
		previousCPU = currentCPU

		fmt.Printf("CPU: %5.1f%% (avg %5.1f%%) | Memory: %5.1f%% (%d / %d MiB)\n",
			payload.CPU.UsagePercent,
			payload.CPU.AveragePercent,
			payload.Memory.UsedPercent,
			memory.Used()/kibPerMib,
			memory.Total/kibPerMib)
		for _, rate := range networkRates {
			fmt.Printf("%s: down %.1f KB/s, up %.1f KB/s\n",
				rate.InterfaceName,
				rate.ReceivedBytesPerSecond/1024,
				rate.SentBytesPerSecond/1024)
		}

		if err := metricsSender.Send(payload); err != nil {
			log.Printf("sample dropped: %v", err)
		}
	}
}

// toNetworkMetrics always returns a non-nil slice, so the JSON carries [] instead of null.
func toNetworkMetrics(rates []collector.NetworkRate) []sender.NetworkInterfaceMetrics {
	metrics := make([]sender.NetworkInterfaceMetrics, 0, len(rates))

	for _, rate := range rates {
		metrics = append(metrics, sender.NetworkInterfaceMetrics{
			InterfaceName:          rate.InterfaceName,
			ReceivedBytesPerSecond: rate.ReceivedBytesPerSecond,
			SentBytesPerSecond:     rate.SentBytesPerSecond,
		})
	}

	return metrics
}