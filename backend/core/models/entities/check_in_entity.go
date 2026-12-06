package entities

import "github.com/google/uuid"

type CheckIn struct {
	BaseEntity
	Name                string    `gorm:"column:name;type:varchar(255);not null"`
	Note                *string   `gorm:"column:note;type:text"`
	ReservationDuration int       `gorm:"column:reservation_duration;type:int;not null"`
	UsersID             uuid.UUID `gorm:"column:users_id;type:uuid;not null"`
	RoomsID             uuid.UUID `gorm:"column:rooms_id;type:uuid;not null"`
	PaymentsID          uuid.UUID `gorm:"column:payments_id;type:uuid;not null"`
	User                User      `gorm:"foreignKey:UsersID;references:ID"`
	Room                Room      `gorm:"foreignKey:RoomsID;references:ID"`
	Payment             Payment   `gorm:"foreignKey:PaymentsID;references:ID"`
}

func (CheckIn) TableName() string {
	return "check_ins"
}
