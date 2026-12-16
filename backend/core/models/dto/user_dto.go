package dto

// new user => user role only
type RegisterUserNewPayload struct {
	Username        string `json:"username" validate:"required,min=3,max=32"`
	Email           string `json:"email" validate:"required,email"`
	NoTelp          string `json:"no_telp" validate:"required,min=8,max=20"`
	Password        string `json:"password" validate:"required,min=8"`
	ConfirmPassword string `json:"confirm_password" validate:"required,min=8"`
}

// by admin => choose role
type RegisterUserPayload struct {
	RegisterUserNewPayload
	Role string `json:"role" validate:"required,oneof=admin cashier user"`
}

type UpdateUserPayload struct {
	Username string  `json:"username" validate:"required,min=3,max=32"`
	Email    string  `json:"email" validate:"required,email"`
	NoTelp   string  `json:"no_telp" validate:"required,min=8,max=20"`
	Password *string `json:"password,omitempty" validate:"omitempty,min=8"`
	Role     *string `json:"role,omitempty" validate:"omitempty,oneof=admin cashier user"`
}

// do not expose password
type UserServiceResponse struct {
	BaseEntityDto
	Username string `json:"username"`
	Email    string `json:"email"`
	NoTelp   string `json:"no_telp"`
	Role     string `json:"role"`
}

type LoginPayload struct {
	Identity string `json:"identity" validate:"required,min=3,max=32"`
	Password string `json:"password" validate:"required,min=8"`
}
