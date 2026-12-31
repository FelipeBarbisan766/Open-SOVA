package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

)

const (
	maxQueueSize   = 10000
	maxEventAge    = 24 * time.Hour
	requestTimeout = 5 * time.Second
)

type queuedEvent[T any] struct {
	payload  T
	queuedAt time.Time
}

type EventQueue[T any] struct {
	endpoint string
	client   *http.Client
	pending  []queuedEvent[T]
}

func NewEventQueue[T any](endpoint string) *EventQueue[T] {
	return &EventQueue[T]{
		endpoint: endpoint,
		client:   &http.Client{Timeout: requestTimeout},
	}
}

// Run is the only goroutine that touches the queue, so no mutex is needed.
func (q *EventQueue[T]) Run(ctx context.Context, events <-chan T, retryInterval time.Duration) {
	ticker := time.NewTicker(retryInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case event, isOpen := <-events:
			if !isOpen {
				return
			}
			q.enqueue(event)
		case <-ticker.C:
		}

		q.flush(ctx)
	}
}

func (q *EventQueue[T]) enqueue(event T) {
	if len(q.pending) >= maxQueueSize {
		q.pending = q.pending[1:]
	}
	q.pending = append(q.pending, queuedEvent[T]{payload: event, queuedAt: time.Now()})
}

func (q *EventQueue[T]) flush(ctx context.Context) {
	for len(q.pending) > 0 {
		oldest := q.pending[0]

		if time.Since(oldest.queuedAt) <= maxEventAge {
			if err := q.send(ctx, oldest.payload); err != nil {
				log.Printf("send event failed (%d pending): %v", len(q.pending), err)
				return
			}
		}

		q.pending = q.pending[1:]
	}
}

func (q *EventQueue[T]) send(ctx context.Context, event T) error {
	body, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, q.endpoint, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}
	request.Header.Set("Content-Type", "application/json")

	response, err := q.client.Do(request)
	if err != nil {
		return fmt.Errorf("post event: %w", err)
	}
	defer response.Body.Close()

	// An invalid event would never be accepted and would block the queue.
	if response.StatusCode == http.StatusBadRequest {
		log.Printf("event rejected by API, dropping: %s", body)
		return nil
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		return fmt.Errorf("unexpected status: %s", response.Status)
	}
	return nil
}