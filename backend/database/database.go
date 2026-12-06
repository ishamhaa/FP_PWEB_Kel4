package database

import (
	"fmt"
	"log"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg *configs.Config) *gorm.DB {
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User, cfg.Database.Password, cfg.Database.Name, cfg.Database.SSLMode, cfg.Database.Timezone,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to fetch sql.DB: %v", err)
	}

	sqlDB.SetMaxOpenConns(25)                  // limit connection to database up to 25 database transaction
	sqlDB.SetMaxIdleConns(10)                  // idle open connection count
	sqlDB.SetConnMaxIdleTime(30 * time.Minute) // idle open connection lifetime 30 mins

	log.Println("database connected")
	return db
}
