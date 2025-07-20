package repository

import (
	"context"
	"fmt"
	"log"
	"payment-service/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type PaymentRepository interface {
	Create(payment *model.Payment) (*model.Payment, error)
	GetAll() ([]*model.Payment, error)
	GetByID(id string) (*model.Payment, error)
	DeleteByID(id string) error
}

type mongoPaymentRepository struct {
	collection *mongo.Collection
	ctx        context.Context
}

func NewMongoPaymentRepository(db *mongo.Database) PaymentRepository {
	collection := db.Collection("payments")
	ctx := context.Background()

	// Setup unique index on email
	indexModel := mongo.IndexModel{
		Keys:    bson.M{"email": 1},
		Options: options.Index().SetUnique(true).SetName("unique_email"),
	}
	if _, err := collection.Indexes().CreateOne(ctx, indexModel); err != nil {
		log.Fatalf("failed to create unique index on email: %v", err)
	}

	return &mongoPaymentRepository{
		collection: collection,
		ctx:        ctx,
	}
}

func (r *mongoPaymentRepository) Create(payment *model.Payment) (*model.Payment, error) {
	payment.CreatedAt = time.Now()

	res, err := r.collection.InsertOne(r.ctx, payment)
	if err != nil {
		return nil, err
	}

	// ✅ Extract and assign the inserted ObjectID to payment.ID
	if oid, ok := res.InsertedID.(primitive.ObjectID); ok {
		payment.ID = oid.Hex()
	}

	return payment, nil
}

func (r *mongoPaymentRepository) GetAll() ([]*model.Payment, error) {
	cursor, err := r.collection.Find(r.ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(r.ctx)

	var payments []*model.Payment
	for cursor.Next(r.ctx) {
		var p model.Payment
		if err := cursor.Decode(&p); err != nil {
			return nil, err
		}
		payments = append(payments, &p)
	}

	return payments, nil
}

func (r *mongoPaymentRepository) GetByID(id string) (*model.Payment, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var payment model.Payment
	err = r.collection.FindOne(r.ctx, bson.M{"_id": objID}).Decode(&payment)
	if err != nil {
		return nil, err
	}

	return &payment, nil
}

func (r *mongoPaymentRepository) DeleteByID(id string) error {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	res, err := r.collection.DeleteOne(r.ctx, bson.M{"_id": objID})
	if err != nil {
		return err
	}

	if res.DeletedCount == 0 {
		return fmt.Errorf("payment not found")
	}

	return nil
}
