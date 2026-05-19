package dto

// RegisterRequest captures data required to create a new user.
type RegisterRequest struct {
	Email       string `json:"email" binding:"required,email"`
	Password    string `json:"password" binding:"required,min=8"`
	DisplayName string `json:"displayName" binding:"required"`
}

// LoginRequest captures data necessary to authenticate a user.
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse contains the token and profile snippet after authentication.
type AuthResponse struct {
	Token string `json:"token"`
	User  any    `json:"user"`
}
