package bus

import "context"

type Metadata struct {
	CorrelationID string
	TraceID       string
	Headers       map[string]string
}

type Option interface{ apply(*Metadata) }

type optionFunc func(*Metadata)

func (f optionFunc) apply(m *Metadata) { f(m) }

func WithCorrelationID(id string) Option {
	return optionFunc(func(m *Metadata) { m.CorrelationID = id })
}

func WithTraceID(id string) Option {
	return optionFunc(func(m *Metadata) { m.TraceID = id })
}

type CommandResult struct {
	Payload []byte
}

type CommandHandler func(context.Context, map[string]string, Metadata) (any, error)

type EventHandler func(context.Context, map[string]string, Metadata) error

type CommandTransport interface {
	Request(ctx context.Context, subject string, payload []byte, headers map[string]string) ([]byte, error)
	HandleRequest(subject string, handler func(context.Context, []byte, map[string]string) ([]byte, error)) error
}

type EventTransport interface {
	Publish(ctx context.Context, subject string, payload []byte, headers map[string]string) error
	Subscribe(subject string, handler func(context.Context, []byte, map[string]string) error) error
}

type Bus interface {
	SendCommand(ctx context.Context, subject string, payload any, opts ...Option) (*CommandResult, error)
	PublishEvent(ctx context.Context, subject string, payload any, opts ...Option) error
	HandleCommand(subject string, handler CommandHandler, opts ...Option) error
	SubscribeEvent(subject string, handler EventHandler, opts ...Option) error
}
