package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/cinetrack/backend/internal/domain/message"
	"github.com/cinetrack/backend/internal/dto"
	"github.com/cinetrack/backend/internal/repository"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// MessageService coordinates messaging operations.
type MessageService struct {
	messages *repository.MessageRepository
	users    *repository.UserRepository
}

// NewMessageService creates a messaging service.
func NewMessageService(messages *repository.MessageRepository, users *repository.UserRepository) *MessageService {
	return &MessageService{messages: messages, users: users}
}

// SendMessage validates and stores a direct message.
func (s *MessageService) SendMessage(ctx context.Context, senderID primitive.ObjectID, req dto.MessageRequest) (message.Message, error) {
	receiverID, err := primitive.ObjectIDFromHex(strings.TrimSpace(req.ReceiverID))
	if err != nil {
		return message.Message{}, errors.New("invalid receiver id")
	}
	if receiverID == senderID {
		return message.Message{}, errors.New("cannot message yourself")
	}

	if _, err := s.users.FindByID(ctx, receiverID); err != nil {
		return message.Message{}, err
	}

	msg := message.Message{
		SenderID:   senderID,
		ReceiverID: receiverID,
		Content:    strings.TrimSpace(req.Content),
		CreatedAt:  time.Now(),
	}

	if msg.Content == "" {
		return message.Message{}, errors.New("content cannot be empty")
	}

	if err := s.messages.Insert(ctx, &msg); err != nil {
		return message.Message{}, err
	}
	return msg, nil
}

// Conversation retrieves message history between two users.
func (s *MessageService) Conversation(ctx context.Context, userA, userB primitive.ObjectID) ([]message.Message, error) {
	return s.messages.Conversation(ctx, userA, userB, 200)
}

// RecentContacts lists IDs the user interacted with recently.
func (s *MessageService) RecentContacts(ctx context.Context, userID primitive.ObjectID) ([]primitive.ObjectID, error) {
	return s.messages.RecentContacts(ctx, userID, 20)
}
