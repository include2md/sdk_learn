package bus

import (
	"context"
	"encoding/json"
	"fmt"
)

type defaultBus struct {
	commands CommandTransport
	events   EventTransport
}

func New(commands CommandTransport, events EventTransport) *defaultBus {
	return &defaultBus{commands: commands, events: events}
}

func (b *defaultBus) SendCommand(ctx context.Context, subject string, payload any, opts ...Option) (*CommandResult, error) {
	meta := applyOptions(opts...)
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("marshal command: %w", err)
	}
	resp, err := b.commands.Request(ctx, subject, body, meta.Headers)
	if err != nil {
		return nil, err
	}
	return &CommandResult{Payload: resp}, nil
}

func (b *defaultBus) PublishEvent(ctx context.Context, subject string, payload any, opts ...Option) error {
	meta := applyOptions(opts...)
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}
	return b.events.Publish(ctx, subject, body, meta.Headers)
}

func (b *defaultBus) HandleCommand(subject string, handler CommandHandler, opts ...Option) error {
	return b.commands.HandleRequest(subject, func(ctx context.Context, payload []byte, headers map[string]string) ([]byte, error) {
		var req map[string]string
		if err := json.Unmarshal(payload, &req); err != nil {
			return nil, fmt.Errorf("unmarshal command payload: %w", err)
		}
		meta := applyOptions(opts...)
		meta.Headers = headers
		res, err := handler(ctx, req, meta)
		if err != nil {
			return nil, err
		}
		body, err := json.Marshal(res)
		if err != nil {
			return nil, fmt.Errorf("marshal command response: %w", err)
		}
		return body, nil
	})
}

func (b *defaultBus) SubscribeEvent(subject string, handler EventHandler, opts ...Option) error {
	return b.events.Subscribe(subject, func(ctx context.Context, payload []byte, headers map[string]string) error {
		var evt map[string]string
		if err := json.Unmarshal(payload, &evt); err != nil {
			return fmt.Errorf("unmarshal event payload: %w", err)
		}
		meta := applyOptions(opts...)
		meta.Headers = headers
		return handler(ctx, evt, meta)
	})
}

func applyOptions(opts ...Option) Metadata {
	m := Metadata{Headers: map[string]string{}}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&m)
		}
	}
	return m
}
