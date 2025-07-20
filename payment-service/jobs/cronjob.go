package jobs

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// Deleting failed payments
func DeleteFailedPayments(db *mongo.Database) {
	ctx := context.Background()
	collection := db.Collection("payments")

	cutoff := time.Now().AddDate(0, 0, -30)

	// Targeting failed payments
	filter := bson.M{
		"status":     "failed",
		"created_at": bson.M{"$lt": cutoff},
	}
	log.Println("[cronjob] Checking for failed payments older than 30 days...")

	// Main operation to delete
	result, err := collection.DeleteMany(ctx, filter)
	if err != nil {
		log.Println("[CronJob] Failed to delete old failed payments:", err)
	} else {
		log.Printf("[CronJob] Deleted %d old failed payments\n", result.DeletedCount)
	}
}

// MarkPendingAsFailed updates pending payments older than 24 hours to failed
func MarkPendingAsFailed(db *mongo.Database) {
	ctx := context.Background()
	collection := db.Collection("payments")

	// Set the cutoff time to 24 hours ago
	cutoff := time.Now().Add(-24 * time.Hour)

	// Filter for pending payments older than 24 hours
	filter := bson.M{
		"status":     "pending",
		"created_at": bson.M{"$lt": cutoff},
	}

	// Update operation to set status to "failed"
	update := bson.M{
		"$set": bson.M{
			"status": "failed",
		},
	}
	//  Execute the update operation
	result, err := collection.UpdateMany(ctx, filter, update)
	if err != nil {
		log.Println("[CronJob] Failed to mark expired pending payments as failed:", err)
	} else {
		log.Printf("[CronJob] Updated %d expired pending payments to failed\n", result.ModifiedCount)
	}
}
