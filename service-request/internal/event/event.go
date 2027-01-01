// Package event defines what this service publishes on Kafka.
package event

import (
	"encoding/json"
	"time"
)

// Topic is keyed by request id, so the events of one request stay in order.
const Topic = "sr.request.events.v1"

type Event struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	OccurredAt time.Time `json:"occurred_at"`
	RequestID  string    `json:"request_id"`
	Code       string    `json:"code"`
	Title      string    `json:"title"`
	Status     string    `json:"status"`
	// ActorID is empty when the service itself acted.
	ActorID string `json:"actor_id"`
	// Recipients are the users to notify.
	Recipients []string `json:"recipients"`
	Comment    string   `json:"comment"`
}

func (e Event) Encode() (json.RawMessage, error) {
	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now()
	}
	return json.Marshal(e)
}
