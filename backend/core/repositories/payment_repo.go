package repositories

import (
	"errors"

	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/core/models/entities"
	"github.com/ahmadfakhrulbawani2-arch/go-fiber-fullstack-simplified-template/backend/pkg/utils"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PaymentRepo struct {
	db *gorm.DB
}

func NewPaymentRepo(db *gorm.DB) *PaymentRepo {
	return &PaymentRepo{db: db}
}

func (r *PaymentRepo) Create(data *entities.Payment) error {
	return r.db.Create(data).Error
}

func (r *PaymentRepo) FindAll(limit, page int) ([]entities.Payment, int64, error) {
	payments := []entities.Payment{}
	var total int64
	err := r.db.Model(&entities.Payment{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	err = r.db.Order("id DESC").Limit(limit).Offset(utils.GetOffset(limit, page)).Find(&payments).Error
	if err != nil {
		return nil, 0, err
	}

	if len(payments) == 0 {
		return nil, 0, models.ErrNotFound
	}

	return payments, total, nil
}

func (r *PaymentRepo) FindByID(id uuid.UUID) (*entities.Payment, error) {
	var payment entities.Payment
	err := r.db.Where("id = ?", id).First(&payment).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, models.ErrNotFound
		}
		return nil, err
	}
	return &payment, nil
}

func (r *PaymentRepo) Replace(id uuid.UUID, p *entities.Payment) (*entities.Payment, error) {
	res := r.db.Model(&entities.Payment{}).
		Where("id = ?", id).
		Updates(map[string]any{
			"midtrans_payment_id":    p.MidtransPaymentID,
			"midtrans_signature_key": p.MidtransSignatureKey,
			"payment_type":           p.PaymentType,
			"status":                 p.Status,
			"paid_at":                p.PaidAt,
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return p, nil
}

func (r *PaymentRepo) Delete(id uuid.UUID) (*entities.Payment, error) {
	var payment entities.Payment
	resp := r.db.Clauses(clause.Returning{}).Delete(&payment, id)
	if resp.Error != nil {
		return nil, resp.Error
	}
	if resp.RowsAffected == 0 {
		return nil, models.ErrNotFound
	}
	return &payment, nil
}
