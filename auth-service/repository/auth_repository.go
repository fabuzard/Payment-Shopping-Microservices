package repository

import (
	"auth-service/model"
	"context"
	"fmt"
	"log"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AuthRepository interface {
	CreateUser(user *model.User) (*model.User, error)
	GetUserByEmail(email string) (*model.User, error)
}

type authRepository struct {
	collection *mongo.Collection
	ctx        context.Context
}

func NewAuthRepository(db *mongo.Database) AuthRepository {
	collection := db.Collection("users")
	ctx := context.Background()

	// Create a unique index on the "email" field
	indexModel := mongo.IndexModel{
		Keys:    bson.M{"email": 1},
		Options: options.Index().SetUnique(true).SetName("unique_email"),
	}
	if _, err := collection.Indexes().CreateOne(ctx, indexModel); err != nil {
		log.Fatalf("failed to create unique index on email: %v", err)
	}

	return &authRepository{
		collection: collection,
		ctx:        ctx,
	}
}

func (r *authRepository) CreateUser(user *model.User) (*model.User, error) {
	_, err := r.collection.InsertOne(r.ctx, user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *authRepository) GetUserByEmail(email string) (*model.User, error) {
	var user model.User
	err := r.collection.FindOne(r.ctx, map[string]string{"email": email}).Decode(&user)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("user with email %s not found", email)
		}
		return nil, err
	}
	return &user, nil
}
