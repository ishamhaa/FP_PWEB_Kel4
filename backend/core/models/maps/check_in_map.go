
package maps

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func CheckInEntityToDto(e *entities.CheckIn) *dto.CheckInResponse {
	return &dto.CheckInResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: &e.DeletedAt.Time,
		},
		CheckInPayload: dto.CheckInPayload{
			Name:                e.Name,
			Note:                e.Note,
			ReservationDuration: e.ReservationDuration,
			UserID:              e.UserID,
			RoomID:              e.RoomID,
			PaymentID:           e.PaymentID,
		},
		User:    *UserEntityToDto(&e.User),
		Room:    *RoomEntityToDto(&e.Room),
		Payment: *PaymentEntityToDto(&e.Payment),
	}
}

func CheckInDtoToEntity(d *dto.CheckInPayload) *entities.CheckIn {
	return &entities.CheckIn{
		Name:                d.Name,
		Note:                d.Note,
		ReservationDuration: d.ReservationDuration,
		UserID:              d.UserID,
		RoomID:              d.RoomID,
		PaymentID:           d.PaymentID,
	}
}
