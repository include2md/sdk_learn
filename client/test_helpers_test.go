package client

import (
	"sdk_learn/internal/bus"
	"sdk_learn/internal/repository"
)

func newTestClient(b bus.Bus, op repository.OperationRepository, msg repository.MessageRepository) *Client {
	cfg := Config{WaitPollInterval: 5}
	if b == nil {
		b = &fakeBus{}
	}
	if op == nil {
		op = &fakeOperationRepo{}
	}
	if msg == nil {
		msg = &fakeMessageRepo{}
	}
	return newClientWithDeps(cfg, b, op, msg)
}
