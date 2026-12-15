package maps

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func RoomEntityToDto(e *entities.Room) *dto.RoomResponse {
	return &dto.RoomResponse{
		ID:           e.ID,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
		DeletedAt:    &e.DeletedAt.Time,
		RoomNumber:   e.RoomNumber,
		Description:  e.Description,
		ThumbnailUrl: &e.ThumbnailUrl,
		RoomStatus:   e.RoomStatus,
		PricePerDay:  e.PricePerDay,
		CategoryID:   e.CategoryID,
		Category: &dto.CategoryResponse{
			ID:          e.CategoryID,
			CreatedAt:   e.Category.CreatedAt,
			UpdatedAt:   e.UpdatedAt,
			DeletedAt:   &e.DeletedAt.Time,
			Name:        e.Category.Name,
			Description: e.Category.Description,
		},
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
