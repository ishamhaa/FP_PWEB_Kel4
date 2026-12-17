
package dto

import "github.com/google/uuid"

type CheckOutPayload struct {
	Note    *string   `json:"note,omitempty" validate:"omitempty,max=500"`
	RoomsID uuid.UUID `json:"rooms_id" validate:"required"`
}

type CheckOutResponse struct {
	BaseEntityDto
	CheckOutPayload
	DaysLate int          `json:"days_late"`
	Room     RoomResponse `json:"room"`
}
