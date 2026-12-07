package dto

import (
	"github.com/google/uuid"
)

type RoomResponse struct {
	BaseEntityDto
	RoomNumber   int               `json:"room_number"`
	Description  string            `json:"description"`
	ThumbnailUrl *string           `json:"thumbnail_url,omitempty"`
	RoomStatus   string            `json:"room_status"`
	PricePerDay  int               `json:"price_per_day"`
	CategoryID   uuid.UUID         `json:"category_id"`
	Category     *CategoryResponse `json:"category,omitempty"`
}

type RoomPayload struct {
	RoomNumber   int       `json:"room_number" validate:"required"`
	Description  string    `json:"description" validate:"required"`
	ThumbnailUrl *string   `json:"thumbnail_url" validate:"omitempty,url"`
	RoomStatus   string    `json:"room_status" validate:"required,max=96"`
	PricePerDay  int       `json:"price_per_day" validate:"required"`
	CategoryID   uuid.UUID `json:"category_id"`
}

type RoomQueryParams struct {
	Page     int    `query:"page" json:"-"`
	Limit    int    `query:"limit" json:"-"`
	Category string `query:"category" json:"category,omitempty"`
}
