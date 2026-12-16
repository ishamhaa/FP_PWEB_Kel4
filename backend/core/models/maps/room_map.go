package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/google/uuid"
)

func RoomEntityToDto(e *entities.Room) *dto.RoomResponse {
	if e == nil {
		return nil
	}
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	var cat *dto.CategoryResponse
	if e.Category.ID != uuid.Nil {
		cat = CategoryEntityToDto(&e.Category)
	}

	return &dto.RoomResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		RoomNumber:   e.RoomNumber,
		Description:  e.Description,
		ThumbnailUrl: &e.ThumbnailUrl,
		RoomStatus:   e.RoomStatus,
		PricePerDay:  e.PricePerDay,
		CategoryID:   e.CategoryID,
		Category:     cat,
	}
}

func RoomDtoToEntity(d *dto.RoomPayload) *entities.Room {
	var thumbnailUrl string
	if d.ThumbnailUrl != nil {
		thumbnailUrl = *d.ThumbnailUrl
	}

	return &entities.Room{
		RoomNumber:   d.RoomNumber,
		Description:  d.Description,
		RoomStatus:   d.RoomStatus,
		ThumbnailUrl: thumbnailUrl,
		PricePerDay:  d.PricePerDay,
		CategoryID:   d.CategoryID,
	}
}
