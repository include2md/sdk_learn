package errors

import "errors"

var (
	ErrInvalidConfig = errors.New("invalid_config")
	ErrTimeout       = errors.New("timeout")
	ErrNotFound      = errors.New("not_found")
	ErrFailed        = errors.New("operation_failed")
)

type SDKError struct {
	Code        string
	Message     string
	Retryable   bool
	OperationID string
}

func (e *SDKError) Error() string {
	if e == nil {
		return ""
	}
	if e.Message != "" {
		return e.Message
	}
	return e.Code
}
