
package services

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type CheckOutService struct {
	repo *repositories.CheckOutRepo
}

func NewCheckOutService(repo *repositories.CheckOutRepo) *CheckOutService {
	return &CheckOutService{repo: repo}
}

func (s *CheckOutService) CreateCheckOut(
	userID uuid.UUID,
	data dto.CheckOutPayload,
) (*dto.CheckOutResponse, error) {
	checkout, err := s.repo.CreateForUser(
		userID,
		data.RoomsID,
		data.Note,
	)
	if err != nil {
		return nil, err
	}

	return maps.CheckOutEntityToDto(checkout), nil
}

// GetCheckOut mengambil seluruh riwayat checkout untuk admin.
func (s *CheckOutService) GetCheckOut(
	params dto.RoomQueryParams,
) ([]dto.CheckOutResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)

	checkouts, total, err := s.repo.FindAll(
		limit,
		page,
		params.Category,
	)
	if err != nil {
		return nil, nil, err
	}

	result := make([]dto.CheckOutResponse, 0, len(checkouts))

	for i := range checkouts {
		result = append(
			result,
			*maps.CheckOutEntityToDto(&checkouts[i]),
		)
	}

	meta := maps.MetaRepo(limit, page, total, params)

	return result, meta, nil
}

// GetMyCheckOut mengambil riwayat checkout milik pengguna yang login.
func (s *CheckOutService) GetMyCheckOut(
	userID uuid.UUID,
	params dto.RoomQueryParams,
) ([]dto.CheckOutResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)

	checkouts, total, err := s.repo.FindByUserID(
		userID,
		limit,
		page,
		params.Category,
	)
	if err != nil {
		return nil, nil, err
	}

	result := make([]dto.CheckOutResponse, 0, len(checkouts))

	for i := range checkouts {
		result = append(
			result,
			*maps.CheckOutEntityToDto(&checkouts[i]),
		)
	}

	meta := maps.MetaRepo(limit, page, total, params)

	return result, meta, nil
}

// GetCheckOutByID mengambil detail checkout untuk admin.
func (s *CheckOutService) GetCheckOutByID(
	id uuid.UUID,
) (*dto.CheckOutResponse, error) {
	checkout, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return maps.CheckOutEntityToDto(checkout), nil
}

// GetMyCheckOutByID mengambil detail checkout milik pengguna.
func (s *CheckOutService) GetMyCheckOutByID(
	id uuid.UUID,
	userID uuid.UUID,
) (*dto.CheckOutResponse, error) {
	checkout, err := s.repo.FindByIDForUser(id, userID)
	if err != nil {
		return nil, err
	}

	return maps.CheckOutEntityToDto(checkout), nil
}

// DeleteCheckOut menghapus checkout untuk admin.
func (s *CheckOutService) DeleteCheckOut(
	id uuid.UUID,
) (*dto.CheckOutResponse, error) {
	checkout, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}

	return maps.CheckOutEntityToDto(checkout), nil
}
