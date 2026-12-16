package maps

import (
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/dto"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
)

func PaymentEntityToDto(e *entities.Payment) *dto.PaymentResponse {
	if e == nil {
		return nil
	}
	var deletedAt *time.Time
	if e.DeletedAt.Valid {
		deletedAt = &e.DeletedAt.Time
	}

	return &dto.PaymentResponse{
		BaseEntityDto: dto.BaseEntityDto{
			ID:        e.ID,
			CreatedAt: e.CreatedAt,
			UpdatedAt: e.UpdatedAt,
			DeletedAt: deletedAt,
		},
		MidtransPaymentID:    e.MidtransPaymentID,
		MidtransSignatureKey: e.MidtransSignatureKey,
		MidtransToken:        e.MidtransToken,
		MidtransRedirectURL:  e.MidtransRedirectURL,
		PaymentType:          e.PaymentType,
		GrossAmount:          e.GrossAmount,
		Status:               e.Status,
		PaidAt:               e.PaidAt,
	}
}

func PaymentDtoToEntity(d *dto.PaymentPayload, token *string, redirectUrl *string) *entities.Payment {
	tok := ""
	rUrl := ""
	if token != nil {
		tok = *token
	}
	if redirectUrl != nil {
		rUrl = *redirectUrl
	}
	return &entities.Payment{
		MidtransToken:       tok,
		GrossAmount:         d.GrossAmount * int64(d.ReservationDuration),
		MidtransRedirectURL: rUrl,
	}
}
