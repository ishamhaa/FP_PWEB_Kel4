
package repositories

import (
	"errors"
	"fmt"
	"math"
	"strings"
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
		var room entities.Room

		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&room, "id = ?", roomID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return models.ErrNotFound
			}
			return err
		}

		if room.RoomStatus != "occupied" {
			return fmt.Errorf(
				"%w: room is not occupied",
				models.ErrInvalidParams("id"),
			)
		}

		// Cari check-in terakhir milik pengguna dengan pembayaran sukses.
		var checkin entities.CheckIn
		if err := tx.
			Joins("JOIN payments ON payments.id = check_ins.payment_id AND payments.deleted_at IS NULL").
			Where(
				"check_ins.user_id = ? AND check_ins.room_id = ? AND payments.status = ?",
				userID,
				roomID,
				"success",
			).
			Order("check_ins.created_at DESC").
			First(&checkin).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return fmt.Errorf(
					"%w: paid check-in not found for this user and room",
					models.ErrNotFound,
				)
			}
			return err
		}

		// Pastikan check-in tersebut belum pernah di-check-out.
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

		// Hitung keterlambatan berdasarkan durasi reservasi.
		dueDate := checkin.CreatedAt.AddDate(
			0,
			0,
			checkin.ReservationDuration,
		)

		now := time.Now()
		daysLate := 0

		if now.After(dueDate) {
			daysLate = int(math.Ceil(now.Sub(dueDate).Hours() / 24))
		}

		finalNote := note

		if daysLate > 0 {
			base := ""

			if note != nil {
				base = strings.TrimSpace(*note)
			}

			if !strings.HasSuffix(base, "(terlambat)") {
				if base == "" {
					base = "(terlambat)"
				} else {
					base += " (terlambat)"
				}
			}

			finalNote = &base
		}

		checkout = entities.CheckOut{
			Note:     finalNote,
			RoomsID:  roomID,
			DaysLate: daysLate,
		}

		if err := tx.Create(&checkout).Error; err != nil {
			return err
		}

		// Kamar kembali tersedia setelah checkout berhasil.
		if err := tx.Model(&room).
			Update("room_status", "available").Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	return r.FindByID(checkout.ID)
}

func (r *CheckOutRepo) FindByID(id uuid.UUID) (*entities.CheckOut, error) {
	var checkout entities.CheckOut

	err := r.db.
		Where("id = ?", id).
		Preload("Room").
		Preload("Room.Category").
		First(&checkout).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return &checkout, nil
}

// FindByIDForUser hanya mengembalikan checkout yang berasal dari check-in terakhir pengguna tersebut.
func (r *CheckOutRepo) FindByIDForUser(
	id uuid.UUID,
	userID uuid.UUID,
) (*entities.CheckOut, error) {
	var checkout entities.CheckOut

	err := r.db.
		Where("check_outs.id = ?", id).
		Where(`(
			SELECT ci.user_id
			FROM check_ins ci
			WHERE ci.room_id = check_outs.rooms_id
				AND ci.created_at <= check_outs.created_at
				AND ci.deleted_at IS NULL
			ORDER BY ci.created_at DESC
			LIMIT 1
		) = ?`, userID).
		Preload("Room").
		Preload("Room.Category").
		First(&checkout).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return &checkout, nil
}

// FindByUserID mengambil riwayat checkout milik pengguna yang sedang login.
func (r *CheckOutRepo) FindByUserID(
	userID uuid.UUID,
	limit int,
	page int,
	category string,
) ([]entities.CheckOut, int64, error) {
	checkouts := []entities.CheckOut{}
	var total int64

	query := r.db.Model(&entities.CheckOut{}).
		Where(`(
			SELECT ci.user_id
			FROM check_ins ci
			WHERE ci.room_id = check_outs.rooms_id
				AND ci.created_at <= check_outs.created_at
				AND ci.deleted_at IS NULL
			ORDER BY ci.created_at DESC
			LIMIT 1
		) = ?`, userID)

	if category != "" {
		query = query.
			Joins("JOIN rooms ON rooms.id = check_outs.rooms_id AND rooms.deleted_at IS NULL").
			Joins("JOIN categories ON categories.id = rooms.category_id AND categories.deleted_at IS NULL").
			Where("categories.name ILIKE ?", category+"%")
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("check_outs.created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Preload("Room.Category").
		Find(&checkouts).Error

	if err != nil {
		return nil, 0, err
	}

	return checkouts, total, nil
}

// FindAll mengambil seluruh data checkout untuk admin.
func (r *CheckOutRepo) FindAll(
	limit int,
	page int,
	category string,
) ([]entities.CheckOut, int64, error) {
	checkouts := []entities.CheckOut{}
	var total int64

	query := r.db.Model(&entities.CheckOut{})

	if category != "" {
		query = query.
			Joins("JOIN rooms ON rooms.id = check_outs.rooms_id AND rooms.deleted_at IS NULL").
			Joins("JOIN categories ON categories.id = rooms.category_id AND categories.deleted_at IS NULL").
			Where("categories.name ILIKE ?", category+"%")
	}

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("check_outs.created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Preload("Room.Category").
		Find(&checkouts).Error

	if err != nil {
		return nil, 0, err
	}

	return checkouts, total, nil
}

// Delete menghapus data checkout untuk kebutuhan admin.
func (r *CheckOutRepo) Delete(id uuid.UUID) (*entities.CheckOut, error) {
	var checkout entities.CheckOut

	if err := r.db.
		Preload("Room").
		Preload("Room.Category").
		First(&checkout, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	result := r.db.Delete(&checkout)

	if result.Error != nil {
		return nil, result.Error
	}

	if result.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}

	return &checkout, nil
}
