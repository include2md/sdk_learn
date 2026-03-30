package main

import (
	"context"
	"time"

	"sdk_learn/contracts/common"
	publicinbox "sdk_learn/contracts/public/inbox"
	"sdk_learn/internal/bus"
	"sdk_learn/internal/repository"
	"sdk_learn/internal/subject"
)

type eventPublisher interface {
	PublishEvent(ctx context.Context, subject string, payload any, opts ...bus.Option) error
}

type Worker struct {
	opRepo  repository.OperationRepository
	msgRepo repository.MessageRepository
	pub     eventPublisher
}

func NewWorker(opRepo repository.OperationRepository, msgRepo repository.MessageRepository, pub eventPublisher) *Worker {
	return &Worker{opRepo: opRepo, msgRepo: msgRepo, pub: pub}
}

func (w *Worker) HandleSendCommand(ctx context.Context, req map[string]string, _ bus.Metadata) (any, error) {
	now := time.Now().UTC()
	opID := req["operation_id"]
	msgID := req["message_id"]

	if err := w.opRepo.Upsert(ctx, common.OperationStatus{
		ID:            opID,
		Status:        common.OperationAccepted,
		CorrelationID: opID,
		StartedAt:     now,
		UpdatedAt:     now,
	}); err != nil {
		return nil, err
	}

	if err := w.msgRepo.Upsert(ctx, publicinbox.Message{
		MessageID: msgID,
		Status:    publicinbox.MessageQueued,
		Sender:    req["sender"],
		Recipient: req["recipient"],
		Subject:   req["subject"],
		Body:      req["body"],
		UpdatedAt: now,
	}); err != nil {
		return nil, err
	}

	_ = w.pub.PublishEvent(ctx, subject.EvtInboxAccepted, map[string]string{
		"operation_id": opID,
		"message_id":   msgID,
	})

	completedAt := time.Now().UTC()
	if err := w.msgRepo.Upsert(ctx, publicinbox.Message{
		MessageID: msgID,
		Status:    publicinbox.MessageDelivered,
		Sender:    req["sender"],
		Recipient: req["recipient"],
		Subject:   req["subject"],
		Body:      req["body"],
		UpdatedAt: completedAt,
	}); err != nil {
		return nil, err
	}

	if err := w.opRepo.Upsert(ctx, common.OperationStatus{
		ID:            opID,
		Status:        common.OperationCompleted,
		CorrelationID: opID,
		StartedAt:     now,
		UpdatedAt:     completedAt,
		CompletedAt:   &completedAt,
	}); err != nil {
		return nil, err
	}

	_ = w.pub.PublishEvent(ctx, subject.EvtInboxDelivered, map[string]string{
		"operation_id": opID,
		"message_id":   msgID,
	})

	return common.AcceptedOperation{
		OperationID:   opID,
		Status:        common.OperationAccepted,
		CorrelationID: opID,
		AcceptedAt:    now,
	}, nil
}
