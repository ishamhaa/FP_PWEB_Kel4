package maps

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func CheckInEntityToDto(e *entities.CheckIn) *dto.CheckInResponse {
	return &dto.CheckInResponse{
		ID:                  e.ID,
		CreatedAt:           e.CreatedAt,
		UpdatedAt:           e.UpdatedAt,
		DeletedAt:           &e.DeletedAt.Time,
		Name:                e.Name,
		Note:                e.Note,
		ReservationDuration: e.ReservationDuration,
		UserID:              e.UserID,
		RoomID:              e.RoomID,
		User: dto.UserServiceResponse{
			ID:       e.UserID,
			Username: e.User.Username,
		},
		Room: dto.RoomResponse{
			ID:         e.Room.ID,
			RoomNumber: e.Room.RoomNumber,
		},
		Payment: dto.PaymentResponse{
			MidtransToken:       e.Payment.MidtransToken,
			GrossAmount:         e.Payment.GrossAmount,
			Status:              e.Payment.Status,
			MidtransRedirectURL: e.Payment.MidtransRedirectURL,
		},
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
