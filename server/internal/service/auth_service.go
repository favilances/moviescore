package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/cinetrack/backend/internal/domain/user"
	"github.com/cinetrack/backend/internal/dto"
	"github.com/cinetrack/backend/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"golang.org/x/crypto/bcrypt"
)

// AuthService handles registration and login flows.
type AuthService struct {
	users     *repository.UserRepository
	jwtSecret string
}

// NewAuthService constructs an AuthService.
func NewAuthService(users *repository.UserRepository, jwtSecret string) *AuthService {
	return &AuthService{users: users, jwtSecret: jwtSecret}
}

// Register creates a new account and returns a token alongside the sanitized user.
func (s *AuthService) Register(ctx context.Context, req dto.RegisterRequest) (dto.AuthResponse, error) {
	email := strings.ToLower(req.Email)
	if _, err := s.users.FindByEmail(ctx, email); err == nil {
		return dto.AuthResponse{}, errors.New("email already registered")
	} else if !errors.Is(err, repository.ErrUserNotFound) {
		return dto.AuthResponse{}, err
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	u := &user.User{
		Email:        email,
		PasswordHash: string(hash),
		DisplayName:  req.DisplayName,
		AvatarURL:    "",
		Bio:          "",
		Watchlist:    []user.WatchEntry{},
		Pinned:       []user.PinnedEntry{},
	}

	if err := s.users.Insert(ctx, u); err != nil {
		return dto.AuthResponse{}, err
	}

	token, err := s.generateToken(u.ID)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	return dto.AuthResponse{
		Token: token,
		User:  sanitizeUser(u),
	}, nil
}

// Login authenticates a user and returns a JWT.
func (s *AuthService) Login(ctx context.Context, req dto.LoginRequest) (dto.AuthResponse, error) {
	u, err := s.users.FindByEmail(ctx, strings.ToLower(req.Email))
	if err != nil {
		return dto.AuthResponse{}, errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)); err != nil {
		return dto.AuthResponse{}, errors.New("invalid credentials")
	}

	token, err := s.generateToken(u.ID)
	if err != nil {
		return dto.AuthResponse{}, err
	}

	return dto.AuthResponse{Token: token, User: sanitizeUser(u)}, nil
}

func (s *AuthService) generateToken(userID primitive.ObjectID) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID.Hex(),
		"exp": time.Now().Add(72 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtSecret))
}

func sanitizeUser(u *user.User) map[string]any {
	return map[string]any{
		"id":          u.ID.Hex(),
		"email":       u.Email,
		"displayName": u.DisplayName,
		"avatarUrl":   u.AvatarURL,
		"bio":         u.Bio,
		"watchlist":   u.Watchlist,
		"pinned":      u.Pinned,
		"createdAt":   u.CreatedAt,
		"updatedAt":   u.UpdatedAt,
	}
}
