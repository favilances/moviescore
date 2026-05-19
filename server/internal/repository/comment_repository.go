package repository

import (
	"context"
	"time"

	"github.com/cinetrack/backend/internal/domain/movie"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// CommentRepository manages movie comments in MongoDB.
type CommentRepository struct {
	collection *mongo.Collection
}

// NewCommentRepository builds a comment repository.
func NewCommentRepository(db *mongo.Database) *CommentRepository {
	coll := db.Collection("comments")

	// Ensure index on user_id for fast profile lookups
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		_, err := coll.Indexes().CreateOne(ctx, mongo.IndexModel{
			Keys: bson.D{{Key: "user_id", Value: 1}},
		})
		if err != nil {
			// Log error if needed, but don't crash
		}
	}()

	return &CommentRepository{collection: coll}
}

// Insert stores a comment document.
func (r *CommentRepository) Insert(ctx context.Context, c *movie.Comment) error {
	c.CreatedAt = time.Now()
	_, err := r.collection.InsertOne(ctx, c)
	return err
}

// ListByIMDbID returns comments sorted by newest first.
func (r *CommentRepository) ListByIMDbID(ctx context.Context, imdbID string, limit int64) ([]movie.Comment, error) {
	opts := options.Find().SetSort(bson.M{"created_at": -1}).SetLimit(limit)
	cursor, err := r.collection.Find(ctx, bson.M{"imdb_id": imdbID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var comments []movie.Comment
	for cursor.Next(ctx) {
		var item movie.Comment
		if err := cursor.Decode(&item); err != nil {
			return nil, err
		}
		comments = append(comments, item)
	}
	return comments, cursor.Err()
}

// ListByUserID returns comments made by a user.
func (r *CommentRepository) ListByUserID(ctx context.Context, userID primitive.ObjectID) ([]movie.Comment, error) {
	opts := options.Find().SetSort(bson.M{"created_at": -1})
	cursor, err := r.collection.Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var comments []movie.Comment
	for cursor.Next(ctx) {
		var item movie.Comment
		if err := cursor.Decode(&item); err != nil {
			return nil, err
		}
		comments = append(comments, item)
	}
	return comments, cursor.Err()
}

// Delete removes a comment if owned by user.
func (r *CommentRepository) Delete(ctx context.Context, id, userID primitive.ObjectID) error {
	_, err := r.collection.DeleteOne(ctx, bson.M{"_id": id, "user_id": userID})
	return err
}
