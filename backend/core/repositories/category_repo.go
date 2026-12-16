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

type CategoryRepo struct {
	db *gorm.DB
}

func NewCategoryRepo(db *gorm.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

func (r *CategoryRepo) Create(c *entities.Category) error {
	return r.db.Create(c).Error
}

func (r *CategoryRepo) FindAll(limit, page int) ([]entities.Category, int64, error) {
	categories := []entities.Category{}
	var total int64

	if err := r.db.Model(&entities.Category{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	err := r.db.
		Order("name ASC").
		Limit(limit).
		Offset(utils.GetOffset(limit, page)).
		Find(&categories).Error
	if err != nil {
		return nil, 0, err
	}

	return categories, total, nil
}

func (r *CategoryRepo) FindByID(id uuid.UUID) (*entities.Category, error) {
	var category entities.Category
	err := r.db.Where("id = ?", id).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &category, nil
}

func (r *CategoryRepo) FindByName(name string) (*entities.Category, error) {
	var category entities.Category
	err := r.db.Where("LOWER(name) = LOWER(?)", name).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &category, nil
}

func (r *CategoryRepo) Replace(id uuid.UUID, data *entities.Category) (*entities.Category, error) {
	var category entities.Category
	resp := r.db.Model(&category).Clauses(clause.Returning{}).Where("id = ?", id).Omit("id", "created_at").Updates(data)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &category, nil
}

func (r *CategoryRepo) CountRooms(id uuid.UUID) (int64, error) {
	var total int64
	err := r.db.Model(&entities.Room{}).Where("category_id = ?", id).Count(&total).Error
	return total, err
}

func (r *CategoryRepo) Delete(id uuid.UUID) (*entities.Category, error) {
	var category entities.Category

	// ambil dulu supaya datanya bisa dikembalikan ke response
	if err := r.db.First(&category, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}

	// soft delete
	resp := r.db.Delete(&category)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &category, nil
}
