package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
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

type SeedUser struct {
	Username string `json:"username"`
	Email    string `json:"email"`
	Role     string `json:"role"`
	Password string `json:"password"`
	NoTelp   string `json:"no_telp"`
}

type SeedCategory struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type SeedRoom struct {
	RoomNumber   int    `json:"room_number"`
	Description  string `json:"description"`
	RoomStatus   string `json:"room_status"`
	PricePerDay  int    `json:"price_per_day"`
	ThumbnailUrl string `json:"thumbnail_url"`
	CategoryName string `json:"category_name"`
}

type SeedPayment struct {
	MidtransPaymentID    *string    `json:"midtrans_payment_id"`
	MidtransSignatureKey *string    `json:"midtrans_signature_key"`
	PaymentType          *string    `json:"payment_type"`
	GrossAmount          int64      `json:"gross_amount"`
	MidtransToken        string     `json:"midtrans_token"`
	Status               string     `json:"status"`
	PaidAt               *time.Time `json:"paid_at"`
}

type SeedCheckIn struct {
	Name                string  `json:"name"`
	Note                *string `json:"note"`
	ReservationDuration int     `json:"reservation_duration"`
	Username            string  `json:"username"`
	RoomNumber          int     `json:"room_number"`
	PaymentIndex        int     `json:"payment_index"`
}

type SeedCheckOut struct {
	Note       *string `json:"note"`
	RoomNumber int     `json:"room_number"`
	DaysLate   int     `json:"days_late"`
}

type SeedData struct {
	Users      []SeedUser     `json:"users"`
	Categories []SeedCategory `json:"categories"`
	Rooms      []SeedRoom     `json:"rooms"`
	Payments   []SeedPayment  `json:"payments"`
	CheckIns   []SeedCheckIn  `json:"check_ins"`
	CheckOuts  []SeedCheckOut `json:"check_outs"`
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

	userIDs, err := seedUsers(db, data.Users)
	if err != nil {
		log.Fatalf("seed users gagal: %v", err)
	}

	categoryIDs, err := seedCategories(db, data.Categories)
	if err != nil {
		log.Fatalf("seed categories gagal: %v", err)
	}

	roomIDs, err := seedRooms(db, data.Rooms, categoryIDs)
	if err != nil {
		log.Fatalf("seed rooms gagal: %v", err)
	}

	paymentIDs, err := seedPayments(db, data.Payments)
	if err != nil {
		log.Fatalf("seed payments gagal: %v", err)
	}

	if err := seedCheckIns(db, data.CheckIns, userIDs, roomIDs, paymentIDs); err != nil {
		log.Fatalf("seed check_ins gagal: %v", err)
	}

	if err := seedCheckOuts(db, data.CheckOuts, roomIDs); err != nil {
		log.Fatalf("seed check_outs gagal: %v", err)
	}

	log.Println("seed selesai")
}

func seedUsers(db *gorm.DB, items []SeedUser) (map[string]uuid.UUID, error) {
	ids := make(map[string]uuid.UUID, len(items))
	for _, u := range items {
		var existing entities.User
		err := db.Where("username = ? OR email = ?", u.Username, u.Email).First(&existing).Error
		if err == nil {
			ids[u.Username] = existing.ID
			log.Printf("lewati user %q (sudah ada)", u.Username)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cek user %q: %w", u.Username, err)
		}

		hash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, fmt.Errorf("hash password %q: %w", u.Username, err)
		}

		user := entities.User{
			Username: u.Username,
			Email:    u.Email,
			Role:     u.Role,
			NoTelp:   u.NoTelp,
			Password: string(hash),
		}
		if err := db.Create(&user).Error; err != nil {
			return nil, fmt.Errorf("buat user %q: %w", u.Username, err)
		}

		ids[u.Username] = user.ID
		log.Printf("user %q (%s) dibuat", u.Username, u.Role)
	}
	return ids, nil
}

func seedCategories(db *gorm.DB, items []SeedCategory) (map[string]uuid.UUID, error) {
	ids := make(map[string]uuid.UUID, len(items))
	for _, c := range items {
		var existing entities.Category
		err := db.Where("name = ?", c.Name).First(&existing).Error
		if err == nil {
			ids[c.Name] = existing.ID
			log.Printf("lewati category %q (sudah ada)", c.Name)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cek category %q: %w", c.Name, err)
		}

		cat := entities.Category{
			Name:        c.Name,
			Description: c.Description,
		}
		if err := db.Create(&cat).Error; err != nil {
			return nil, fmt.Errorf("buat category %q: %w", c.Name, err)
		}

		ids[c.Name] = cat.ID
		log.Printf("category %q dibuat", c.Name)
	}
	return ids, nil
}

