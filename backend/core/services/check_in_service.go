
package services

import (
	"fmt"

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
		repo:         repo,
		roomRepo:     roomRepo,
		paymentRepo: paymentRepo,
	}
}

func (s *CheckInService) CreateCheckIn(
	data dto.CheckInPayload,
) (*dto.CheckInResponse, error) {
	// Validate room availability.
	room, err := s.roomRepo.FindByID(data.RoomID)
	if err != nil {
		return nil, err
	}

	if room.RoomStatus != "available" {
		return nil, fmt.Errorf("%w: room is not available", models.ErrInUse)
	}

	// Validate payment existence.
	if _, err := s.paymentRepo.FindByID(data.PaymentID); err != nil {
		return nil, err
	}

	// Prevent payment from being used more than once.
	used, err := s.repo.ExistsByPaymentID(data.PaymentID)
	if err != nil {
		return nil, err
	}

	if used {
		return nil, models.ErrDuplicateValue("payment_id")
	}

	// Create check-in.
	checkIn := maps.CheckInDtoToEntity(&data)

	if err := s.repo.Create(checkIn); err != nil {
		return nil, err
	}

	// Fetch created check-in with its relations.
	created, err := s.repo.FindByID(checkIn.ID)
	if err != nil {
		return nil, err
	}

	return maps.CheckInEntityToDto(created), nil
}

func (s *CheckInService) GetCheckIn(
	params dto.CheckInQueryParams,
) ([]dto.CheckInResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)

	checkIns, total, err := s.repo.FindAll(
		limit,
		page,
		params.PaymentStatus,
		"",
	)
	if err != nil {
		return nil, nil, err
	}

	result := make([]dto.CheckInResponse, 0, len(checkIns))

	for i := range checkIns {
		result = append(result, *maps.CheckInEntityToDto(&checkIns[i]))
	}

	meta := maps.MetaRepo(limit, page, total, params)

	return result, meta, nil
}

func (s *CheckInService) GetMyCheckIn(
	userID uuid.UUID,
	params dto.CheckInQueryParams,
) ([]dto.CheckInResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)

	checkIns, total, err := s.repo.FindByUserID(
		userID,
		limit,
		page,
		params.PaymentStatus,
		"",
	)
	if err != nil {
		return nil, nil, err
	}

	result := make([]dto.CheckInResponse, 0, len(checkIns))

	for i := range checkIns {
		result = append(result, *maps.CheckInEntityToDto(&checkIns[i]))
	}

	meta := maps.MetaRepo(limit, page, total, params)

	return result, meta, nil
}

func (s *CheckInService) GetCheckInByID(
	id uuid.UUID,
) (*dto.CheckInResponse, error) {
	checkIn, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	return maps.CheckInEntityToDto(checkIn), nil
}

func (s *CheckInService) GetMyCheckInByID(
	id uuid.UUID,
	userID uuid.UUID,
) (*dto.CheckInResponse, error) {
	checkIn, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Do not expose another user's reservation.
	if checkIn.UserID != userID {
		return nil, models.ErrNotFound
	}

	return maps.CheckInEntityToDto(checkIn), nil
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
