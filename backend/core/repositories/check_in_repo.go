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

func (r *CheckInRepo) FindAll(limit, page int) ([]entities.CheckIn, int64, error) {
	checkins := []entities.CheckIn{}
	var total int64
	err := r.db.Model(&entities.CheckIn{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}
	err = r.db.Order("id DESC").Limit(limit).Offset(utils.GetOffset(limit, page)).Preload("Room").Preload("Payment").Preload("User").Find(&checkins).Error
	if err != nil {
		return nil, 0, err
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
