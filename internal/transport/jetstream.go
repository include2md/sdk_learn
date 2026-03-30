package transport

import (
	"context"
	"errors"

	"github.com/nats-io/nats.go"
)

type JetStream struct {
	conn *nats.Conn
	js   nats.JetStreamContext
}

func NewJetStream(conn *nats.Conn) (*JetStream, error) {
	js, err := conn.JetStream()
	if err != nil {
		return nil, err
	}
	return &JetStream{conn: conn, js: js}, nil
}

func (j *JetStream) EnsureStream(stream string, subjects []string) error {
	if _, err := j.js.StreamInfo(stream); err == nil {
		return nil
	}
	_, err := j.js.AddStream(&nats.StreamConfig{Name: stream, Subjects: subjects})
	return err
}

func (j *JetStream) Publish(ctx context.Context, subject string, payload []byte, headers map[string]string) error {
	msg := nats.NewMsg(subject)
	msg.Data = payload
	for k, v := range headers {
		msg.Header.Set(k, v)
	}
	_, err := j.js.PublishMsg(msg)
	return err
}

func (j *JetStream) Subscribe(subject string, handler func(context.Context, []byte, map[string]string) error) error {
	_, err := j.js.Subscribe(subject, func(msg *nats.Msg) {
		headers := map[string]string{}
		for k := range msg.Header {
			headers[k] = msg.Header.Get(k)
		}
		if hErr := handler(context.Background(), msg.Data, headers); hErr == nil {
			_ = msg.Ack()
		} else {
			_ = msg.Nak()
		}
	}, nats.ManualAck())
	if errors.Is(err, nats.ErrJetStreamNotEnabled) {
		return err
	}
	return err
}
