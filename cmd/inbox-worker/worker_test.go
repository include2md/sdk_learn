package main

import (
	"context"
	"testing"

	"sdk_learn/contracts/common"
	publicinbox "sdk_learn/contracts/public/inbox"
	"sdk_learn/internal/bus"
)

type opRepoFake struct {
	last common.OperationStatus
}

func (f *opRepoFake) Upsert(ctx context.Context, status common.OperationStatus) error {
	f.last = status
	return nil
}

func (f *opRepoFake) Get(ctx context.Context, operationID string) (*common.OperationStatus, error) {
	res := f.last
	return &res, nil
}

type msgRepoFake struct {
	last publicinbox.Message
}

func (f *msgRepoFake) Upsert(ctx context.Context, msg publicinbox.Message) error {
	f.last = msg
	return nil
}

func (f *msgRepoFake) Get(ctx context.Context, messageID string) (*publicinbox.Message, error) {
	res := f.last
	return &res, nil
}

type publishFake struct {
	subjects []string
}

func (p *publishFake) PublishEvent(ctx context.Context, subject string, payload any, opts ...bus.Option) error {
	p.subjects = append(p.subjects, subject)
	return nil
}

func TestHandleSendCommand(t *testing.T) {
	op := &opRepoFake{}
	msg := &msgRepoFake{}
	pub := &publishFake{}
	w := NewWorker(op, msg, pub)

	resp, err := w.HandleSendCommand(context.Background(), map[string]string{
		"operation_id": "op-1",
		"message_id":   "m-1",
		"sender":       "a@test.com",
		"recipient":    "b@test.com",
		"subject":      "hello",
		"body":         "world",
	}, bus.Metadata{})
	if err != nil {
		t.Fatalf("handle send: %v", err)
	}

	accepted := resp.(common.AcceptedOperation)
	if accepted.OperationID != "op-1" {
		t.Fatalf("unexpected op id: %s", accepted.OperationID)
	}
	if msg.last.Status != publicinbox.MessageDelivered {
		t.Fatalf("expected delivered status, got %s", msg.last.Status)
	}
	if op.last.Status != common.OperationCompleted {
		t.Fatalf("expected completed operation, got %s", op.last.Status)
	}
	if len(pub.subjects) < 2 {
		t.Fatalf("expected events to be published")
	}
}
