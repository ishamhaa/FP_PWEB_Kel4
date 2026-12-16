package dto

import "github.com/google/uuid"

type CheckInPayload struct {
	Name                string    `json:"name" validate:"required,max=255"`
	Note                *string   `json:"note,omitempty"`
	ReservationDuration int       `json:"reservation_duration" validate:"required,gt=0"`
	UserID              uuid.UUID `json:"user_id"`
	RoomID              uuid.UUID `json:"room_id" validate:"required"`
	PaymentID           uuid.UUID `json:"payment_id" validate:"required"`
}

type CheckInResponse struct {
	BaseEntityDto
	CheckInPayload
	User    UserServiceResponse `json:"user"`
	Room    RoomResponse        `json:"room"`
	Payment PaymentResponse     `json:"payment"`
}

type CheckInQueryParams struct {
	QueryParamBase
	PaymentStatus *string `query:"payment-status" json:"payment_status,omitempty"`
	Status        *string `query:"status" json:"status,omitempty"`
	Category      string  `query:"category" json:"category,omitempty"`
}
