package client

import (
	"context"
	"time"

	"sdk_learn/contracts/common"
	sdkerrors "sdk_learn/errors"
)

type OperationsClient struct {
	base *baseClient
}

func (o *OperationsClient) Get(ctx context.Context, operationID string) (*common.OperationStatus, error) {
	return o.base.opRepo.Get(ctx, operationID)
}

func (o *OperationsClient) Wait(ctx context.Context, operationID string) (*common.OperationStatus, error) {
	ticker := time.NewTicker(o.base.pollInterval)
	defer ticker.Stop()

	for {
		status, err := o.Get(ctx, operationID)
		if err == nil && common.IsTerminal(status.Status) {
			return status, nil
		}
		select {
		case <-ctx.Done():
			if ctx.Err() == context.DeadlineExceeded {
				return nil, sdkerrors.ErrTimeout
			}
			return nil, ctx.Err()
		case <-ticker.C:
		}
	}
}
