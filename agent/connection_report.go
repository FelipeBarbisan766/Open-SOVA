package main

import (
	"fmt"
	"log"
	"os/user"
	"sort"
	"strconv"
	"strings"

	"open-sova/agent/collector"
)

// connectionReporter prints only when ports or incoming connections change.
type connectionReporter struct {
	previousExposure string
}

func (r *connectionReporter) Report() {
	snapshot, err := collector.CollectConnections()
	if err != nil {
		log.Printf("collect connections: %v", err)
		return
	}

	// Outgoing connections change all the time, so they do not trigger a new report.
	exposure := formatListeningPorts(snapshot.ListeningPorts) + formatIncoming(snapshot.Connections)
	if exposure == r.previousExposure {
		return
	}

	fmt.Printf("%sOutgoing: %d\n", exposure, countOutgoing(snapshot.Connections))
	r.previousExposure = exposure
}

func formatListeningPorts(ports []collector.ListeningPort) string {
	var report strings.Builder
	report.WriteString("Listening:\n")

	for _, port := range ports {
		fmt.Fprintf(&report, "  %-22s user: %-16s probable: %s\n",
			port.Address,
			userName(port.UserID),
			collector.ProbableService(port.Address.Port()))
	}

	return report.String()
}

func formatIncoming(connections []collector.Connection) string {
	unique := make(map[string]bool)
	for _, connection := range connections {
		if connection.IsIncoming {
			unique[fmt.Sprintf("  %s -> port %d\n", connection.RemoteAddress, connection.LocalPort)] = true
		}
	}

	lines := make([]string, 0, len(unique))
	for line := range unique {
		lines = append(lines, line)
	}
	sort.Strings(lines)

	return "Incoming:\n" + strings.Join(lines, "")
}

func countOutgoing(connections []collector.Connection) int {
	count := 0
	for _, connection := range connections {
		if !connection.IsIncoming {
			count++
		}
	}
	return count
}

// userName falls back to the numeric id when the user is not in /etc/passwd.
func userName(userID uint32) string {
	id := strconv.FormatUint(uint64(userID), 10)

	account, err := user.LookupId(id)
	if err != nil {
		return id
	}
	return account.Username
}