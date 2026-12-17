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

type UserRepo struct {
	db *gorm.DB
}

func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

func (r *UserRepo) Create(u *entities.User) error {
	return r.db.Create(u).Error
}

func (r *UserRepo) FindAll(limit, page int) ([]entities.User, int64, error) {
	users := []entities.User{}
	var total int64
	if err := r.db.Model(&entities.User{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Order("created_at DESC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *UserRepo) FindByID(id uuid.UUID) (*entities.User, error) {
	var user entities.User

	err := r.db.Where("id = ?", id).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (r *UserRepo) FindByEmailOrUsername(identity string) (*entities.User, error) {
	var user entities.User

	err := r.db.Where(
		"email = ? OR username = ?",
		identity,
		identity,
	).First(&user).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (r *UserRepo) Replace(id uuid.UUID, data *entities.User) (*entities.User, error) {
	var user entities.User
	resp := r.db.Model(&user).
		Clauses(clause.Returning{}).
		Where("id = ?", id).
		Omit("id", "created_at").
		Updates(data)
	if resp.Error != nil {
		return nil, resp.Error
	}

	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}

	return &user, nil
}

func (r *UserRepo) Delete(id uuid.UUID) (*entities.User, error) {
	var user entities.User
	if err := r.db.First(&user, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	resp := r.db.Delete(&user)
	if resp.Error != nil {
		return nil, resp.Error
	}

	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}

	return &user, nil
}
