package inbox

import "time"

type AcceptedEvent struct {
	OperationID string    `json:"operation_id"`
	MessageID   string    `json:"message_id"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type DeliveredEvent struct {
	OperationID string    `json:"operation_id"`
	MessageID   string    `json:"message_id"`
	OccurredAt  time.Time `json:"occurred_at"`
}

type FailedEvent struct {
	OperationID string    `json:"operation_id"`
	MessageID   string    `json:"message_id"`
	ErrorCode   string    `json:"error_code"`
	ErrorReason string    `json:"error_reason"`
	OccurredAt  time.Time `json:"occurred_at"`
}
