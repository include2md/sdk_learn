package client

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"sdk_learn/contracts/common"
	publicinbox "sdk_learn/contracts/public/inbox"
	"sdk_learn/internal/subject"
)

type InboxClient struct {
	base *baseClient
}

func (i *InboxClient) SendMessageAsync(ctx context.Context, req publicinbox.SendMessageRequest) (*common.AcceptedOperation, error) {
	if req.MessageID == "" {
		req.MessageID = uuid.NewString()
	}
	operationID := uuid.NewString()
	corrID := uuid.NewString()

	cmd := map[string]string{
		"operation_id": operationID,
		"message_id":   req.MessageID,
		"sender":       req.Sender,
		"recipient":    req.Recipient,
		"subject":      req.Subject,
		"body":         req.Body,
	}

	res, err := i.base.bus.SendCommand(ctx, subject.CmdInboxSend, cmd)
	if err != nil {
		return nil, err
	}

	var accepted common.AcceptedOperation
	if err := json.Unmarshal(res.Payload, &accepted); err != nil {
		return nil, fmt.Errorf("decode accepted response: %w", err)
	}
	if accepted.OperationID == "" {
		accepted.OperationID = operationID
	}
	if accepted.Status == "" {
		accepted.Status = common.OperationAccepted
	}
	if accepted.CorrelationID == "" {
		accepted.CorrelationID = corrID
	}
	if accepted.AcceptedAt.IsZero() {
		accepted.AcceptedAt = time.Now().UTC()
	}
	return &accepted, nil
}

func (i *InboxClient) GetMessage(ctx context.Context, req publicinbox.GetMessageRequest) (*publicinbox.Message, error) {
	return i.base.msgRepo.Get(ctx, req.MessageID)
}
