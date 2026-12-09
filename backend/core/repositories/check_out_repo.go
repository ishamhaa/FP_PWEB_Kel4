
package repositories

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type CheckOutRepo struct {
	db *gorm.DB
}

func NewCheckOutRepo(db *gorm.DB) *CheckOutRepo {
	return &CheckOutRepo{db: db}
}

func (r *CheckOutRepo) Create(c *entities.CheckOut) error {
	return r.db.Create(c).Error
}

// CreateForUser memvalidasi reservasi dan melakukan checkout dalam satu transaksi.
func (r *CheckOutRepo) CreateForUser(
	userID uuid.UUID,
	roomID uuid.UUID,
	note *string,
) (*entities.CheckOut, error) {
	var checkout entities.CheckOut

	err := r.db.Transaction(func(tx *gorm.DB) error {
		// Ambil kamar dan kunci selama transaksi.
		var room entities.Room
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&room, "id = ?", roomID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return models.ErrNotFound
			}
			return err
		}

		// Pastikan kamar sedang ditempati.
		if room.RoomStatus != "occupied" {
			return fmt.Errorf(
				"%w: room is not occupied",
				models.ErrInvalidParams("id"),
			)
		}

		// Cari Check-in milik pengguna untuk kamar tersebut.
		var checkin entities.CheckIn
		if err := tx.Where(
			"user_id = ? AND room_id = ?",
			userID,
			roomID,
		).
			Order("created_at DESC").
			First(&checkin).Error; err != nil {

			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf(
					"%w: check-in not found for this user and room",
					models.ErrNotFound,
				)
			}
			return err
		}

		// Pastikan reservasi belum pernah di-check-out.
		var existingCheckout entities.CheckOut
		err := tx.Where(
			"rooms_id = ? AND created_at >= ?",
			roomID,
			checkin.CreatedAt,
		).First(&existingCheckout).Error

		if err == nil {
			return fmt.Errorf(
				"%w: this reservation has already been checked out",
				models.ErrDuplicate,
			)
		}

		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		// Hitung batas waktu menginap.
		dueDate := checkin.CreatedAt.AddDate(
			0,
			0,
			checkin.ReservationDuration,
		)

		now := time.Now()
		daysLate := 0

		if now.After(dueDate) {
			daysLate = int(
				math.Ceil(now.Sub(dueDate).Hours() / 24),
			)
		}

		// Buat data Check-out.
		checkout = entities.CheckOut{
			Note:     note,
			RoomsID:  roomID,
			DaysLate: daysLate,
		}

		if err := tx.Create(&checkout).Error; err != nil {
			return err
		}

		// Ubah status kamar menjadi available.
		if err := tx.Model(&room).
			Update("room_status", "available").Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Ambil kembali data Check-out beserta kamar.
	if err := r.db.
		Preload("Room").
		First(&checkout, "id = ?", checkout.ID).Error; err != nil {
		return nil, err
	}

	return &checkout, nil
}

func (r *CheckOutRepo) FindByID(id uuid.UUID) (*entities.CheckOut, error) {
	var checkout entities.CheckOut

	err := r.db.
		Where("id = ?", id).
		Preload("Room").
		First(&checkout).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return &checkout, nil
}

func (r *CheckOutRepo) FindAll(
	limit, page int,
) ([]entities.CheckOut, int64, error) {
	checkouts := []entities.CheckOut{}
	var total int64

	query := r.db.Model(&entities.CheckOut{})

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Order("check_outs.id DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Find(&checkouts).Error

	if err != nil {
		return nil, 0, err
	}

	return checkouts, total, nil
}
