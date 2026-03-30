package common

import "time"

type Envelope[T any] struct {
	ID            string            `json:"id"`
	Type          string            `json:"type"`
	Kind          string            `json:"kind"`
	Source        string            `json:"source"`
	Subject       string            `json:"subject"`
	CorrelationID string            `json:"correlation_id,omitempty"`
	CausationID   string            `json:"causation_id,omitempty"`
	TraceID       string            `json:"trace_id,omitempty"`
	SchemaVersion string            `json:"schema_version"`
	OccurredAt    time.Time         `json:"occurred_at"`
	Headers       map[string]string `json:"headers,omitempty"`
	Data          T                 `json:"data"`
}