func seedRooms(db *gorm.DB, items []SeedRoom, categoryIDs map[string]uuid.UUID) (map[int]uuid.UUID, error) {
	ids := make(map[int]uuid.UUID, len(items))
	for _, r := range items {
		catID, ok := categoryIDs[r.CategoryName]
		if !ok {
			var cat entities.Category
			if err := db.Where("name = ?", r.CategoryName).First(&cat).Error; err != nil {
				return nil, fmt.Errorf("kategori %q tidak ditemukan untuk room %d: %w", r.CategoryName, r.RoomNumber, err)
			}
			catID = cat.ID
			categoryIDs[r.CategoryName] = catID
		}

		var existing entities.Room
		err := db.Where("room_number = ?", r.RoomNumber).First(&existing).Error
		if err == nil {
			ids[r.RoomNumber] = existing.ID
			log.Printf("lewati room %d (sudah ada)", r.RoomNumber)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("cek room %d: %w", r.RoomNumber, err)
		}

		room := entities.Room{
			RoomNumber:   r.RoomNumber,
			Description:  r.Description,
			RoomStatus:   r.RoomStatus,
			PricePerDay:  r.PricePerDay,
			ThumbnailUrl: r.ThumbnailUrl,
			CategoryID:   catID,
		}
		if err := db.Create(&room).Error; err != nil {
			return nil, fmt.Errorf("buat room %d: %w", r.RoomNumber, err)
		}

		ids[r.RoomNumber] = room.ID
		log.Printf("room %d (%s) dibuat", r.RoomNumber, r.CategoryName)
	}
	return ids, nil
}

func seedPayments(db *gorm.DB, items []SeedPayment) ([]uuid.UUID, error) {
	ids := make([]uuid.UUID, 0, len(items))
	for i, p := range items {
		if p.MidtransPaymentID != nil && *p.MidtransPaymentID != "" {
			var existing entities.Payment
			err := db.Where("midtrans_payment_id = ?", *p.MidtransPaymentID).First(&existing).Error
			if err == nil {
				ids = append(ids, existing.ID)
				log.Printf("lewati payment #%d (%s) (sudah ada)", i, *p.MidtransPaymentID)
				continue
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, fmt.Errorf("cek payment #%d: %w", i, err)
			}
		}

		payment := entities.Payment{
			MidtransPaymentID:    p.MidtransPaymentID,
			MidtransSignatureKey: p.MidtransSignatureKey,
			MidtransToken:        p.MidtransToken,
			PaymentType:          p.PaymentType,
			GrossAmount:          p.GrossAmount,
			Status:               p.Status,
			PaidAt:               p.PaidAt,
		}
		if err := db.Create(&payment).Error; err != nil {
			return nil, fmt.Errorf("buat payment #%d: %w", i, err)
		}

		ids = append(ids, payment.ID)
		log.Printf("payment #%d dibuat (status: %s)", i, p.Status)
	}
	return ids, nil
}

func seedCheckIns(
	db *gorm.DB,
	items []SeedCheckIn,
	userIDs map[string]uuid.UUID,
	roomIDs map[int]uuid.UUID,
	paymentIDs []uuid.UUID,
) error {
	for _, ci := range items {
		userID, ok := userIDs[ci.Username]
		if !ok {
			var u entities.User
			if err := db.Where("username = ?", ci.Username).First(&u).Error; err != nil {
				return fmt.Errorf("user %q tidak ditemukan untuk check_in %q: %w", ci.Username, ci.Name, err)
			}
			userID = u.ID
			userIDs[ci.Username] = userID
		}

		roomID, ok := roomIDs[ci.RoomNumber]
		if !ok {
			var rm entities.Room
			if err := db.Where("room_number = ?", ci.RoomNumber).First(&rm).Error; err != nil {
				return fmt.Errorf("room %d tidak ditemukan untuk check_in %q: %w", ci.RoomNumber, ci.Name, err)
			}
			roomID = rm.ID
			roomIDs[ci.RoomNumber] = roomID
		}

		if ci.PaymentIndex < 0 || ci.PaymentIndex >= len(paymentIDs) {
			return fmt.Errorf("payment_index %d di luar jangkauan untuk check_in %q", ci.PaymentIndex, ci.Name)
		}
		paymentID := paymentIDs[ci.PaymentIndex]

		var existing entities.CheckIn
		err := db.Where("name = ? AND rooms_id = ? AND payments_id = ?", ci.Name, roomID, paymentID).First(&existing).Error
		if err == nil {
			log.Printf("lewati check_in %q (sudah ada)", ci.Name)
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("cek check_in %q: %w", ci.Name, err)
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
			return fmt.Errorf("buat check_in %q: %w", ci.Name, err)
		}
		log.Printf("check_in %q dibuat", ci.Name)
	}
	return nil
}

func seedCheckOuts(db *gorm.DB, items []SeedCheckOut, roomIDs map[int]uuid.UUID) error {
	for _, co := range items {
		roomID, ok := roomIDs[co.RoomNumber]
		if !ok {
			var rm entities.Room
			if err := db.Where("room_number = ?", co.RoomNumber).First(&rm).Error; err != nil {
				return fmt.Errorf("room %d tidak ditemukan untuk check_out: %w", co.RoomNumber, err)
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
			return fmt.Errorf("cek check_out untuk room %d: %w", co.RoomNumber, err)
		}

		checkOut := entities.CheckOut{
			Note:     co.Note,
			RoomsID:  roomID,
			DaysLate: co.DaysLate,
		}
		if err := db.Create(&checkOut).Error; err != nil {
			return fmt.Errorf("buat check_out untuk room %d: %w", co.RoomNumber, err)
		}
		log.Printf("check_out untuk room %d dibuat", co.RoomNumber)
	}
	return nil
}
