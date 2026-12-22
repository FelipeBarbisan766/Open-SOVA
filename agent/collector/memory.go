package collector

import (
	"bufio"
	"errors"
	"os"
	"strconv"
	"strings"
)

// MemoryStats holds memory values in KiB.
type MemoryStats struct {
	Total     uint64
	Available uint64
}

// Used returns the memory that is not available to new processes.
func (stats MemoryStats) Used() uint64 {
	return stats.Total - stats.Available
}

// UsagePercent returns the used memory as a percentage of the total.
func (stats MemoryStats) UsagePercent() float64 {
	return float64(stats.Used()) / float64(stats.Total) * 100
}

// ReadMemoryStats reads MemTotal and MemAvailable from /proc/meminfo.
func ReadMemoryStats() (MemoryStats, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemoryStats{}, err
	}
	defer file.Close()

	var stats MemoryStats
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 {
			continue
		}

		var target *uint64
		switch fields[0] {
		case "MemTotal:":
			target = &stats.Total
		case "MemAvailable:":
			target = &stats.Available
		default:
			continue
		}

		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			return MemoryStats{}, err
		}
		*target = value
	}

	if err := scanner.Err(); err != nil {
		return MemoryStats{}, err
	}
	if stats.Total == 0 {
		return MemoryStats{}, errors.New("MemTotal not found in /proc/meminfo")
	}

	return stats, nil
}
