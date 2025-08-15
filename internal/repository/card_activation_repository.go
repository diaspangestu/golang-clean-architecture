package repository

import (
	"github.com/sirupsen/logrus"
	"golang-clean-architecture/internal/model"
	"gorm.io/gorm"
)

type CardActivationRepository struct {
	Log *logrus.Logger
}

func NewCardActivationRepository(log *logrus.Logger) *CardActivationRepository {
	return &CardActivationRepository{
		Log: log,
	}
}

func (repo *CardActivationRepository) UpdateBrimoActivation(cardPro, iselinDb *gorm.DB, payload *model.CardActivationEvent) error {
	updateCardRequestQuery := `UPDATE card_requests SET status = '3', activated_at = NOW(), activated_by = ? WHERE account_number = ? AND card_number = ?`
	err := iselinDb.Exec(updateCardRequestQuery, payload.UserActivation, payload.AccNo, payload.CardNo).Error
	if err != nil {
		return err
	}

	updateInventoryRequestBrimoItemQuery := `UPDATE inventory_request_brimo_items SET status = 'DON', received_at = NOW() WHERE account_number = ? AND card_number = ?`
	err = cardPro.Exec(updateInventoryRequestBrimoItemQuery, payload.AccNo, payload.CardNo).Error
	if err != nil {
		return err
	}

	return nil
}
