package events

import "time"

type ClickEvent struct {
	EventID    string    `json:"event_id"`
	LinkID     uint      `json:"link_id"`
	Code       string    `json:"code"`
	OwnerID    uint      `json:"owner_id"`
	OccurredAt time.Time `json:"occurred_at"`
	RequestID  string    `json:"request_id"`
	IPHash     string    `json:"ip_hash"`
	UserAgent  string    `json:"user_agent"`
	Referer    string    `json:"referer"`
}

type Publisher interface {
	Enqueue(event ClickEvent) bool
}

type NoopPublisher struct{}

func NewNoopPublisher() NoopPublisher {
	return NoopPublisher{}
}

func (NoopPublisher) Enqueue(ClickEvent) bool {
	return true
}
