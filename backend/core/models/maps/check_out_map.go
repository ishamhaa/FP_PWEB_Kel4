
package maps

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func CheckOutEntityToDto(e *entities.CheckOut) *dto.CheckOutResponse {
	return &dto.CheckOutResponse{
		ID:        e.ID,
		CreatedAt: e.CreatedAt,
		UpdatedAt: e.UpdatedAt,
		DeletedAt: &e.DeletedAt.Time,
		Note:      e.Note,
		RoomsID:   e.RoomsID,
		DaysLate:  e.DaysLate,
		Room: dto.RoomResponse{
			ID:         e.Room.ID,
			RoomNumber: e.Room.RoomNumber,
		},
	}
}

func CheckOutDtoToEntity(d *dto.CheckOutPayload) *entities.CheckOut {
	return &entities.CheckOut{
		Note:    d.Note,
		RoomsID: d.RoomsID,
	}
}
