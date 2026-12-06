package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/database"
	"github.com/google/uuid"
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
	Categories []struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	} `json:"categories"`
	Rooms []struct {
		RoomNumber   int    `json:"room_number"`
		Description  string `json:"description"`
		RoomStatus   string `json:"room_status"`
		PricePerDay  int    `json:"price_per_day"`
		CategoryName string `json:"category_name"`
	} `json:"rooms"`
	Payments []struct {
		MidtransPaymentID    *string    `json:"midtrans_payment_id"`
		MidtransSignatureKey *string    `json:"midtrans_signature_key"`
		PaymentType          *string    `json:"payment_type"`
		GrossAmount          int        `json:"gross_amount"`
		Status               string     `json:"status"`
		PaidAt               *time.Time `json:"paid_at"`
	} `json:"payments"`
	CheckIns []struct {
		Name                string  `json:"name"`
		Note                *string `json:"note"`
		ReservationDuration int     `json:"reservation_duration"`
		Username            string  `json:"username"`
		RoomNumber          int     `json:"room_number"`
		PaymentIndex        int     `json:"payment_index"`
	} `json:"check_ins"`
	CheckOuts []struct {
		Note       *string `json:"note"`
		RoomNumber int     `json:"room_number"`
	} `json:"check_outs"`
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

	userIDs := make(map[string]uuid.UUID)

	for _, u := range data.Users {
		var existing entities.User
		err := db.Where("username = ? OR email = ?", u.Username, u.Email).First(&existing).Error
		if err == nil {
			userIDs[u.Username] = existing.ID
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

		user := entities.User{
			Username: u.Username,
			Email:    u.Email,
			Role:     u.Role,
			Password: string(hash),
		}
		if err := db.Create(&user).Error; err != nil {
			log.Fatalf("buat user %q: %v", u.Username, err)
		}

		userIDs[u.Username] = user.ID
		log.Printf("user %q (%s) dibuat", u.Username, u.Role)
	}

	categoryIDs := make(map[string]uuid.UUID)

	for _, c := range data.Categories {
		var existing entities.Category
		err := db.Where("name = ?", c.Name).First(&existing).Error
		if err == nil {
			categoryIDs[c.Name] = existing.ID
			log.Printf("lewati category %q (sudah ada)", c.Name)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Fatalf("cek category %q: %v", c.Name, err)
		}

		cat := entities.Category{
			Name:        c.Name,
			Description: c.Description,
		}
		if err := db.Create(&cat).Error; err != nil {
			log.Fatalf("buat category %q: %v", c.Name, err)
		}

		categoryIDs[c.Name] = cat.ID
		log.Printf("category %q dibuat", c.Name)
	}

	roomIDs := make(map[int]uuid.UUID)

	for _, r := range data.Rooms {
		catID, ok := categoryIDs[r.CategoryName]
		if !ok {
			var cat entities.Category
			if err := db.Where("name = ?", r.CategoryName).First(&cat).Error; err != nil {
				log.Fatalf("kategori %q tidak ditemukan untuk room %d: %v", r.CategoryName, r.RoomNumber, err)
			}
			catID = cat.ID
			categoryIDs[r.CategoryName] = catID
		}

		var existing entities.Room
		err := db.Where("room_number = ?", r.RoomNumber).First(&existing).Error
		if err == nil {
			roomIDs[r.RoomNumber] = existing.ID
			log.Printf("lewati room %d (sudah ada)", r.RoomNumber)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Fatalf("cek room %d: %v", r.RoomNumber, err)
		}

		room := entities.Room{
			RoomNumber:   r.RoomNumber,
			Description:  r.Description,
			RoomStatus:   r.RoomStatus,
			PricePerDay:  r.PricePerDay,
			CategoriesID: catID,
		}
		if err := db.Create(&room).Error; err != nil {
			log.Fatalf("buat room %d: %v", r.RoomNumber, err)
		}

		roomIDs[r.RoomNumber] = room.ID
		log.Printf("room %d (%s) dibuat", r.RoomNumber, r.CategoryName)
	}

	paymentIDs := make([]uuid.UUID, 0, len(data.Payments))

	for i, p := range data.Payments {
		if p.MidtransPaymentID != nil && *p.MidtransPaymentID != "" {
			var existing entities.Payment
			err := db.Where("midtrans_payment_id = ?", *p.MidtransPaymentID).First(&existing).Error
			if err == nil {
				paymentIDs = append(paymentIDs, existing.ID)
				log.Printf("lewati payment #%d (%s) (sudah ada)", i, *p.MidtransPaymentID)
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				log.Fatalf("cek payment #%d: %v", i, err)
			}
		}

		payment := entities.Payment{
			MidtransPaymentID:    p.MidtransPaymentID,
			MidtransSignatureKey: p.MidtransSignatureKey,
			PaymentType:          p.PaymentType,
			GrossAmount:          p.GrossAmount,
			Status:               p.Status,
			PaidAt:               p.PaidAt,
		}
		if err := db.Create(&payment).Error; err != nil {
			log.Fatalf("buat payment #%d: %v", i, err)
		}

		paymentIDs = append(paymentIDs, payment.ID)
		log.Printf("payment #%d dibuat (status: %s)", i, p.Status)
	}

	for _, ci := range data.CheckIns {
		userID, ok := userIDs[ci.Username]
		if !ok {
			var u entities.User
			if err := db.Where("username = ?", ci.Username).First(&u).Error; err != nil {
				log.Fatalf("user %q tidak ditemukan untuk check_in %q: %v", ci.Username, ci.Name, err)
			}
			userID = u.ID
			userIDs[ci.Username] = userID
		}

		roomID, ok := roomIDs[ci.RoomNumber]
		if !ok {
			var rm entities.Room
			if err := db.Where("room_number = ?", ci.RoomNumber).First(&rm).Error; err != nil {
				log.Fatalf("room %d tidak ditemukan untuk check_in %q: %v", ci.RoomNumber, ci.Name, err)
			}
			roomID = rm.ID
			roomIDs[ci.RoomNumber] = roomID
		}

		if ci.PaymentIndex < 0 || ci.PaymentIndex >= len(paymentIDs) {
			log.Fatalf("payment_index %d di luar jangkauan untuk check_in %q", ci.PaymentIndex, ci.Name)
		}
		paymentID := paymentIDs[ci.PaymentIndex]

		var existing entities.CheckIn
		err := db.Where("name = ? AND rooms_id = ? AND payments_id = ?", ci.Name, roomID, paymentID).First(&existing).Error
		if err == nil {
			log.Printf("lewati check_in %q (sudah ada)", ci.Name)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Fatalf("cek check_in %q: %v", ci.Name, err)
		}
		checkIn := entities.CheckIn{
			Name:                ci.Name,
			Note:                ci.Note,
			ReservationDuration: ci.ReservationDuration,
			UsersID:             userID,
			RoomsID:             roomID,
			PaymentsID:          paymentID,
		}
		if err := db.Create(&checkIn).Error; err != nil {
			log.Fatalf("buat check_in %q: %v", ci.Name, err)
		}
		log.Printf("check_in %q dibuat", ci.Name)
	}

	for _, co := range data.CheckOuts {
		roomID, ok := roomIDs[co.RoomNumber]
		if !ok {
			var rm entities.Room
			if err := db.Where("room_number = ?", co.RoomNumber).First(&rm).Error; err != nil {
				log.Fatalf("room %d tidak ditemukan untuk check_out: %v", co.RoomNumber, err)
			}
			roomID = rm.ID
			roomIDs[co.RoomNumber] = roomID
		}
		var existing entities.CheckOut
		err := db.Where("rooms_id = ?", roomID).First(&existing).Error
		if err == nil {
			log.Printf("lewati check_out untuk room %d (sudah ada)", co.RoomNumber)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			log.Fatalf("cek check_out untuk room %d: %v", co.RoomNumber, err)
		}
		checkOut := entities.CheckOut{
			Note:    co.Note,
			RoomsID: roomID,
		}
		if err := db.Create(&checkOut).Error; err != nil {
			log.Fatalf("buat check_out untuk room %d: %v", co.RoomNumber, err)
		}
		log.Printf("check_out untuk room %d dibuat", co.RoomNumber)
	}

	log.Println("seed selesai")
}
