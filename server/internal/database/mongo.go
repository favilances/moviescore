package database

import (
	"context"
	"log"
	"time"

	"github.com/cinetrack/backend/internal/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// Mongo wraps the MongoDB client and database handle.
type Mongo struct {
	Client   *mongo.Client
	Database *mongo.Database
}

// Connect establishes a new MongoDB client using the provided configuration.
func Connect(cfg config.Config) (*Mongo, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	clientOpts := options.Client().ApplyURI(cfg.MongoURI)
	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		return nil, err
	}

	if err := client.Ping(ctx, nil); err != nil {
		return nil, err
	}

	log.Println("connected to MongoDB")

	return &Mongo{
		Client:   client,
		Database: client.Database(cfg.MongoDBName),
	}, nil
}

// Close disconnects the MongoDB client.
func (m *Mongo) Close(ctx context.Context) error {
	if m == nil || m.Client == nil {
		return nil
	}
	return m.Client.Disconnect(ctx)
}
