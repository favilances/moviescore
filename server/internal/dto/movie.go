package dto

// CommentRequest handles creating a comment on a movie.
type CommentRequest struct {
	IMDbID  string  `json:"imdbId" binding:"required"`
	Rating  float64 `json:"rating" binding:"gte=0,lte=10"`
	Content string  `json:"content" binding:"required,max=1000"`
}
