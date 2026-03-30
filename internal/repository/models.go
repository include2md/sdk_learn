package repository

import (
	"context"

	"sdk_learn/contracts/common"
	publicinbox "sdk_learn/contracts/public/inbox"
)

type OperationRepository interface {
	Upsert(ctx context.Context, status common.OperationStatus) error
	Get(ctx context.Context, operationID string) (*common.OperationStatus, error)
}

type MessageRepository interface {
	Upsert(ctx context.Context, msg publicinbox.Message) error
	Get(ctx context.Context, messageID string) (*publicinbox.Message, error)
}
