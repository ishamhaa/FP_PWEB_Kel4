package repositories

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type RoomRepo struct {
	db *gorm.DB
}

func NewRoomRepo(db *gorm.DB) *RoomRepo {
	return &RoomRepo{db: db}
}

func (r *RoomRepo) Create(rm *entities.Room) error {
	return r.db.Create(rm).Error
}

func (r *RoomRepo) FindAll(limit, page int) ([]entities.Room, int64, error) {
	rooms := []entities.Room{}
	var total int64
	err := r.db.Model(&entities.Room{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.Order("id DESC").Limit(limit).Offset(utils.GetOffset(limit, page)).Find(&rooms).Error
	if err != nil {
		return nil, 0, err
	}
	return rooms, total, nil
}

func (r *RoomRepo) FindByID(id uuid.UUID) (*entities.Room, error) {
	var room entities.Room
	err := r.db.Where("id = ?", id).First(&room).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &room, nil
}
