package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func CheckOutEntityToDto(e *entities.CheckOut) *dto.CheckOutResponse {
	if e == nil {
		return nil
	}
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	var roomDto dto.RoomResponse
	if r := RoomEntityToDto(&e.Room); r != nil {
		roomDto = *r
	}

	return &dto.CheckOutResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		CheckOutPayload: dto.CheckOutPayload{
			Note:    e.Note,
			RoomsID: e.RoomsID,
		},
		DaysLate: e.DaysLate,
		Room:     roomDto,
	}
}

func CheckOutDtoToEntity(d *dto.CheckOutPayload) *entities.CheckOut {
	return &entities.CheckOut{
		Note:    d.Note,
		RoomsID: d.RoomsID,
	}
}
