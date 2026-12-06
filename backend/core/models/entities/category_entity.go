package entities

type Category struct {
	BaseEntity
	Name        string `gorm:"column:name;type:varchar(255);not null"`
	Description string `gorm:"column:description;type:text;not null"`
}

// explicitly specify table name
func (Category) TableName() string {
	return "categories"
}
