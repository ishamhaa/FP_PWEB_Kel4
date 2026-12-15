package services

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type CategoryService struct {
	repo *repositories.CategoryRepo
}

func NewCategoryService(repo *repositories.CategoryRepo) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) NewCategory(data dto.CategoryPayload) (*dto.CategoryResponse, error) {
	// nama kategori tidak boleh kembar
	_, err := s.repo.FindByName(data.Name)
	if err == nil {
		return nil, models.ErrDuplicateValue("name")
	}
	if !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	category := maps.CategoryDtoToEntity(&data)
	if err := s.repo.Create(category); err != nil {
		return nil, err
	}
	return maps.CategoryEntityToDto(category), nil
}

func (s *CategoryService) GetCategory(params dto.QueryParamBase) ([]dto.CategoryResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	c, total, err := s.repo.FindAll(limit, page)
	if err != nil {
		return nil, nil, err
	}

	categories := make([]dto.CategoryResponse, 0, len(c))
	for i := range c {
		categories = append(categories, *maps.CategoryEntityToDto(&c[i]))
	}

	meta := maps.MetaRepo(limit, page, total, params)
	return categories, meta, nil
}

func (s *CategoryService) GetCategoryByID(id uuid.UUID) (*dto.CategoryResponse, error) {
	category, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.CategoryEntityToDto(category), nil
}

func (s *CategoryService) UpdateCategory(id uuid.UUID, data dto.CategoryPayload) (*dto.CategoryResponse, error) {
	// boleh pakai nama yang sama dengan dirinya sendiri, tapi tidak dengan kategori lain
	existing, err := s.repo.FindByName(data.Name)
	if err == nil && existing.ID != id {
		return nil, models.ErrDuplicateValue("name")
	}
	if err != nil && !errors.Is(err, models.ErrNotFound) {
		return nil, err
	}

	category := maps.CategoryDtoToEntity(&data)
	updated, err := s.repo.Replace(id, category)
	if err != nil {
		return nil, err
	}
	return maps.CategoryEntityToDto(updated), nil
}

func (s *CategoryService) DeleteCategory(id uuid.UUID) (*dto.CategoryResponse, error) {

	total, err := s.repo.CountRooms(id)
	if err != nil {
		return nil, err
	}
	if total > 0 {
		return nil, models.ErrInUseBy("rooms")
	}

	deleted, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.CategoryEntityToDto(deleted), nil
}
