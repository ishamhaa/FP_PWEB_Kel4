package dto

import "github.com/google/uuid"

// new user => user role only
type RegisterUserNewPayload struct {
	Username        string `json:"username" validate:"required,min=3,max=32"`
	Email           string `json:"email" validate:"required,email"`
	NoTelp          string `json:"no_telp" validate:"required"`
	Password        string `json:"password" validate:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" validate:"required,min=8"`
}

// by admin => choose role
type RegisterUserPayload struct {
	RegisterUserNewPayload
	Role string `json:"role" validate:"required"`
}

// do not expose password
type UserServiceResponse struct {
	ID       uuid.UUID `json:"id"`
	Username string    `json:"username"`
	Email    string    `json:"email"`
	NoTelp   string    `json:"no_telp"`
	Role     string    `json:"role"`
}

type LoginPayload struct {
	Identity string `json:"identity" validate:"required,min=3,max=32"`
	Password string `json:"password" validate:"required,min=8"`
}
