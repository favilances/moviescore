package user

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents an application user profile.
type User struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email        string             `bson:"email" json:"email"`
	PasswordHash string             `bson:"password_hash" json:"-"`
	DisplayName  string             `bson:"display_name" json:"displayName"`
	AvatarURL    string             `bson:"avatar_url" json:"avatarUrl"`
	Bio          string             `bson:"bio" json:"bio"`
	Watchlist    []WatchEntry       `bson:"watchlist" json:"watchlist"`
	Pinned       []PinnedEntry      `bson:"pinned" json:"pinned"`
	CreatedAt    time.Time          `bson:"created_at" json:"createdAt"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updatedAt"`
}

// WatchEntry captures a movie or show the user has watched.
type WatchEntry struct {
	IMDbID    string    `bson:"imdb_id" json:"imdbId"`
	Title     string    `bson:"title" json:"title"`
	PosterURL string    `bson:"poster_url" json:"posterUrl"`
	Year      string    `bson:"year" json:"year"`
	Rating    float64   `bson:"rating" json:"rating"`
	Note      string    `bson:"note" json:"note"`
	WatchedAt time.Time `bson:"watched_at" json:"watchedAt"`
}

// PinnedEntry stores a movie the user highlighted on their profile.
type PinnedEntry struct {
	IMDbID    string `bson:"imdb_id" json:"imdbId"`
	Title     string `bson:"title" json:"title"`
	PosterURL string `bson:"poster_url" json:"posterUrl"`
}
