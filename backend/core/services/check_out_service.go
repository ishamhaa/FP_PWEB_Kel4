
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

func (s *CheckOutService) GetCheckOut(
	params dto.QueryParamBase,
) ([]dto.CheckOutResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)

	checkouts, total, err := s.repo.FindAll(limit, page)
	if err != nil {
		return nil, nil, err
	}

	result := make([]dto.CheckOutResponse, 0, len(checkouts))

	for _, checkout := range checkouts {
		result = append(
			result,
			*maps.CheckOutEntityToDto(&checkout),
		)
	}

	meta := maps.MetaRepo(limit, page, total, params)

	return result, meta, nil
}
