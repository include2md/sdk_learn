package bus

import (
	"context"
	"encoding/json"
	"testing"
)

type fakeCmdTransport struct {
	handler func(context.Context, []byte, map[string]string) ([]byte, error)
}

func (f *fakeCmdTransport) Request(ctx context.Context, subject string, payload []byte, headers map[string]string) ([]byte, error) {
	return f.handler(ctx, payload, headers)
}

func (f *fakeCmdTransport) HandleRequest(subject string, handler func(context.Context, []byte, map[string]string) ([]byte, error)) error {
	f.handler = handler
	return nil
}

type fakeEvtTransport struct {
	handler func(context.Context, []byte, map[string]string) error
}

func (f *fakeEvtTransport) Publish(ctx context.Context, subject string, payload []byte, headers map[string]string) error {
	if f.handler != nil {
		return f.handler(ctx, payload, headers)
	}
	return nil
}

func (f *fakeEvtTransport) Subscribe(subject string, handler func(context.Context, []byte, map[string]string) error) error {
	f.handler = handler
	return nil
}

func TestBusSendCommand(t *testing.T) {
	cmd := &fakeCmdTransport{}
	evt := &fakeEvtTransport{}
	b := New(cmd, evt)

	if err := b.HandleCommand("cmd.inbox.send", func(ctx context.Context, req map[string]string, meta Metadata) (any, error) {
		return map[string]string{"status": "ok", "id": req["id"]}, nil
	}); err != nil {
		t.Fatalf("handle command: %v", err)
	}

	res, err := b.SendCommand(context.Background(), "cmd.inbox.send", map[string]string{"id": "m-1"})
	if err != nil {
		t.Fatalf("send command: %v", err)
	}

	var out map[string]string
	if err := json.Unmarshal(res.Payload, &out); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if out["status"] != "ok" {
		t.Fatalf("unexpected response: %+v", out)
	}
}

func TestBusPublishAndSubscribeEvent(t *testing.T) {
	cmd := &fakeCmdTransport{}
	evt := &fakeEvtTransport{}
	b := New(cmd, evt)

	seen := false
	if err := b.SubscribeEvent("evt.inbox.accepted", func(ctx context.Context, event map[string]string, meta Metadata) error {
		if event["status"] == "accepted" {
			seen = true
		}
		return nil
	}); err != nil {
		t.Fatalf("subscribe event: %v", err)
	}

	if err := b.PublishEvent(context.Background(), "evt.inbox.accepted", map[string]string{"status": "accepted"}); err != nil {
		t.Fatalf("publish event: %v", err)
	}

	if !seen {
		t.Fatalf("expected event handler to run")
	}
}
