package entities

import "github.com/google/uuid"

type CheckIn struct {
	BaseEntity
	Name                string    `gorm:"column:name;type:varchar(255);not null"`
	Note                *string   `gorm:"column:note;type:text"`
	ReservationDuration int       `gorm:"column:reservation_duration;type:int;not null"`
	UserID              uuid.UUID `gorm:"column:user_id;type:uuid;not null"`
	RoomID              uuid.UUID `gorm:"column:room_id;type:uuid;not null"`
	PaymentID           uuid.UUID `gorm:"column:payment_id;type:uuid;not null"`
	User                User      `gorm:"foreignKey:UserID;references:ID"`
	Room                Room      `gorm:"foreignKey:RoomID;references:ID"`
	Payment             Payment   `gorm:"foreignKey:PaymentID;references:ID"`
}

func (CheckIn) TableName() string {
	return "check_ins"
}
