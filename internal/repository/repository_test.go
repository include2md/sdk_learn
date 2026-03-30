package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"sdk_learn/contracts/common"
)

func TestOperationRepositoryUpsertAndGet(t *testing.T) {
	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		t.Skip("MONGO_URI not set; run docker compose and set MONGO_URI")
	}

	ctx := context.Background()
	dbName := "sdk_learn_test"
	repo, cleanup, err := NewOperationRepository(ctx, mongoURI, dbName)
	if err != nil {
		t.Fatalf("new operation repo: %v", err)
	}
	defer cleanup(ctx)

	now := time.Now().UTC().Truncate(time.Millisecond)
	state := common.OperationStatus{
		ID:            "op-1",
		Status:        common.OperationAccepted,
		CorrelationID: "corr-1",
		StartedAt:     now,
		UpdatedAt:     now,
	}
	if err := repo.Upsert(ctx, state); err != nil {
		t.Fatalf("upsert: %v", err)
	}

	got, err := repo.Get(ctx, "op-1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.ID != state.ID || got.Status != state.Status {
		t.Fatalf("unexpected operation: %+v", got)
	}
}
