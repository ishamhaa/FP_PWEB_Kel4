package dto

import "github.com/google/uuid"

type CheckInPayload struct {
	Name                string    `json:"name"`
	Note                *string   `json:"note,omitempty"`
	ReservationDuration int       `json:"reservation_duration"`
	UserID              uuid.UUID `json:"user_id"`
	RoomID              uuid.UUID `json:"room_id"`
	PaymentID           uuid.UUID `json:"payment_id"`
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
}
