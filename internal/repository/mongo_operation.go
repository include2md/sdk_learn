package repository

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"

	"sdk_learn/contracts/common"
	sdkerrors "sdk_learn/errors"
)

type MongoOperationRepository struct {
	client *mongo.Client
	col    *mongo.Collection
}

func NewOperationRepository(ctx context.Context, mongoURI, dbName string) (*MongoOperationRepository, func(context.Context), error) {
	client, err := mongo.Connect(options.Client().ApplyURI(mongoURI))
	if err != nil {
		return nil, nil, fmt.Errorf("connect mongo: %w", err)
	}
	cleanup := func(cleanCtx context.Context) {
		_ = client.Disconnect(cleanCtx)
	}
	repo := &MongoOperationRepository{client: client, col: client.Database(dbName).Collection("operations")}
	return repo, cleanup, nil
}

func (r *MongoOperationRepository) Upsert(ctx context.Context, status common.OperationStatus) error {
	if status.UpdatedAt.IsZero() {
		status.UpdatedAt = time.Now().UTC()
	}
	_, err := r.col.UpdateOne(
		ctx,
		bson.M{"_id": status.ID},
		bson.M{"$set": bson.M{
			"status":         status.Status,
			"correlation_id": status.CorrelationID,
			"started_at":     status.StartedAt,
			"updated_at":     status.UpdatedAt,
			"completed_at":   status.CompletedAt,
			"result":         status.Result,
			"error_code":     status.ErrorCode,
			"error_message":  status.ErrorMessage,
		}},
		options.UpdateOne().SetUpsert(true),
	)
	if err != nil {
		return fmt.Errorf("upsert operation: %w", err)
	}
	return nil
}

func (r *MongoOperationRepository) Get(ctx context.Context, operationID string) (*common.OperationStatus, error) {
	var doc struct {
		ID            string                `bson:"_id"`
		Status        common.OperationState `bson:"status"`
		CorrelationID string                `bson:"correlation_id"`
		StartedAt     time.Time             `bson:"started_at"`
		UpdatedAt     time.Time             `bson:"updated_at"`
		CompletedAt   *time.Time            `bson:"completed_at"`
		Result        map[string]any        `bson:"result"`
		ErrorCode     string                `bson:"error_code"`
		ErrorMessage  string                `bson:"error_message"`
	}
	err := r.col.FindOne(ctx, bson.M{"_id": operationID}).Decode(&doc)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, sdkerrors.ErrNotFound
		}
		return nil, fmt.Errorf("find operation: %w", err)
	}
	return &common.OperationStatus{
		ID:            doc.ID,
		Status:        doc.Status,
		CorrelationID: doc.CorrelationID,
		StartedAt:     doc.StartedAt,
		UpdatedAt:     doc.UpdatedAt,
		CompletedAt:   doc.CompletedAt,
		Result:        doc.Result,
		ErrorCode:     doc.ErrorCode,
		ErrorMessage:  doc.ErrorMessage,
	}, nil
}
