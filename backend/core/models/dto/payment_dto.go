package dto

import "time"

type PaymentPayload struct {
	GrossAmount         int64 `json:"gross_amount" validate:"required,gt=0"` // kalo 100 persen gratis musti update dulu jadi >=0
	ReservationDuration int   `json:"reservation_duration" validate:"required,gt=0"`
}

type PaymentResponse struct {
	BaseEntityDto
	MidtransPaymentID    *string    `json:"midtrans_payment_id,omitempty"`
	MidtransSignatureKey *string    `json:"midtrans_signature_key,omitempty"`
	MidtransToken        string     `json:"midtrans_token"`
	MidtransRedirectURL  string     `json:"redirect_url"`
	PaymentType          *string    `json:"payment_type,omitempty"`
	GrossAmount          int64      `json:"gross_amount"`
	Status               string     `json:"status"`
	PaidAt               *time.Time `json:"paid_at,omitempty"`
}
