package handler

import (
	"errors"
	"net/http"

	"github.com/cinetrack/backend/internal/dto"
	"github.com/cinetrack/backend/internal/middleware"
	"github.com/cinetrack/backend/internal/service"
	"github.com/cinetrack/backend/pkg/response"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// UserHandler manages profile endpoints.
type UserHandler struct {
	users *service.UserService
}

// NewUserHandler constructs a user handler.
func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// Me returns the authenticated user's profile.
func (h *UserHandler) Me(c *gin.Context) {
	id, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	profile, err := h.users.GetProfile(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.OK(c, profile)
}

// Show retrieves a profile by ID.
func (h *UserHandler) Show(c *gin.Context) {
	id, err := primitive.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid user id")
		return
	}

	profile, err := h.users.GetProfile(c.Request.Context(), id)
	if err != nil {
		response.Error(c, http.StatusNotFound, err.Error())
		return
	}
	response.OK(c, profile)
}

// Update modifies the current user's profile.
func (h *UserHandler) Update(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	profile, err := h.users.UpdateProfile(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, profile)
}

// UpsertWatch adds or updates a watch entry.
func (h *UserHandler) UpsertWatch(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	var req dto.WatchEntryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	profile, err := h.users.UpsertWatchEntry(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, profile)
}

// RemoveWatch deletes a watch entry by IMDb ID.
func (h *UserHandler) RemoveWatch(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	imdbID := c.Param("imdbId")
	if imdbID == "" {
		response.Error(c, http.StatusBadRequest, "imdb id is required")
		return
	}

	if err := h.users.RemoveWatchEntry(c.Request.Context(), userID, imdbID); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, gin.H{"removed": imdbID})
}

// AddPinned adds a pinned movie.
func (h *UserHandler) AddPinned(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	var req dto.PinnedEntryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	profile, err := h.users.AddPinnedEntry(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, profile)
}

// RemovePinned deletes a pinned movie.
func (h *UserHandler) RemovePinned(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	imdbID := c.Param("imdbId")
	if imdbID == "" {
		response.Error(c, http.StatusBadRequest, "imdb id is required")
		return
	}

	if err := h.users.RemovePinnedEntry(c.Request.Context(), userID, imdbID); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.OK(c, gin.H{"removed": imdbID})
}

// Search returns profiles matching a keyword.
func (h *UserHandler) Search(c *gin.Context) {
	keyword := c.Query("q")
	profiles, err := h.users.SearchProfiles(c.Request.Context(), keyword)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, profiles)
}

func currentUserID(c *gin.Context) (primitive.ObjectID, error) {
	value, ok := c.Get(middleware.ContextUserIDKey)
	if !ok {
		return primitive.NilObjectID, errUnauthorized
	}
	hex, ok := value.(string)
	if !ok {
		return primitive.NilObjectID, errUnauthorized
	}
	id, err := primitive.ObjectIDFromHex(hex)
	if err != nil {
		return primitive.NilObjectID, errUnauthorized
	}
	return id, nil
}

var errUnauthorized = errors.New("unauthorized")
