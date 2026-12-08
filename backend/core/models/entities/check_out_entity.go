package entities

import "github.com/google/uuid"

type CheckOut struct {
	BaseEntity
	Note     *string   `gorm:"column:note;type:text"`
	RoomsID  uuid.UUID `gorm:"column:rooms_id;type:uuid;not null"`
	DaysLate int       `gorm:"column:days_late;type:int;"`
	Room     Room      `gorm:"foreignKey:RoomsID;references:ID"`
}

func (CheckOut) TableName() string {
	return "check_outs"
}
