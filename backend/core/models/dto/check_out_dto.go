
package dto

import "github.com/google/uuid"

type CheckOutPayload struct {
	Note    *string   `json:"note,omitempty"`
	RoomsID uuid.UUID `json:"rooms_id" validate:"required"`
}

type CheckOutResponse struct {
	BaseEntityDto
	CheckOutPayload
	DaysLate int          `json:"days_late"`
	Room     RoomResponse `json:"room"`
}
