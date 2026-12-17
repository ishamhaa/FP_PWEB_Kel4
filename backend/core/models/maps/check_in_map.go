package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func CheckInEntityToDto(e *entities.CheckIn) *dto.CheckInResponse {
	if e == nil {
		return nil
	}
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	var userDto dto.UserServiceResponse
	if u := UserEntityToDto(&e.User); u != nil {
		userDto = *u
	}

	var roomDto dto.RoomResponse
	if r := RoomEntityToDto(&e.Room); r != nil {
		roomDto = *r
	}

	var paymentDto dto.PaymentResponse
	if p := PaymentEntityToDto(&e.Payment); p != nil {
		paymentDto = *p
	}

	return &dto.CheckInResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		CheckInPayload: dto.CheckInPayload{
			Name:                e.Name,
			Note:                e.Note,
			ReservationDuration: e.ReservationDuration,
			UserID:              e.UserID,
			RoomID:              e.RoomID,
			PaymentID:           e.PaymentID,
		},
		User:    userDto,
		Room:    roomDto,
		Payment: paymentDto,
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
