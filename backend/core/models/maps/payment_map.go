package maps

import (
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func PaymentEntityToDto(e *entities.Payment) *dto.PaymentResponse {
	return &dto.PaymentResponse{
		ID:                   e.ID,
		CreatedAt:            e.CreatedAt,
		UpdatedAt:            e.UpdatedAt,
		DeletedAt:            &e.DeletedAt.Time,
		MidtransPaymentID:    e.MidtransPaymentID,
		MidtransSignatureKey: e.MidtransSignatureKey,
		MidtransToken:        e.MidtransToken,
		PaymentType:          e.PaymentType,
		GrossAmount:          e.GrossAmount,
		Status:               e.Status,
		PaidAt:               e.PaidAt,
	}
}

func PaymentDtoToEntity(d *dto.PaymentPayload, token *string) *entities.Payment {
	tok := ""
	if token != nil {
		tok = *token
	}
	return &entities.Payment{
		MidtransToken: tok,
		GrossAmount:   d.GrossAmount * int64(d.ReservationDuration), // dikalikan resevation duration, jadi frontend tanpa matematika
	}
}
