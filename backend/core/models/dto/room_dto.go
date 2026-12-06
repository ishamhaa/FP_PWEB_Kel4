package dto

import (
	"github.com/google/uuid"
)

type CategorySummaryResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type RoomResponse struct {
	BaseEntityDto
	RoomNumber   int                      `json:"room_number"`
	Description  string                   `json:"description"`
	RoomStatus   string                   `json:"room_status"`
	ThumbnailUrl string                   `json:"thumbnail_url"`
	PricePerDay  int                      `json:"price_per_day"`
	CategoryID   uuid.UUID                `json:"category_id"`
	Category     *CategorySummaryResponse `json:"category,omitempty"`
}
