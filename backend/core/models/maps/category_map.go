package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func CategoryEntityToDto(e *entities.Category) *dto.CategoryResponse {
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	return &dto.CategoryResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		Name:        e.Name,
		Description: e.Description,
	}
}

func CategoryDtoToEntity(d *dto.CategoryPayload) *entities.Category {
	return &entities.Category{
		Name:        d.Name,
		Description: d.Description,
	}
}
