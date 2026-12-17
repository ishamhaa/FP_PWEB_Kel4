package services

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type CheckInService struct {
	repo        *repositories.CheckInRepo
	roomRepo    *repositories.RoomRepo
	paymentRepo *repositories.PaymentRepo
}

func NewCheckInService(
	repo *repositories.CheckInRepo,
	roomRepo *repositories.RoomRepo,
	paymentRepo *repositories.PaymentRepo,
) *CheckInService {
	return &CheckInService{
		repo:        repo,
		roomRepo:    roomRepo,
		paymentRepo: paymentRepo,
	}
}

func (s *CheckInService) CreateCheckIn(data dto.CheckInPayload) (*dto.CheckInResponse, error) {
	room, err := s.roomRepo.FindByID(data.RoomID)
	if err != nil {
		return nil, err
	}
	if room.RoomStatus != "available" {
		return nil, models.ErrRoomNotAvailable
	}

	if _, err := s.paymentRepo.FindByID(data.PaymentID); err != nil {
		return nil, err
	}

	used, err := s.repo.ExistsByPaymentID(data.PaymentID)
	if err != nil {
		return nil, err
	}
	if used {
		return nil, models.ErrDuplicateValue("payment_id")
	}

	checkIn := maps.CheckInDtoToEntity(&data)
	if err := s.repo.Create(checkIn); err != nil {
		return nil, err
	}

	created, err := s.repo.FindByID(checkIn.ID)
	if err != nil {
		return nil, err
	}
	return maps.CheckInEntityToDto(created), nil
}

func resolvePaymentStatusFilter(params dto.CheckInQueryParams) *string {
	if params.PaymentStatus != nil && *params.PaymentStatus != "" {
		return params.PaymentStatus
	}
	if params.Status != nil && *params.Status != "" {
		return params.Status
	}
	return nil
}

func (s *CheckInService) GetCheckIn(params dto.CheckInQueryParams) ([]dto.CheckInResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	statusFilter := resolvePaymentStatusFilter(params)
	c, total, err := s.repo.FindAll(limit, page, statusFilter, params.Category)
	if err != nil {
		return nil, nil, err
	}

	checkIns := make([]dto.CheckInResponse, 0, len(c))
	for i := range c {
		checkIns = append(checkIns, *maps.CheckInEntityToDto(&c[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return checkIns, meta, nil
}

func (s *CheckInService) GetMyCheckIn(id uuid.UUID, params dto.CheckInQueryParams) ([]dto.CheckInResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	statusFilter := resolvePaymentStatusFilter(params)
	c, total, err := s.repo.FindByUserID(id, limit, page, statusFilter, params.Category)
	if err != nil {
		return nil, nil, err
	}

	checkIns := make([]dto.CheckInResponse, 0, len(c))
	for i := range c {
		checkIns = append(checkIns, *maps.CheckInEntityToDto(&c[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return checkIns, meta, nil
}

func (s *CheckInService) GetCheckInByID(id uuid.UUID) (*dto.CheckInResponse, error) {
	c, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.CheckInEntityToDto(c), nil
}

func (s *CheckInService) GetMyCheckInByID(id, userID uuid.UUID) (*dto.CheckInResponse, error) {
	c, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	if c.UserID != userID {
		return nil, models.ErrForbidden
	}
	return maps.CheckInEntityToDto(c), nil
}

func (s *CheckInService) DeleteCheckIn(
	id uuid.UUID,
) (*dto.CheckInResponse, error) {
	checkIn, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}

	return maps.CheckInEntityToDto(checkIn), nil
}
