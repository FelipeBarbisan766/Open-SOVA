// Package logs collects login events from journald.
package logs

import "time"

// LoginEvent is a single authentication attempt.
type LoginEvent struct {
	EventID       string    `json:"eventId"` // journald cursor: unique per log entry
	Hostname      string    `json:"hostname"`
	OccurredAtUtc time.Time `json:"occurredAtUtc"`
	Service       string    `json:"service"`
	Username      string    `json:"username"`
	TargetUser    string    `json:"targetUser"` // sudo only
	SourceIp      string    `json:"sourceIp"`
	SourcePort    int       `json:"sourcePort"`
	AuthMethod    string    `json:"authMethod"`
	IsSuccess     bool      `json:"isSuccess"`
}
