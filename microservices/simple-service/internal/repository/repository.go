package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"

	"github.com/shubhdevelop/simple-service/internal/types"
	"github.com/shubhdevelop/simple-service/internal/errors"
)




// UserRepository handles User data persistence
type UserRepository interface {
	Create(ctx context.Context, input *types.CreateUserRequest) (*types.User, error)
	GetByID(ctx context.Context, id string) (*types.User, error)
	Update(ctx context.Context, id string, input *types.UpdateUserRequest) (*types.User, error)
}

// mongoUserRepository implements UserRepository using MongoDB
type mongoUserRepository struct {
	collection *mongo.Collection
	logger     *zap.Logger
}

// NewUserRepository creates a new MongoDB-backed UserRepository
func NewUserRepository(db *mongo.Database, logger *zap.Logger) UserRepository {
	return &mongoUserRepository{
		collection: db.Collection("users"),
		logger:     logger,
	}
}




func (r *mongoUserRepository) Create(ctx context.Context, input *types.CreateUserRequest) (*types.User, error) {
	now := time.Now()
	doc := &types.User{
		ID:        primitive.NewObjectID().Hex(),
		CreatedAt: now,
		UpdatedAt: now,
		Email:     input.Email,
	}

	_, err := r.collection.InsertOne(ctx, doc)
	if err != nil {
		r.logger.Error("failed to insert document", zap.Error(err))
		return nil, errors.NewINTERNAL("Failed to create user", err)
	}

	return doc, nil
}




func (r *mongoUserRepository) GetByID(ctx context.Context, id string) (*types.User, error) {
	var doc types.User
	
	filter := bson.M{"_id": id}
	err := r.collection.FindOne(ctx, filter).Decode(&doc)
	if err == mongo.ErrNoDocuments {
		return nil, errors.NewNOT_FOUND("User not found", nil)
	}
	if err != nil {
		r.logger.Error("failed to find document", zap.Error(err))
		return nil, errors.NewINTERNAL("Failed to get user", err)
	}

	return &doc, nil
}




func (r *mongoUserRepository) Update(ctx context.Context, id string, input *types.UpdateUserRequest) (*types.User, error) {
	update := bson.M{
		"$set": bson.M{
			"updated_at": time.Now(),
		},
	}

	if input.Email != "" {
		update["$set"].(bson.M)["email"] = input.Email
	}

	filter := bson.M{"_id": id}
	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		r.logger.Error("failed to update document", zap.Error(err))
		return nil, errors.NewINTERNAL("Failed to update user", err)
	}

	if result.MatchedCount == 0 {
		return nil, errors.NewNOT_FOUND("User not found", nil)
	}

	return r.GetByID(ctx, id)
}




