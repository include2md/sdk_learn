package common

import "time"

type OperationState string

const (
	OperationAccepted  OperationState = "accepted"
	OperationRunning   OperationState = "running"
	OperationCompleted OperationState = "completed"
	OperationFailed    OperationState = "failed"
)

func IsTerminal(state OperationState) bool {
	return state == OperationCompleted || state == OperationFailed
}

type AcceptedOperation struct {
	OperationID   string         `json:"operation_id"`
	Status        OperationState `json:"status"`
	CorrelationID string         `json:"correlation_id"`
	AcceptedAt    time.Time      `json:"accepted_at"`
}

type OperationStatus struct {
	ID            string         `json:"id"`
	Status        OperationState `json:"status"`
	CorrelationID string         `json:"correlation_id"`
	StartedAt     time.Time      `json:"started_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	CompletedAt   *time.Time     `json:"completed_at,omitempty"`
	Result        map[string]any `json:"result,omitempty"`
	ErrorCode     string         `json:"error_code,omitempty"`
	ErrorMessage  string         `json:"error_message,omitempty"`
}
