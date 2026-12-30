package logs

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// DeliverFunc must return nil only when the event is safely stored.
type DeliverFunc func(ctx context.Context, event LoginEvent) error

// Follower reads journald and remembers the last processed entry.
type Follower struct {
	CursorPath string
	RetryDelay time.Duration
	Deliver    DeliverFunc
}

type journalEntry struct {
	Cursor     string          `json:"__CURSOR"`
	Timestamp  string          `json:"__REALTIME_TIMESTAMP"` // microseconds since epoch
	Hostname   string          `json:"_HOSTNAME"`
	Identifier string          `json:"SYSLOG_IDENTIFIER"`
	Message    json.RawMessage `json:"MESSAGE"` // array instead of string if not UTF-8
}

// Run blocks until the context is cancelled or journalctl stops.
func (f Follower) Run(ctx context.Context) error {
	args, err := f.journalArgs()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	command := exec.CommandContext(ctx, "journalctl", args...)
	command.Stderr = os.Stderr

	output, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	if err := command.Start(); err != nil {
		return err
	}
	defer func() {
		cancel()
		_ = command.Wait()
	}()

	scanner := bufio.NewScanner(output)
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	for scanner.Scan() {
		if err := f.process(ctx, scanner.Bytes()); err != nil {
			return err
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	return errors.New("journalctl stopped unexpectedly")
}

func (f Follower) journalArgs() ([]string, error) {
	args := []string{"--follow", "--output=json", "--no-tail", "-t", "sshd", "-t", "sshd-session", "-t", "sudo"}

	cursor, err := os.ReadFile(f.CursorPath)
	if errors.Is(err, fs.ErrNotExist) {
		return append(args, "--since=24 hours ago"), nil
	}
	if err != nil {
		return nil, fmt.Errorf("read cursor: %w", err)
	}
	return append(args, "--after-cursor="+strings.TrimSpace(string(cursor))), nil
}

func (f Follower) process(ctx context.Context, line []byte) error {
	var entry journalEntry
	if err := json.Unmarshal(line, &entry); err != nil {
		return fmt.Errorf("decode journal entry: %w", err)
	}

	if event, isLogin := toLoginEvent(entry); isLogin {
		if err := f.deliverWithRetry(ctx, event); err != nil {
			return err
		}
	}

	// Saved only after delivery, so nothing is skipped after a crash.
	return os.WriteFile(f.CursorPath, []byte(entry.Cursor), 0o600)
}

func (f Follower) deliverWithRetry(ctx context.Context, event LoginEvent) error {
	for {
		err := f.Deliver(ctx, event)
		if err == nil {
			return nil
		}
		fmt.Fprintln(os.Stderr, "deliver login event:", err)

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(f.RetryDelay):
		}
	}
}

func toLoginEvent(entry journalEntry) (LoginEvent, bool) {
	var message string
	if json.Unmarshal(entry.Message, &message) != nil {
		return LoginEvent{}, false
	}

	event, isLogin := parseMessage(entry.Identifier, message)
	if !isLogin {
		return LoginEvent{}, false
	}

	microseconds, err := strconv.ParseInt(entry.Timestamp, 10, 64)
	if err != nil {
		return LoginEvent{}, false
	}

	event.EventID = entry.Cursor
	event.Hostname = entry.Hostname
	event.OccurredAtUtc = time.UnixMicro(microseconds).UTC()
	return event, true
}

// parseMessage picks the parser according to the program that wrote the entry.
func parseMessage(identifier, message string) (LoginEvent, bool) {
	switch identifier {
	case "sshd", "sshd-session":
		return ParseSSHMessage(message)
	case "sudo":
		return ParseSudoMessage(message)
	default:
		return LoginEvent{}, false
	}
}
