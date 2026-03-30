package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	publicinbox "sdk_learn/contracts/public/inbox"
	sdkerrors "sdk_learn/errors"
)

type MongoMessageRepository struct {
	client *mongo.Client
	col    *mongo.Collection
}

func NewMessageRepository(ctx context.Context, mongoURI, dbName string) (*MongoMessageRepository, func(context.Context), error) {
	client, err := mongo.Connect(options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, nil, fmt.Errorf("connect mongo: %w", err)
	}
	cleanup := func(cleanCtx context.Context) {
		_ = client.Disconnect(cleanCtx)
	}
	repo := &MongoMessageRepository{client: client, col: client.Database(dbName).Collection("messages")}
	return repo, cleanup, nil
}

func (r *MongoMessageRepository) Upsert(ctx context.Context, msg publicinbox.Message) error {
	if msg.UpdatedAt.IsZero() {
		msg.UpdatedAt = time.Now().UTC()
	}
	_, err := r.col.UpdateOne(
		ctx,
		bson.M{"_id": msg.MessageID},
		bson.M{"$set": bson.M{
			"status":       msg.Status,
			"sender":       msg.Sender,
			"recipient":    msg.Recipient,
			"subject":      msg.Subject,
			"body":         msg.Body,
			"error_code":   msg.ErrorCode,
			"error_reason": msg.ErrorReason,
			"updated_at":   msg.UpdatedAt,
		}},
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		return fmt.Errorf("upsert message: %w", err)
	}
	return nil
}

func (r *MongoMessageRepository) Get(ctx context.Context, messageID string) (*publicinbox.Message, error) {
	var doc struct {
		ID          string                    `bson:"_id"`
		Status      publicinbox.MessageStatus `bson:"status"`
		Sender      string                    `bson:"sender"`
		Recipient   string                    `bson:"recipient"`
		Subject     string                    `bson:"subject"`
		Body        string                    `bson:"body"`
		ErrorCode   string                    `bson:"error_code"`
		ErrorReason string                    `bson:"error_reason"`
		UpdatedAt   time.Time                 `bson:"updated_at"`
	}
	err := r.col.FindOne(ctx, bson.M{"_id": messageID}).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, sdkerrors.ErrNotFound
		}
		return nil, fmt.Errorf("find message: %w", err)
	}
	return &publicinbox.Message{
		MessageID:   doc.ID,
		Status:      doc.Status,
		Sender:      doc.Sender,
		Recipient:   doc.Recipient,
		Subject:     doc.Subject,
		Body:        doc.Body,
		ErrorCode:   doc.ErrorCode,
		ErrorReason: doc.ErrorReason,
		UpdatedAt:   doc.UpdatedAt,
	}, nil
}
