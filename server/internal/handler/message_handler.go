package handler

import (
	"net/http"

	"github.com/cinetrack/backend/internal/dto"
	"github.com/cinetrack/backend/internal/service"
	"github.com/cinetrack/backend/pkg/response"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MessageHandler exposes messaging endpoints.
type MessageHandler struct {
	messages *service.MessageService
	users    *service.UserService
}

// NewMessageHandler constructs a MessageHandler.
func NewMessageHandler(messages *service.MessageService, users *service.UserService) *MessageHandler {
	return &MessageHandler{messages: messages, users: users}
}

// Send creates a new message.
func (h *MessageHandler) Send(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	var req dto.MessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}

	msg, err := h.messages.SendMessage(c.Request.Context(), userID, req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, err.Error())
		return
	}
	response.Created(c, msg)
}

// Conversation returns the thread between the current user and target user.
func (h *MessageHandler) Conversation(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	otherID, err := primitive.ObjectIDFromHex(c.Param("userId"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "invalid user id")
		return
	}

	messages, err := h.messages.Conversation(c.Request.Context(), userID, otherID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}
	response.OK(c, messages)
}

// Contacts returns the recent contacts for the current user.
func (h *MessageHandler) Contacts(c *gin.Context) {
	userID, err := currentUserID(c)
	if err != nil {
		response.Error(c, http.StatusUnauthorized, err.Error())
		return
	}

	ids, err := h.messages.RecentContacts(c.Request.Context(), userID)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, err.Error())
		return
	}

	contacts := make([]map[string]any, 0, len(ids))
	for _, id := range ids {
		profile, err := h.users.GetProfile(c.Request.Context(), id)
		if err != nil {
			continue
		}
		contacts = append(contacts, profile)
	}
	response.OK(c, contacts)
}
