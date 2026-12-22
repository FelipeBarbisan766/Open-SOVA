// Package collector reads server metrics from the Linux /proc filesystem.
package collector

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

// CPUTimes holds the accumulated CPU time since boot.
type CPUTimes struct {
	Total uint64
	Idle  uint64
}

// ReadCPUTimes reads the aggregated "cpu" line from /proc/stat.
func ReadCPUTimes() (CPUTimes, error) {
	content, err := os.ReadFile("/proc/stat")
	if err != nil {
		return CPUTimes{}, err
	}

	firstLine, _, _ := strings.Cut(string(content), "\n")
	fields := strings.Fields(firstLine)
	if len(fields) < 9 || fields[0] != "cpu" {
		return CPUTimes{}, errors.New("unexpected /proc/stat format")
	}

	var times CPUTimes
	// Columns: user nice system idle iowait irq softirq steal.
	// Guest columns are skipped: they are already included in user and nice.
	for index, field := range fields[1:9] {
		value, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return CPUTimes{}, err
		}

		times.Total += value
		if index == 3 || index == 4 { // idle and iowait
			times.Idle += value
		}
	}

	return times, nil
}

// CPUUsagePercent compares two readings and returns the busy percentage.
func CPUUsagePercent(previous, current CPUTimes) float64 {
	totalDelta := float64(current.Total) - float64(previous.Total)
	idleDelta := float64(current.Idle) - float64(previous.Idle)
	if totalDelta <= 0 {
		return 0
	}

	// iowait can decrease on some kernels, so the result is clamped.
	return min(max((totalDelta-idleDelta)/totalDelta*100, 0), 100)
}
