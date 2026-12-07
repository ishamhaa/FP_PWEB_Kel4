package maps

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func UserEntityToDto(e *entities.User) *dto.UserServiceResponse {
	return &dto.UserServiceResponse{
		ID:        e.ID,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
		DeletedAt: &e.DeletedAt.Time,
		Username:  e.Username,
		Email:     e.Email,
		NoTelp:    e.NoTelp,
		Role:      e.Role,
	}
}
