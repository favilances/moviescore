package repository

import (
	"context"
	"time"

	"github.com/cinetrack/backend/internal/domain/message"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MessageRepository wraps the messages collection.
type MessageRepository struct {
	collection *mongo.Collection
}

// NewMessageRepository creates a message repo.
func NewMessageRepository(db *mongo.Database) *MessageRepository {
	return &MessageRepository{collection: db.Collection("messages")}
}

// Insert stores a new message.
func (r *MessageRepository) Insert(ctx context.Context, m *message.Message) error {
	m.CreatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, m)
	return err
}

// Conversation fetches messages between sender and receiver ordered oldest first.
func (r *MessageRepository) Conversation(ctx context.Context, userA, userB primitive.ObjectID, limit int64) ([]message.Message, error) {
	filter := bson.M{"$or": []bson.M{
		{"sender_id": userA, "receiver_id": userB},
		{"sender_id": userB, "receiver_id": userA},
	}}
	opts := options.Find().SetSort(bson.M{"created_at": 1}).SetLimit(limit)

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var messages []message.Message
	for cursor.Next(ctx) {
		var item message.Message
		if err := cursor.Decode(&item); err != nil {
			return nil, err
		}
		messages = append(messages, item)
	}

	return messages, cursor.Err()
}

// RecentContacts returns distinct user IDs messaged with.
func (r *MessageRepository) RecentContacts(ctx context.Context, userID primitive.ObjectID, limit int64) ([]primitive.ObjectID, error) {
	pipeline := mongo.Pipeline{
		bson.D{{Key: "$match", Value: bson.M{"$or": []bson.M{
			{"sender_id": userID},
			{"receiver_id": userID},
		}}}},
		bson.D{{Key: "$sort", Value: bson.M{"created_at": -1}}},
		bson.D{{Key: "$limit", Value: limit * 4}},
		bson.D{{Key: "$project", Value: bson.M{
			"contact": bson.M{"$cond": []any{
				bson.M{"$eq": []any{"$sender_id", userID}},
				"$receiver_id",
				"$sender_id",
			}},
		}}},
		bson.D{{Key: "$group", Value: bson.M{
			"_id":      nil,
			"contacts": bson.M{"$addToSet": "$contact"},
		}}},
	}

	cursor, err := r.collection.Aggregate(ctx, pipeline)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var result struct {
		Contacts []primitive.ObjectID `bson:"contacts"`
	}
	if cursor.Next(ctx) {
		if err := cursor.Decode(&result); err != nil {
			return nil, err
		}
	}
	return result.Contacts, cursor.Err()
}
