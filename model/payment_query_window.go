package model

import (
	"errors"

	"github.com/QuantumNous/new-api/common"
	"gorm.io/gorm"
)

func canClaimProviderQueryWindow(createTime, providerQueryTime, now, minAgeSeconds, cooldownSeconds int64) bool {
	if createTime <= 0 || now <= 0 || minAgeSeconds < 0 || cooldownSeconds < 0 {
		return false
	}
	if now-createTime < minAgeSeconds {
		return false
	}
	if providerQueryTime > 0 && now-providerQueryTime < cooldownSeconds {
		return false
	}
	return true
}

func ClaimTopUpProviderQueryWindow(tradeNo string, userID int, now int64, minAgeSeconds int64, cooldownSeconds int64) (*TopUp, bool, error) {
	if err := validateProviderQueryWindowArgs(tradeNo, userID, now, minAgeSeconds, cooldownSeconds); err != nil {
		return nil, false, err
	}

	topUp := &TopUp{}
	claimed := false
	err := DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where(providerQueryWindowTradeNoCol()+" = ? AND user_id = ?", tradeNo, userID).
			First(topUp).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrTopUpNotFound
			}
			return err
		}
		if topUp.Status != common.TopUpStatusPending {
			return nil
		}
		if !canClaimProviderQueryWindow(topUp.CreateTime, topUp.ProviderQueryTime, now, minAgeSeconds, cooldownSeconds) {
			return nil
		}

		topUp.ProviderQueryTime = now
		if err := tx.Save(topUp).Error; err != nil {
			return err
		}
		claimed = true
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return topUp, claimed, nil
}

func ClaimSubscriptionOrderProviderQueryWindow(tradeNo string, userID int, now int64, minAgeSeconds int64, cooldownSeconds int64) (*SubscriptionOrder, bool, error) {
	if err := validateProviderQueryWindowArgs(tradeNo, userID, now, minAgeSeconds, cooldownSeconds); err != nil {
		return nil, false, err
	}

	order := &SubscriptionOrder{}
	claimed := false
	err := DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Set("gorm:query_option", "FOR UPDATE").
			Where(providerQueryWindowTradeNoCol()+" = ? AND user_id = ?", tradeNo, userID).
			First(order).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrSubscriptionOrderNotFound
			}
			return err
		}
		if order.Status != common.TopUpStatusPending {
			return nil
		}
		if !canClaimProviderQueryWindow(order.CreateTime, order.ProviderQueryTime, now, minAgeSeconds, cooldownSeconds) {
			return nil
		}

		order.ProviderQueryTime = now
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		claimed = true
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	return order, claimed, nil
}

func validateProviderQueryWindowArgs(tradeNo string, userID int, now int64, minAgeSeconds int64, cooldownSeconds int64) error {
	if tradeNo == "" {
		return errors.New("tradeNo is empty")
	}
	if userID <= 0 {
		return errors.New("userID is invalid")
	}
	if now <= 0 {
		return errors.New("now is invalid")
	}
	if minAgeSeconds < 0 {
		return errors.New("minAgeSeconds is invalid")
	}
	if cooldownSeconds < 0 {
		return errors.New("cooldownSeconds is invalid")
	}
	return nil
}

func providerQueryWindowTradeNoCol() string {
	if common.UsingPostgreSQL {
		return `"trade_no"`
	}
	return "`trade_no`"
}
