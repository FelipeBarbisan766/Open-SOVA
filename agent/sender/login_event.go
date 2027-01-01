package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"open-sova/agent/logs"

)

const (
	maxLoginEventAge    = 24 * time.Hour
	loginRequestTimeout = 5 * time.Second
)

type LoginEventSender struct {
	endpoint string
	client   *http.Client
}

func NewLoginEventSender(endpoint string) *LoginEventSender {
	return &LoginEventSender{
		endpoint: endpoint,
		client:   &http.Client{Timeout: loginRequestTimeout},
	}
}

// Send returns nil when the event no longer needs to be retried.
func (s *LoginEventSender) Send(ctx context.Context, event logs.LoginEvent) error {
	if time.Since(event.OccurredAtUtc) > maxLoginEventAge {
		return nil
	}

	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal login event: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, s.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := s.client.Do(request)
	if err != nil {
		return fmt.Errorf("post login event: %w", err)
	}
	defer response.Body.Close()

	// An invalid event would be retried forever and block the next ones.
	if response.StatusCode == http.StatusBadRequest {
		log.Printf("login event rejected by API, dropping: %s", event.EventID)
		return nil
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("unexpected status: %s", response.Status)
	}

	log.Printf("login event sent: %s user=%s success=%t", event.Service, event.Username, event.IsSuccess)

	return nil
}