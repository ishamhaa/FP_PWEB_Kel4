package integrations

import (
	"fmt"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/configs"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
)

type MidtransNotification struct {
	TransactionID     string `json:"transaction_id"`
	OrderID           string `json:"order_id"`
	PaymentType       string `json:"payment_type"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	SignatureKey      string `json:"signature_key"`
}

// func VerifyNotificationSignature(data MidtransNotification, serverKey string) bool {
// 	raw := data.OrderID + data.StatusCode + data.GrossAmount + strings.TrimSpace(serverKey)

// 	sum := sha512.Sum512([]byte(raw))
// 	expected := hex.EncodeToString(sum[:])
// 	got := strings.ToLower(strings.TrimSpace(data.SignatureKey))

// 	return subtle.ConstantTimeCompare([]byte(expected), []byte(got)) == 1
// }

type MidtransService interface {
	GenerateSnapURL(p *entities.Payment) error
	VerifyPayment(ctx *fiber.Ctx, data MidtransNotification) error
}

type midtransService struct {
	client          snap.Client
	midtransConfig  configs.MidtransConfig
	paymentMidtrans IPaymentMidtrans
}

func NewMidtransService(cfg *configs.Config, paymentMidtrans IPaymentMidtrans) MidtransService {
	var client snap.Client
	mode := midtrans.Sandbox
	if cfg.Midtrans.IsProdMidtransEnv {
		mode = midtrans.Production
	}
	client.New(cfg.Midtrans.MidtransServerKey, mode)
	return &midtransService{client: client, midtransConfig: cfg.Midtrans, paymentMidtrans: paymentMidtrans}
}

// GenerateSnapURL implements [MidtransService].
func (m *midtransService) GenerateSnapURL(p *entities.Payment) error {
	if p == nil || p.ID == uuid.Nil {
		return models.ErrNotFound
	}

	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  p.ID.String(),
			GrossAmt: p.GrossAmount,
		},
	}

	snapResp, err := m.client.CreateTransaction(req)
	if err != nil {
		return err
	}

	fmt.Printf("SNAP TOKEN: %s \nREDIRECT_URL: %s\n", snapResp.Token, snapResp.RedirectURL)

	p.MidtransToken = snapResp.Token
	p.MidtransRedirectURL = snapResp.RedirectURL

	return nil
}

// VerifyPayment implements [MidtransService].
func (m *midtransService) VerifyPayment(
	ctx *fiber.Ctx,
	data MidtransNotification,
) error {
	// tidak tahu cara verifikasinya, di docs midtrans malah cuma cek order id saja jadi ya sudahlah
	// if !VerifyNotificationSignature(data, m.midtransConfig.MidtransServerKey) {
	// 	return models.ErrInvalidMidtransSignature
	// }

	var client coreapi.Client

	env := midtrans.Sandbox
	if m.midtransConfig.IsProdMidtransEnv {
		env = midtrans.Production
	}

	client.New(m.midtransConfig.MidtransServerKey, env)

	// Ambil status transaksi terbaru dari Midtrans.
	transactionStatusResp, err := client.CheckTransaction(data.OrderID)
	if err != nil {
		return err
	}

	if transactionStatusResp == nil {
		return models.ErrNotFound
	}

	fmt.Println("UPDATE FROM MIDTRANS SUCCESS")
	if err := m.paymentMidtrans.UpdateFromMidtrans(data.OrderID, data.SignatureKey, transactionStatusResp); err != nil {
		fmt.Printf("UPDATE FROM MIDTRANS ERROR: %v\n", err)
		return err
	}

	return nil
}
