package client

import (
	"context"
	"testing"
	"time"

	"sdk_learn/contracts/common"
)

type fakeOperationRepo struct {
	status common.OperationStatus
}

func (f *fakeOperationRepo) Upsert(ctx context.Context, status common.OperationStatus) error {
	f.status = status
	return nil
}

func (f *fakeOperationRepo) Get(ctx context.Context, operationID string) (*common.OperationStatus, error) {
	res := f.status
	return &res, nil
}

func TestOperationsWait(t *testing.T) {
	repo := &fakeOperationRepo{status: common.OperationStatus{ID: "op-1", Status: common.OperationCompleted, UpdatedAt: time.Now().UTC()}}
	cli := newTestClient(nil, repo, nil)

	res, err := cli.Operations.Wait(context.Background(), "op-1")
	if err != nil {
		t.Fatalf("wait: %v", err)
	}
	if res.Status != common.OperationCompleted {
		t.Fatalf("unexpected status: %s", res.Status)
	}
}
