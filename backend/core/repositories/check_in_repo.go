
package repositories

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type CheckInRepo struct {
	db *gorm.DB
}

func NewCheckInRepo(db *gorm.DB) *CheckInRepo {
	return &CheckInRepo{db: db}
}

func (r *CheckInRepo) Create(c *entities.CheckIn) error {
	return r.db.Create(c).Error
}

func (r *CheckInRepo) ExistsByPaymentID(paymentID uuid.UUID) (bool, error) {
	var total int64

	err := r.db.Model(&entities.CheckIn{}).
		Where("payment_id = ?", paymentID).
		Count(&total).Error

	return total > 0, err
}

func (r *CheckInRepo) applyFilters(
	query *gorm.DB,
	paymentStatus *string,
	category string,
) *gorm.DB {
	if paymentStatus != nil && *paymentStatus != "" {
		query = query.
			Joins("JOIN payments ON payments.id = check_ins.payment_id AND payments.deleted_at IS NULL").
			Where("payments.status = ?", *paymentStatus)
	}

	if category != "" {
		query = query.
			Joins("JOIN rooms ON rooms.id = check_ins.room_id AND rooms.deleted_at IS NULL").
			Joins("JOIN categories ON categories.id = rooms.category_id AND categories.deleted_at IS NULL").
			Where("categories.name ILIKE ?", category+"%")
	}

	return query
}

func (r *CheckInRepo) FindAll(
	limit, page int,
	paymentStatus *string,
	category string,
) ([]entities.CheckIn, int64, error) {
	checkins := []entities.CheckIn{}
	var total int64

	query := r.applyFilters(
		r.db.Model(&entities.CheckIn{}),
		paymentStatus,
		category,
	)

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("check_ins.created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Preload("Room.Category").
		Preload("Payment").
		Preload("User").
		Find(&checkins).Error

	if err != nil {
		return nil, 0, err
	}

	return checkins, total, nil
}

func (r *CheckInRepo) FindByID(id uuid.UUID) (*entities.CheckIn, error) {
	var checkin entities.CheckIn

	err := r.db.
		Where("id = ?", id).
		Preload("Room").
		Preload("Room.Category").
		Preload("Payment").
		Preload("User").
		First(&checkin).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}

		return nil, err
	}

	return &checkin, nil
}

func (r *CheckInRepo) FindByUserID(
	userID uuid.UUID,
	limit, page int,
	paymentStatus *string,
	category string,
) ([]entities.CheckIn, int64, error) {
	checkins := []entities.CheckIn{}
	var total int64

	query := r.db.Model(&entities.CheckIn{}).
		Where("check_ins.user_id = ?", userID)

	query = r.applyFilters(query, paymentStatus, category)

	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("check_ins.created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Preload("Room.Category").
		Preload("Payment").
		Preload("User").
		Find(&checkins).Error

	if err != nil {
		return nil, 0, err
	}

	return checkins, total, nil
}

func (r *CheckInRepo) Delete(id uuid.UUID) (*entities.CheckIn, error) {
	var checkin entities.CheckIn

	if err := r.db.
		Preload("Room").
		Preload("Room.Category").
		Preload("Payment").
		Preload("User").
		First(&checkin, "id = ?", id).Error; err != nil {

		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}

		return nil, err
	}

	resp := r.db.Delete(&checkin)

	if resp.Error != nil {
		return nil, resp.Error
	}

	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}

	return &checkin, nil
}
