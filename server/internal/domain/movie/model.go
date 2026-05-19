package movie

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Comment represents a user comment for a movie or show.
type Comment struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	IMDbID    string             `bson:"imdb_id" json:"imdbId"`
	UserID    primitive.ObjectID `bson:"user_id" json:"userId"`
	UserName  string             `bson:"user_name" json:"userName"`
	AvatarURL string             `bson:"avatar_url" json:"avatarUrl"`
	Rating    float64            `bson:"rating" json:"rating"`
	Content   string             `bson:"content" json:"content"`
	CreatedAt time.Time          `bson:"created_at" json:"createdAt"`
}

// Metadata holds movie details returned from OMDb.
type Metadata struct {
	IMDbID     string       `json:"imdbID"`
	Title      string       `json:"Title"`
	Year       string       `json:"Year"`
	Poster     string       `json:"Poster"`
	Plot       string       `json:"Plot"`
	Genre      string       `json:"Genre"`
	Runtime    string       `json:"Runtime"`
	Director   string       `json:"Director"`
	Writer     string       `json:"Writer"`
	Actors     string       `json:"Actors"`
	Rated      string       `json:"Rated"`
	Released   string       `json:"Released"`
	IMDBRating string       `json:"imdbRating"`
	IMDBVotes  string       `json:"imdbVotes"`
	Trailer    string       `json:"Trailer,omitempty"`
	Type       string       `json:"Type"`
	Backdrop   string       `json:"Backdrop,omitempty"`
	Cast       []Cast       `json:"Cast,omitempty"`
	Similar    []SearchItem `json:"Similar,omitempty"`
}

// Cast represents a cast member.
type Cast struct {
	Name      string `json:"name"`
	Character string `json:"character"`
	Image     string `json:"image"`
}

// SearchItem represents a single OMDb search result entry.
type SearchItem struct {
	Title  string `json:"Title"`
	Year   string `json:"Year"`
	IMDbID string `json:"imdbID"`
	Type   string `json:"Type"`
	Poster string `json:"Poster"`
	Rating string `json:"Rating,omitempty"`
}
