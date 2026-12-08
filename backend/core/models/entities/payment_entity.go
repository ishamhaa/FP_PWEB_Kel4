package entities

import "time"

type Payment struct {
	BaseEntity
	MidtransPaymentID    *string    `gorm:"column:midtrans_payment_id;type:varchar(255)"`
	MidtransSignatureKey *string    `gorm:"column:midtrans_signature_key;type:varchar(255)"`
	PaymentType          *string    `gorm:"column:payment_type;type:varchar(255)"`
	MidtransToken        string     `gorm:"column:midtrans_token;type:varchar(50);not null"` // is filled by backend
	MidtransRedirectURL  string     `gorm:"column:midtrans_redirect_url;type:text;not null"` // is filled by backend
	GrossAmount          int64      `gorm:"column:gross_amount;type:bigint;not null"`
	Status               string     `gorm:"type:varchar(50);not null;default:pending"` // filled by db
	PaidAt               *time.Time `gorm:"column:paid_at;type:timestamptz"`
}

func (Payment) TableName() string {
	return "payments"
}
