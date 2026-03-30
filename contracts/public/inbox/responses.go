package inbox

import "time"

type MessageStatus string

const (
	MessageQueued    MessageStatus = "queued"
	MessageDelivered MessageStatus = "delivered"
	MessageFailed    MessageStatus = "failed"
)

type Message struct {
	MessageID   string        `json:"message_id"`
	Status      MessageStatus `json:"status"`
	Sender      string        `json:"sender"`
	Recipient   string        `json:"recipient"`
	Subject     string        `json:"subject"`
	Body        string        `json:"body"`
	ErrorCode   string        `json:"error_code,omitempty"`
	ErrorReason string        `json:"error_reason,omitempty"`
	UpdatedAt   time.Time     `json:"updated_at"`
}
