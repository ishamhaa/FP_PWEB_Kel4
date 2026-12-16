package services

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/maps"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/integrations"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
)

type PaymentService struct {
	repo     *repositories.PaymentRepo
	midtrans integrations.MidtransService
}

func NewPaymentService(repo *repositories.PaymentRepo, midtrans integrations.MidtransService) *PaymentService {
	return &PaymentService{repo: repo, midtrans: midtrans}
}

func (s *PaymentService) CreatePayment(data dto.PaymentPayload) (*dto.PaymentResponse, error) {
	payment := maps.PaymentDtoToEntity(&data, nil, nil)
	payment.ID = uuid.New()
	if err := s.midtrans.GenerateSnapURL(payment); err != nil {
		return nil, err
	}
	if err := s.repo.Create(payment); err != nil {
		return nil, err
	}
	return maps.PaymentEntityToDto(payment), nil
}

func (s *PaymentService) GetPayment(params dto.QueryParamBase) ([]dto.PaymentResponse, *dto.MetaRepo, error) {
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	p, total, err := s.repo.FindAll(limit, page)
	if err != nil {
		return nil, nil, err
	}

	payments := make([]dto.PaymentResponse, 0, len(p))
	for i := range p {
		payments = append(payments, *maps.PaymentEntityToDto(&p[i]))
	}
	meta := maps.MetaRepo(limit, page, total, params)
	return payments, meta, nil
}

func (s *PaymentService) GetPaymentByID(id uuid.UUID) (*dto.PaymentResponse, error) {
	payment, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}
	return maps.PaymentEntityToDto(payment), nil
}

func (s *PaymentService) DeletePayment(id uuid.UUID) (*dto.PaymentResponse, error) {
	count, err := s.repo.CountCheckIns(id)
	if err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, models.ErrInUseBy("check_ins")
	}

	payment, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.PaymentEntityToDto(payment), nil
}
