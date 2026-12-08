package repositories

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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

func (r *CheckInRepo) FindAll(limit, page int, paymentStatus *string) ([]entities.CheckIn, int64, error) {
	checkins := []entities.CheckIn{}
	var total int64

	query := r.db.Model(&entities.CheckIn{})

	if paymentStatus != nil {
		query = query.
			Joins("JOIN payments ON payments.id = check_ins.payment_id").
			Where("payments.status = ?", *paymentStatus)
	}

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	} else if total == 0 {
		return nil, 0, models.ErrNotFound
	}

	err = query.
		Order("check_ins.id DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Room").
		Preload("Payment").
		Preload("User").
		Find(&checkins).Error

	if err != nil {
		return nil, 0, err
	}

	if len(checkins) == 0 {
		return nil, 0, models.ErrNotFound
	}

	return checkins, total, nil
}

func (r *CheckInRepo) FindByID(id uuid.UUID) (*entities.CheckIn, error) {
	var checkin entities.CheckIn
	err := r.db.Where("id = ?", id).Preload("Room").Preload("Payment").Preload("User").First(&checkin).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &checkin, nil
}

func (r *CheckInRepo) FindByUserID(userId uuid.UUID, limit, page int, paymentStatus *string) ([]entities.CheckIn, int64, error) {
	var checkins []entities.CheckIn
	var total int64
	query := r.db.Model(&entities.CheckIn{}).Where("user_id = ?", userId)

	if paymentStatus != nil {
		query = query.
			Joins("JOIN payments ON payments.id = check_ins.payment_id").
			Where("payments.status = ?", *paymentStatus)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	} else if total == 0 {
		return nil, 0, models.ErrNotFound
	}

	err := query.Preload("Room").Preload("Payment").Preload("User").First(checkins).Error
	if err != nil {
		return nil, 0, err
	}

	if len(checkins) == 0 {
		return nil, 0, models.ErrNotFound
	}
	return checkins, total, nil
}

func (r *CheckInRepo) Delete(id uuid.UUID) (*entities.CheckIn, error) {
	var checkin entities.CheckIn
	resp := r.db.Clauses(&clause.Returning{}).Delete(&checkin, id)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &checkin, nil
}
