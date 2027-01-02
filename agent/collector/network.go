package collector

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	networkStatsPath = "/proc/net/dev"

	// Column positions after the "interface:" prefix.
	receivedBytesColumn = 0
	sentBytesColumn     = 8
	minimumColumns      = 16
)

var virtualInterfacePrefixes = []string{"veth", "docker", "br-", "virbr"}

// NetworkCounters holds the totals accumulated since the interface was created.
type NetworkCounters struct {
	BytesReceived uint64
	BytesSent     uint64
}

type NetworkRate struct {
	InterfaceName          string
	ReceivedBytesPerSecond float64
	SentBytesPerSecond     float64
}

// NetworkCollector keeps the previous reading, needed to calculate rates.
type NetworkCollector struct {
	previousCounters map[string]NetworkCounters
	previousReadAt   time.Time
}

func NewNetworkCollector() *NetworkCollector {
	return &NetworkCollector{}
}

// Collect returns an empty list on the first call, which only sets the baseline.
func (c *NetworkCollector) Collect() ([]NetworkRate, error) {
	file, err := os.Open(networkStatsPath)
	if err != nil {
		return nil, fmt.Errorf("open network stats: %w", err)
	}
	defer file.Close()

	currentCounters, err := parseNetworkStats(file)
	if err != nil {
		return nil, err
	}

	readAt := time.Now()
	rates := calculateNetworkRates(c.previousCounters, currentCounters, readAt.Sub(c.previousReadAt))

	c.previousCounters = currentCounters
	c.previousReadAt = readAt

	return rates, nil
}

func parseNetworkStats(reader io.Reader) (map[string]NetworkCounters, error) {
	counters := make(map[string]NetworkCounters)
	scanner := bufio.NewScanner(reader)

	for scanner.Scan() {
		name, values, found := strings.Cut(scanner.Text(), ":")
		if !found {
			continue // header line
		}

		name = strings.TrimSpace(name)
		if isIgnoredInterface(name) {
			continue
		}

		columns := strings.Fields(values)
		if len(columns) < minimumColumns {
			return nil, fmt.Errorf("interface %s: unexpected format", name)
		}

		bytesReceived, err := strconv.ParseUint(columns[receivedBytesColumn], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("interface %s: received bytes: %w", name, err)
		}

		bytesSent, err := strconv.ParseUint(columns[sentBytesColumn], 10, 64)
		if err != nil {
			return nil, fmt.Errorf("interface %s: sent bytes: %w", name, err)
		}

		counters[name] = NetworkCounters{BytesReceived: bytesReceived, BytesSent: bytesSent}
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read network stats: %w", err)
	}

	return counters, nil
}

func isIgnoredInterface(name string) bool {
	if name == "lo" {
		return true
	}

	for _, prefix := range virtualInterfacePrefixes {
		if strings.HasPrefix(name, prefix) {
			return true
		}
	}

	return false
}

func calculateNetworkRates(previous, current map[string]NetworkCounters, elapsed time.Duration) []NetworkRate {
	rates := []NetworkRate{}
	seconds := elapsed.Seconds()
	if seconds <= 0 {
		return rates
	}

	for name, now := range current {
		before, exists := previous[name]
		counterWasReset := now.BytesReceived < before.BytesReceived || now.BytesSent < before.BytesSent
		if !exists || counterWasReset {
			continue
		}

		rates = append(rates, NetworkRate{
			InterfaceName:          name,
			ReceivedBytesPerSecond: float64(now.BytesReceived-before.BytesReceived) / seconds,
			SentBytesPerSecond:     float64(now.BytesSent-before.BytesSent) / seconds,
		})
	}

	// Map iteration order is random in Go; sorting keeps the output stable.
	sort.Slice(rates, func(i, j int) bool { return rates[i].InterfaceName < rates[j].InterfaceName })

	return rates
}
