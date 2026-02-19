package repository

import (
	"context"
	"time"

	"github.com/banking-superapp/accounts-service/model"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type AccountRepo interface {
	FindByUserID(ctx context.Context, userID bson.ObjectID) ([]model.Account, error)
	FindByID(ctx context.Context, id bson.ObjectID) (*model.Account, error)
	FindByAccountNumber(ctx context.Context, accountNumber string) (*model.Account, error)
	Create(ctx context.Context, a *model.Account) error
	UpdateMask(ctx context.Context, id bson.ObjectID, masked bool) error
}

type accountRepo struct {
	col *mongo.Collection
}

func NewAccountRepo(db *mongo.Database) AccountRepo {
	return &accountRepo{col: db.Collection("accounts")}
}

func (r *accountRepo) FindByUserID(ctx context.Context, userID bson.ObjectID) ([]model.Account, error) {
	filter := bson.M{"user_id": userID, "status": bson.M{"$ne": "closed"}}
	cursor, err := r.col.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)
	var accounts []model.Account
	if err := cursor.All(ctx, &accounts); err != nil {
		return nil, err
	}
	return accounts, nil
}

func (r *accountRepo) FindByID(ctx context.Context, id bson.ObjectID) (*model.Account, error) {
	var a model.Account
	err := r.col.FindOne(ctx, bson.M{"_id": id}).Decode(&a)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *accountRepo) FindByAccountNumber(ctx context.Context, accountNumber string) (*model.Account, error) {
	var a model.Account
	err := r.col.FindOne(ctx, bson.M{"account_number": accountNumber}).Decode(&a)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *accountRepo) Create(ctx context.Context, a *model.Account) error {
	a.CreatedAt = time.Now()
	a.UpdatedAt = time.Now()
	_, err := r.col.InsertOne(ctx, a)
	return err
}

func (r *accountRepo) UpdateMask(ctx context.Context, id bson.ObjectID, masked bool) error {
	_, err := r.col.UpdateOne(ctx,
		bson.M{"_id": id},
		bson.M{"$set": bson.M{"masked": masked, "updated_at": time.Now()}},
		options.Update(),
	)
	return err
}
