package client

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"

	sdkerrors "sdk_learn/errors"
	"sdk_learn/internal/bus"
	"sdk_learn/internal/repository"
	"sdk_learn/internal/transport"
)

type Config struct {
	NATSURL          string
	MongoURI         string
	MongoDatabase    string
	RequestTimeout   time.Duration
	WaitPollInterval time.Duration
}

type Client struct {
	Inbox      *InboxClient
	Operations *OperationsClient

	natsConn *nats.Conn
	cleanups []func()
}

func New(cfg Config) (*Client, error) {
	if cfg.NATSURL == "" || cfg.MongoURI == "" || cfg.MongoDatabase == "" {
		return nil, sdkerrors.ErrInvalidConfig
	}
	if cfg.RequestTimeout <= 0 {
		cfg.RequestTimeout = 5 * time.Second
	}
	if cfg.WaitPollInterval <= 0 {
		cfg.WaitPollInterval = 100 * time.Millisecond
	}

	nc, err := nats.Connect(cfg.NATSURL)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}
	core := transport.NewNATSCore(nc, cfg.RequestTimeout)
	js, err := transport.NewJetStream(nc)
	if err != nil {
		nc.Close()
		return nil, fmt.Errorf("create jetstream: %w", err)
	}
	if err := js.EnsureStream("INBOX_EVENTS", []string{"evt.inbox.*"}); err != nil {
		nc.Close()
		return nil, fmt.Errorf("ensure stream: %w", err)
	}

	b := bus.New(core, js)
	baseCtx := context.Background()
	opRepo, opCleanup, err := repository.NewOperationRepository(baseCtx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		nc.Close()
		return nil, err
	}
	msgRepo, msgCleanup, err := repository.NewMessageRepository(baseCtx, cfg.MongoURI, cfg.MongoDatabase)
	if err != nil {
		opCleanup(baseCtx)
		nc.Close()
		return nil, err
	}

	c := newClientWithDeps(cfg, b, opRepo, msgRepo)
	c.natsConn = nc
	c.cleanups = append(c.cleanups,
		func() { opCleanup(context.Background()) },
		func() { msgCleanup(context.Background()) },
	)
	return c, nil
}

func newClientWithDeps(cfg Config, b bus.Bus, opRepo repository.OperationRepository, msgRepo repository.MessageRepository) *Client {
	base := &baseClient{
		cfg:          cfg,
		bus:          b,
		opRepo:       opRepo,
		msgRepo:      msgRepo,
		pollInterval: cfg.WaitPollInterval,
	}
	if base.pollInterval <= 0 {
		base.pollInterval = 100 * time.Millisecond
	}
	c := &Client{}
	c.Inbox = &InboxClient{base: base}
	c.Operations = &OperationsClient{base: base}
	return c
}

func (c *Client) Close() {
	for _, cleanup := range c.cleanups {
		cleanup()
	}
	if c.natsConn != nil {
		c.natsConn.Close()
	}
}

type baseClient struct {
	cfg          Config
	bus          bus.Bus
	opRepo       repository.OperationRepository
	msgRepo      repository.MessageRepository
	pollInterval time.Duration
}
