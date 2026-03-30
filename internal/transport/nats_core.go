package transport

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

type NATSCore struct {
	conn    *nats.Conn
	timeout time.Duration
}

func NewNATSCore(conn *nats.Conn, timeout time.Duration) *NATSCore {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	return &NATSCore{conn: conn, timeout: timeout}
}

func (n *NATSCore) Request(ctx context.Context, subject string, payload []byte, headers map[string]string) ([]byte, error) {
	msg := nats.NewMsg(subject)
	msg.Data = payload
	for k, v := range headers {
		msg.Header.Set(k, v)
	}
	reply, err := n.conn.RequestMsgWithContext(ctx, msg)
	if err != nil {
		return nil, err
	}
	return reply.Data, nil
}

func (n *NATSCore) HandleRequest(subject string, handler func(context.Context, []byte, map[string]string) ([]byte, error)) error {
	_, err := n.conn.QueueSubscribe(subject, "sdk_learn_workers", func(msg *nats.Msg) {
		headers := map[string]string{}
		for k := range msg.Header {
			headers[k] = msg.Header.Get(k)
		}
		resp, hErr := handler(context.Background(), msg.Data, headers)
		if hErr != nil {
			resp = []byte(fmt.Sprintf(`{"error":%q}`, hErr.Error()))
		}
		if msg.Reply != "" {
			_ = n.conn.Publish(msg.Reply, resp)
		}
	})
	if err != nil {
		return err
	}
	return n.conn.Flush()
}
