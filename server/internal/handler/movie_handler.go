package handler

import (
	"net/http"
	"strconv"

	"github.com/cinetrack/backend/internal/dto"
	"github.com/cinetrack/backend/internal/service"
	"github.com/cinetrack/backend/pkg/response"
	"github.com/gin-gonic/gin"
)

// MovieHandler exposes movie-related endpoints.
type MovieHandler struct {
	movies *service.MovieService
	users  *service.UserService
}

// NewMovieHandler constructs a MovieHandler.
func NewMovieHandler(movies *service.MovieService, users *service.UserService) *MovieHandler {
	return &MovieHandler{movies: movies, users: users}
}

// Metadata fetches OMDb metadata for a given IMDb ID.
func (h *MovieHandler) Metadata(c *gin.Context) {
	imdbID := c.Param("imdbId")
	data, err := h.movies.FetchMetadata(c.Request.Context(), imdbID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, data)
}

// Search proxies search requests to OMDb.
func (h *MovieHandler) Search(c *gin.Context) {
	keyword := c.Query("q")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))

	results, err := h.movies.Search(c.Request.Context(), keyword, page)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, gin.H{"results": results})
}

// Discover fetches trending movies/shows.
func (h *MovieHandler) Discover(c *gin.Context) {
	results, err := h.movies.Discover(c.Request.Context())
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, gin.H{"results": results})
}

// Comments lists comments for a movie.
func (h *MovieHandler) Comments(c *gin.Context) {
	imdbID := c.Param("imdbId")
	comments, err := h.movies.ListComments(c.Request.Context(), imdbID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, comments)
}

// AddComment stores a new comment for the movie.
func (h *MovieHandler) AddComment(c *gin.Context) {
	imdbID := c.Param("imdbId")
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	var req dto.CommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	profile, err := h.users.GetProfile(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "user profile not found")
		return
	}

	name, _ := profile["displayName"].(string)
	avatar, _ := profile["avatarUrl"].(string)

	if err := h.movies.AddComment(c.Request.Context(), imdbID, userID, name, avatar, req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Created(c, gin.H{"message": "comment added"})
}
