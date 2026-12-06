package entities

import "time"

type Payment struct {
	BaseEntity
	MidtransPaymentID    *string    `gorm:"column:midtrans_payment_id;type:varchar(255)"`
	MidtransSignatureKey *string    `gorm:"column:midtrans_signature_key;type:varchar(255)"`
	PaymentType          *string    `gorm:"column:payment_type;type:varchar(255)"`
	MidtransToken        string     `gorm:"column:midtrans_token;type:varchar(50);not null"`
	GrossAmount          int        `gorm:"column:gross_amount;type:int;not null"`
	Status               string     `gorm:"column:status;type:varchar(50);not null"`
	PaidAt               *time.Time `gorm:"column:paid_at;type:timestamptz"`
}

func (Payment) TableName() string {
	return "payments"
}
