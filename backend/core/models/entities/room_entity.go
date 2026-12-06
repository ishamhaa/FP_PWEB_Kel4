package entities

import "github.com/google/uuid"

type Room struct {
	BaseEntity
	RoomNumber   int       `gorm:"column:room_number;type:int;not null"`
	Description  string    `gorm:"column:description;type:text;not null"`
	RoomStatus   string    `gorm:"column:room_status;type:varchar(100);not null"`
	ThumbnailUrl string    `gorm:"column:thumbnail_url;type:text"`
	PricePerDay  int       `gorm:"column:price_per_day;type:int;not null"`
	CategoriesID uuid.UUID `gorm:"column:categories_id;type:uuid;not null"`
	Category     Category  `gorm:"foreignKey:CategoriesID;references:ID"`
}

func (Room) TableName() string {
	return "rooms"
}
