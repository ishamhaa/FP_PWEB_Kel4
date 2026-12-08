package services

import (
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
	// will be generated from midtrans later
	// fakeToken, err := utils.FakeToken(36)
	// if err != nil {
	// 	return nil, err
	// }
	// fakeURL, err := utils.FakeToken(255)
	// if err != nil {
	// 	return nil, err
	// }
	payment := maps.PaymentDtoToEntity(&data, nil, nil)
	payment.ID = uuid.New()
	err := s.midtrans.GenerateSnapURL(payment)
	if err != nil {
		return nil, err
	}
	err = s.repo.Create(payment)
	if err != nil {
		return nil, err
	}
	return maps.PaymentEntityToDto(payment), nil

}

func (s *PaymentService) GetPayment(params dto.QueryParamBase) ([]dto.PaymentResponse, *dto.MetaRepo, error) {
	var total int64
	page, limit := utils.PageAndLimit(params.Page, params.Limit)
	p, total, err := s.repo.FindAll(limit, page)
	if err != nil {
		return nil, nil, err
	}

	payments := make([]dto.PaymentResponse, 0, len(p))
	for _, payment := range p {
		payments = append(payments, *maps.PaymentEntityToDto(&payment))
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

// TODO
// hanya dari sisi midtrans saja nanti
func (s *PaymentService) UpdatePayment(id uuid.UUID, data dto.PaymentPayload) (*dto.PaymentResponse, error) {
	p := maps.PaymentDtoToEntity(&data, nil, nil)
	payment, err := s.repo.Replace(id, p)
	if err != nil {
		return nil, err
	}
	return maps.PaymentEntityToDto(payment), nil
}

func (s *PaymentService) DeletePayment(id uuid.UUID) (*dto.PaymentResponse, error) {
	payment, err := s.repo.Delete(id)
	if err != nil {
		return nil, err
	}
	return maps.PaymentEntityToDto(payment), err
}
