package model

import "time"

type Payment struct {
	ID        string    `bson:"_id,omitempty" json:"id"`
	Email     string    `bson:"email" json:"email"`
	Amount    float64   `bson:"amount" json:"amount"`
	Status    string    `bson:"status" json:"status"` // "success", "failed", "pending"
	CreatedAt time.Time `bson:"created_at" json:"created_at"`
}