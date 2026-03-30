package client

import (
	"context"

	publicinbox "sdk_learn/contracts/public/inbox"
)

type fakeMessageRepo struct {
	msg publicinbox.Message
}

func (f *fakeMessageRepo) Upsert(ctx context.Context, msg publicinbox.Message) error {
	f.msg = msg
	return nil
}

func (f *fakeMessageRepo) Get(ctx context.Context, messageID string) (*publicinbox.Message, error) {
	res := f.msg
	if res.MessageID == "" {
		res.MessageID = messageID
	}
	return &res, nil
}
