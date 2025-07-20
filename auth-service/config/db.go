package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoInstance struct {
	Client     *mongo.Client
	Collection *mongo.Collection
	Database   *mongo.Database
}

// LoadEnv loads .env file and required variables
func LoadEnv() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found")
	}
}

// InitMongo connects to MongoDB with connection pooling
func InitMongo() (*mongo.Client, *mongo.Database, error) {
	mongoURI := os.Getenv("MONGO_URI")
	dbName := os.Getenv("MONGO_DB")
	if mongoURI == "" || dbName == "" {
		return nil, nil, fmt.Errorf("MONGO_URI & MONGO_DB must be set in .env")
	}

	maxPool, _ := strconv.ParseUint(getEnvOrDefault("MONGO_POOL_MAX", "50"), 10, 64)
	minPool, _ := strconv.ParseUint(getEnvOrDefault("MONGO_POOL_MIN", "5"), 10, 64)

	clientOpts := options.Client().
		ApplyURI(mongoURI).
		SetMaxPoolSize(maxPool).
		SetMinPoolSize(minPool)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, nil, err
	}

	log.Printf("✅ MongoDB Pooling aktif: min=%d max=%d\n", minPool, maxPool)

	db := client.Database(dbName)
	return client, db, nil
}

// getEnvOrDefault returns environment variable or fallback
func getEnvOrDefault(key, fallback string) string {
	val := os.Getenv(key)
	if val == "" {
		return fallback
	}
	return val
}
