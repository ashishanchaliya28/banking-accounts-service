package repository

import (
	"context"
	"time"

	"github.com/banking-superapp/accounts-service/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type TransactionRepo interface {
	FindByAccountID(ctx context.Context, accountID bson.ObjectID, page, limit int64) ([]model.Transaction, int64, error)
	Create(ctx context.Context, t *model.Transaction) error
}

type transactionRepo struct {
	col *mongo.Collection
}

func NewTransactionRepo(db *mongo.Database) TransactionRepo {
	return &transactionRepo{col: db.Collection("transactions")}
}

func (r *transactionRepo) FindByAccountID(ctx context.Context, accountID bson.ObjectID, page, limit int64) ([]model.Transaction, int64, error) {
	filter := bson.M{"account_id": accountID}
	total, err := r.col.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	opts := options.Find().
		SetSort(bson.D{{Key: "transaction_date", Value: -1}}).
		SetSkip((page - 1) * limit).
		SetLimit(limit)

	cursor, err := r.col.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var txns []model.Transaction
	if err := cursor.All(ctx, &txns); err != nil {
		return nil, 0, err
	}
	return txns, total, nil
}

func (r *transactionRepo) Create(ctx context.Context, t *model.Transaction) error {
	t.CreatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, t)
	return err
}
