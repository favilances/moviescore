package repository

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/cinetrack/backend/internal/domain/user"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// ErrUserNotFound indicates a lookup failed.
var ErrUserNotFound = errors.New("user not found")

// UserRepository accesses the users collection.
type UserRepository struct {
	collection *mongo.Collection
}

// NewUserRepository constructs a new repository instance.
func NewUserRepository(db *mongo.Database) *UserRepository {
	return &UserRepository{collection: db.Collection("users")}
}

// Insert persists a user document.
func (r *UserRepository) Insert(ctx context.Context, u *user.User) error {
	u.CreatedAt = time.Now()
	u.UpdatedAt = u.CreatedAt
	u.Email = strings.ToLower(u.Email)
	res, err := r.collection.InsertOne(ctx, u)
	if err != nil {
		return err
	}
	if insertedID, ok := res.InsertedID.(primitive.ObjectID); ok {
		u.ID = insertedID
	}
	return nil
}

// FindByEmail fetches a user by email.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	var result user.User
	err := r.collection.FindOne(ctx, bson.M{"email": strings.ToLower(email)}).Decode(&result)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrUserNotFound
	}
	return &result, err
}

// FindByID returns a user by ID.
func (r *UserRepository) FindByID(ctx context.Context, id primitive.ObjectID) (*user.User, error) {
	var result user.User
	err := r.collection.FindOne(ctx, bson.M{"_id": id}).Decode(&result)
	if errors.Is(err, mongo.ErrNoDocuments) {
		return nil, ErrUserNotFound
	}
	return &result, err
}

// SearchByKeyword finds users whose display name matches the keyword.
func (r *UserRepository) SearchByKeyword(ctx context.Context, keyword string, limit int64) ([]user.User, error) {
	opts := options.Find().SetLimit(limit).SetProjection(bson.M{"password_hash": 0})
	cursor, err := r.collection.Find(ctx, bson.M{
		"display_name": bson.M{"$regex": keyword, "$options": "i"},
	}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []user.User
	for cursor.Next(ctx) {
		var item user.User
		if err := cursor.Decode(&item); err != nil {
			return nil, err
		}
		users = append(users, item)
	}
	return users, cursor.Err()
}

// UpdateFields updates arbitrary user fields.
func (r *UserRepository) UpdateFields(ctx context.Context, id primitive.ObjectID, fields bson.M) error {
	fields["updated_at"] = time.Now()
	res, err := r.collection.UpdateByID(ctx, id, bson.M{"$set": fields})
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrUserNotFound
	}
	return nil
}

// PushToArray appends a value to the provided array field while stamping update time.
func (r *UserRepository) PushToArray(ctx context.Context, id primitive.ObjectID, field string, value any) error {
	update := bson.M{
		"$set":  bson.M{"updated_at": time.Now()},
		"$push": bson.M{field: value},
	}
	res, err := r.collection.UpdateByID(ctx, id, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrUserNotFound
	}
	return nil
}

// PullFromArray removes values that match filter from an array field.
func (r *UserRepository) PullFromArray(ctx context.Context, id primitive.ObjectID, field string, filter any) error {
	update := bson.M{
		"$set":  bson.M{"updated_at": time.Now()},
		"$pull": bson.M{field: filter},
	}
	res, err := r.collection.UpdateByID(ctx, id, update)
	if err != nil {
		return err
	}
	if res.MatchedCount == 0 {
		return ErrUserNotFound
	}
	return nil
}

// ReplaceArray replaces an array field entirely.
func (r *UserRepository) ReplaceArray(ctx context.Context, id primitive.ObjectID, field string, data any) error {
	return r.UpdateFields(ctx, id, bson.M{field: data})
}
