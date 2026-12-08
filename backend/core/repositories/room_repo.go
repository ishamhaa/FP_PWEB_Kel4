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

type RoomRepo struct {
	db *gorm.DB
}

func NewRoomRepo(db *gorm.DB) *RoomRepo {
	return &RoomRepo{db: db}
}

func (r *RoomRepo) Create(rm *entities.Room) error {
	return r.db.Create(rm).Error
}

func (r *RoomRepo) FindAll(limit, page int, categoryName string) ([]entities.Room, int64, error) {
	rooms := []entities.Room{}
	var total int64

	query := r.db.Model(&entities.Room{})

	if categoryName != "" {
		query = query.
			Joins("JOIN categories ON categories.id = rooms.category_id").
			Where("categories.name ILIKE ?", categoryName+"%")
	}

	// Count total data berdasarkan filter menggunakan gorm.session
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := query.
		Session(&gorm.Session{}).
		Order("rooms.id DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Preload("Category").
		Find(&rooms).Error

	if err != nil {
		return nil, 0, err
	}

	return rooms, total, nil
}

func (r *RoomRepo) FindByID(id uuid.UUID) (*entities.Room, error) {
	var room entities.Room
	err := r.db.Where("id = ?", id).Preload("Category").First(&room).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return &room, nil
}

func (r *RoomRepo) FindByCategoryName(categoryName string) ([]entities.Room, int64, error) {
	rooms := []entities.Room{}
	var total int64

	query := r.db.
		Model(&entities.Room{}).
		Joins("JOIN categories ON categories.id = rooms.categories_id").
		Where("categories.name = ?", categoryName)

	err := query.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = query.Order("rooms.room_number ASC").Find(&rooms).Error

	if err != nil {
		return nil, 0, err
	}

	if len(rooms) == 0 {
		return nil, 0, models.ErrNotFound
	}

	return rooms, total, nil
}

func (r *RoomRepo) FindByRoomNumber(roomNumber int) (*entities.Room, error) {
	var room entities.Room
	err := r.db.Where("room_number = ?", roomNumber).Preload("Category").First(&room).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &room, nil
}

func (r *RoomRepo) Replace(id uuid.UUID, data *entities.Room) (*entities.Room, error) {
	var room entities.Room
	resp := r.db.Model(&room).Clauses(clause.Returning{}).Where("id = ?", id).Omit("id", "created_at").Updates(data)
	if resp.Error != nil {
		return nil, resp.Error
	}

	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &room, nil
}

func (r *RoomRepo) Delete(id uuid.UUID) (*entities.Room, error) {
	var room entities.Room

	// Ambil room beserta category sebelum dihapus.
	if err := r.db.
		Preload("Category").
		First(&room, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	// Soft delete room.
	resp := r.db.Clauses(clause.Returning{}).Delete(&room)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &room, nil
}
