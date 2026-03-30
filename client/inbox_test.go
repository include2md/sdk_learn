package client

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"sdk_learn/internal/bus"

	"sdk_learn/contracts/common"
	publicinbox "sdk_learn/contracts/public/inbox"
)

type fakeBus struct {
	resp []byte
}

func (f *fakeBus) SendCommand(ctx context.Context, subject string, payload any, opts ...bus.Option) (*bus.CommandResult, error) {
	return &bus.CommandResult{Payload: f.resp}, nil
}

func (f *fakeBus) PublishEvent(ctx context.Context, subject string, payload any, opts ...bus.Option) error {
	return nil
}

func (f *fakeBus) HandleCommand(subject string, handler bus.CommandHandler, opts ...bus.Option) error {
	return nil
}

func (f *fakeBus) SubscribeEvent(subject string, handler bus.EventHandler, opts ...bus.Option) error {
	return nil
}

func TestSendMessageAsync(t *testing.T) {
	accepted := common.AcceptedOperation{
		OperationID:   "op-1",
		Status:        common.OperationAccepted,
		CorrelationID: "corr-1",
		AcceptedAt:    time.Now().UTC(),
	}
	body, _ := json.Marshal(accepted)

	cli := newTestClient(&fakeBus{resp: body}, nil, nil)
	res, err := cli.Inbox.SendMessageAsync(context.Background(), publicinbox.SendMessageRequest{
		MessageID: "m-1",
		Sender:    "a@test.com",
		Recipient: "b@test.com",
		Subject:   "hello",
		Body:      "world",
	})
	if err != nil {
		t.Fatalf("send async: %v", err)
	}
	if res.OperationID != "op-1" {
		t.Fatalf("unexpected op id: %s", res.OperationID)
	}
}
