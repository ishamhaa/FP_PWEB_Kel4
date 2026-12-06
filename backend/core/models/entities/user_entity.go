package entities

type User struct {
	BaseEntity

	Username string `gorm:"column:username;type:varchar(150);not null"`
	Email    string `gorm:"column:email;type:varchar(255);not null"`
	NoTelp   string `gorm:"column:no_telp;type:varchar(32);not null"`
	Password string `gorm:"column:password;type:varchar(255);not null"`
	Role     string `gorm:"role;type:varchar(50);not null"`
}

// explicitly specify table name
func (User) TableName() string {
	return "users"
}
