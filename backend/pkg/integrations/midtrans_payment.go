package integrations

import (
	"fmt"
	"time"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/repositories"
	"github.com/google/uuid"
	"github.com/midtrans/midtrans-go/coreapi"
)

type IPaymentMidtrans interface {
	UpdateFromMidtrans(id string, signatureKey string, resp *coreapi.TransactionStatusResponse) error
}

type PaymentMidtrans struct {
	paymentRepo *repositories.PaymentRepo
}

func (pm *PaymentMidtrans) UpdateFromMidtrans(
	id string,
	signatureKey string,
	resp *coreapi.TransactionStatusResponse,
) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return err
	}

	p, err := pm.paymentRepo.FindByID(uid)
	if err != nil {
		return err
	}
	if p == nil {
		return models.ErrNotFound
	}

	p.MidtransPaymentID = &resp.TransactionID
	p.MidtransSignatureKey = &signatureKey
	p.PaymentType = &resp.PaymentType

	switch resp.TransactionStatus {
	case "capture":
		switch resp.FraudStatus {
		case "accept":
			p.Status = "success"
		case "challenge":
			p.Status = "challenge"
		}
	case "settlement":
		p.Status = "success"
	case "pending":
		p.Status = "pending"
	case "deny":
		p.Status = "deny"
	case "cancel", "expire":
		p.Status = "failure"
	}

	fmt.Printf("midtrans: status=%q fraud=%q -> p.Status=%q\n",
		resp.TransactionStatus, resp.FraudStatus, p.Status)

	if p.Status == "success" && p.PaidAt == nil {
		now := time.Now()
		p.PaidAt = &now
	}

	if _, err = pm.paymentRepo.Replace(uid, p); err != nil {
		return err
	}

	if p.Status == "success" {
		if err := pm.paymentRepo.MarkRoomOccupiedByPaymentID(uid); err != nil {
			return err
		}
	}

	return nil
}

func NewPaymentMidtrans(repo *repositories.PaymentRepo) IPaymentMidtrans {
	return &PaymentMidtrans{paymentRepo: repo}
}
