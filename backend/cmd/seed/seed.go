package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"log"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/database"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

//go:embed seed.json
var seedJSON []byte

type SeedData struct {
	Users []struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Role     string `json:"role"`
		Password string `json:"password"`
	} `json:"users"`
}

func main() {
	cfg, err := configs.Load()
	if err != nil {
		log.Fatal("could not load configuration")
	}
	db := database.Connect(cfg)
	var data SeedData
	if err := json.Unmarshal(seedJSON, &data); err != nil {
		log.Fatalf("seed.json tidak valid: %v", err)
	}

	for _, u := range data.Users {
		var existing entities.User
		err := db.Where("username = ? OR email = ?", u.Username, u.Email).First(&existing).Error
		if err == nil {
			log.Printf("lewati user %q (sudah ada)", u.Username)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Fatalf("cek user %q: %v", u.Username, err)
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			log.Fatalf("hash password %q: %v", u.Username, err)
		}
		user := entities.User{Username: u.Username, Email: u.Email, Role: u.Role, Password: string(hash)}
		if err := db.Create(&user).Error; err != nil {
			log.Fatalf("buat user %q: %v", u.Username, err)
		}
		log.Printf("user %q (%s) dibuat", u.Username, u.Role)
	}
	log.Println("seed selesai")
}
