package dto

import "time"

// UpdateProfileRequest carries profile update fields.
type UpdateProfileRequest struct {
	DisplayName string `json:"displayName" binding:"required"`
	AvatarURL   string `json:"avatarUrl" binding:"omitempty,url"`
	Bio         string `json:"bio" binding:"max=280"`
}

// WatchEntryRequest adds or edits a watched item entry.
type WatchEntryRequest struct {
	IMDbID    string    `json:"imdbId" binding:"required"`
	Title     string    `json:"title" binding:"required"`
	PosterURL string    `json:"posterUrl"`
	Year      string    `json:"year"`
	Rating    float64   `json:"rating" binding:"gte=0,lte=10"`
	Note      string    `json:"note" binding:"max=500"`
	WatchedAt time.Time `json:"watchedAt"`
}

// PinnedEntryRequest adds or removes a pinned movie.
type PinnedEntryRequest struct {
	IMDbID    string `json:"imdbId" binding:"required"`
	Title     string `json:"title" binding:"required"`
	PosterURL string `json:"posterUrl"`
}
