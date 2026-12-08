package services

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type CheckInService struct {
	repo *repositories.CheckInRepo
}

func NewCheckInService(repo *repositories.CheckInRepo) *CheckInService {
	return &CheckInService{repo: repo}
}

func (s *CheckInService) CreateCheckIn(data dto.CheckInPayload) (*dto.CheckInResponse, error) {
	checkIn := maps.CheckInDtoToEntity(&data)
	err := s.repo.Create(checkIn)
	if err != nil {
		return nil, err
	}
	return maps.CheckInEntityToDto(checkIn), nil
}

// all check in
func (s *CheckInService) GetCheckIn(params dto.CheckInQueryParams) ([]dto.CheckInResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	c, total, err := s.repo.FindAll(limit, page, params.PaymentStatus)
	if err != nil {
		return nil, nil, err
	}

	checkIns := make([]dto.CheckInResponse, 0, len(c))
	for _, checkIn := range c {
		checkIns = append(checkIns, *maps.CheckInEntityToDto(&checkIn))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return checkIns, meta, nil
}

// check in by userid
func (s *CheckInService) GetMyCheckIn(id uuid.UUID, params dto.CheckInQueryParams) ([]dto.CheckInResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	c, total, err := s.repo.FindByUserID(id, limit, page, params.PaymentStatus)
	if err != nil {
		return nil, nil, err
	}
	checkIns := make([]dto.CheckInResponse, 0, len(c))
	for _, checkIn := range c {
		checkIns = append(checkIns, *maps.CheckInEntityToDto(&checkIn))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return checkIns, meta, nil
}

func (s *CheckInService) DeleteCheckIn(id uuid.UUID) (*dto.CheckInResponse, error) {
	checkin, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.CheckInEntityToDto(checkin), nil
}
