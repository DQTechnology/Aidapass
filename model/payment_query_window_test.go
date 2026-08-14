package model

import (
	"errors"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupPaymentQueryWindowTestDB(t *testing.T) func() {
	t.Helper()

	prevDB := DB
	prevLogDB := LOG_DB
	prevUsingSQLite := common.UsingSQLite
	prevUsingMySQL := common.UsingMySQL
	prevUsingPostgreSQL := common.UsingPostgreSQL

	db, err := gorm.Open(sqlite.Open("file:payment_query_window_test?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&TopUp{}, &SubscriptionOrder{}))

	DB = db
	LOG_DB = db
	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false

	return func() {
		DB = prevDB
		LOG_DB = prevLogDB
		common.UsingSQLite = prevUsingSQLite
		common.UsingMySQL = prevUsingMySQL
		common.UsingPostgreSQL = prevUsingPostgreSQL

		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	}
}

func TestClaimTopUpProviderQueryWindow_RequiresMinimumAgeAndCooldown(t *testing.T) {
	cleanup := setupPaymentQueryWindowTestDB(t)
	t.Cleanup(cleanup)

	now := int64(1_700_000_000)
	topUp := &TopUp{
		UserId:            101,
		Amount:            1,
		Money:             9.99,
		TradeNo:           "topup-query-window",
		PaymentMethod:     PaymentMethodWxpay,
		Status:            common.TopUpStatusPending,
		CreateTime:        now - 9,
		ProviderQueryTime: 0,
	}
	require.NoError(t, DB.Create(topUp).Error)

	claimedTopUp, claimed, err := ClaimTopUpProviderQueryWindow(topUp.TradeNo, topUp.UserId, now, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedTopUp)
	assert.False(t, claimed)
	assert.Equal(t, int64(0), claimedTopUp.ProviderQueryTime)

	require.NoError(t, DB.Model(&TopUp{}).Where("trade_no = ?", topUp.TradeNo).Update("create_time", now-10).Error)

	claimedTopUp, claimed, err = ClaimTopUpProviderQueryWindow(topUp.TradeNo, topUp.UserId, now, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedTopUp)
	assert.True(t, claimed)
	assert.Equal(t, now, claimedTopUp.ProviderQueryTime)

	var stored TopUp
	require.NoError(t, DB.Where("trade_no = ?", topUp.TradeNo).First(&stored).Error)
	assert.Equal(t, now, stored.ProviderQueryTime)

	claimedTopUp, claimed, err = ClaimTopUpProviderQueryWindow(topUp.TradeNo, topUp.UserId, now+4, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedTopUp)
	assert.False(t, claimed)
	assert.Equal(t, now, claimedTopUp.ProviderQueryTime)

	claimedTopUp, claimed, err = ClaimTopUpProviderQueryWindow(topUp.TradeNo, topUp.UserId, now+5, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedTopUp)
	assert.True(t, claimed)
	assert.Equal(t, now+5, claimedTopUp.ProviderQueryTime)
}

func TestClaimTopUpProviderQueryWindow_ReturnsDatabaseErrorsUnchanged(t *testing.T) {
	cleanup := setupPaymentQueryWindowTestDB(t)
	t.Cleanup(cleanup)

	forcedErr := errors.New("forced query failure")
	callbackName := "test:force-provider-query-window-error"
	require.NoError(t, DB.Callback().Query().Before("gorm:query").Register(callbackName, func(tx *gorm.DB) {
		tx.AddError(forcedErr)
	}))
	t.Cleanup(func() {
		DB.Callback().Query().Remove(callbackName)
	})

	claimedTopUp, claimed, err := ClaimTopUpProviderQueryWindow("forced-error-topup", 101, 1_700_000_000, 10, 5)
	require.Error(t, err)
	assert.Nil(t, claimedTopUp)
	assert.False(t, claimed)
	assert.ErrorIs(t, err, forcedErr)
	assert.NotErrorIs(t, err, ErrTopUpNotFound)
}

func TestClaimSubscriptionOrderProviderQueryWindow_AllowsPendingOnly(t *testing.T) {
	cleanup := setupPaymentQueryWindowTestDB(t)
	t.Cleanup(cleanup)

	now := int64(1_700_000_100)
	pending := &SubscriptionOrder{
		UserId:            201,
		PlanId:            301,
		Money:             19.99,
		TradeNo:           "subscription-query-window-pending",
		PaymentMethod:     PaymentMethodWxpay,
		Status:            common.TopUpStatusPending,
		CreateTime:        now - 20,
		ProviderQueryTime: 0,
	}
	success := &SubscriptionOrder{
		UserId:            202,
		PlanId:            302,
		Money:             19.99,
		TradeNo:           "subscription-query-window-success",
		PaymentMethod:     PaymentMethodWxpay,
		Status:            common.TopUpStatusSuccess,
		CreateTime:        now - 20,
		ProviderQueryTime: 0,
	}
	require.NoError(t, DB.Create(pending).Error)
	require.NoError(t, DB.Create(success).Error)

	claimedOrder, claimed, err := ClaimSubscriptionOrderProviderQueryWindow(pending.TradeNo, pending.UserId, now, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedOrder)
	assert.True(t, claimed)
	assert.Equal(t, now, claimedOrder.ProviderQueryTime)

	var storedPending SubscriptionOrder
	require.NoError(t, DB.Where("trade_no = ?", pending.TradeNo).First(&storedPending).Error)
	assert.Equal(t, now, storedPending.ProviderQueryTime)

	claimedOrder, claimed, err = ClaimSubscriptionOrderProviderQueryWindow(success.TradeNo, success.UserId, now, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedOrder)
	assert.False(t, claimed)
	assert.Equal(t, int64(0), claimedOrder.ProviderQueryTime)

	var storedSuccess SubscriptionOrder
	require.NoError(t, DB.Where("trade_no = ?", success.TradeNo).First(&storedSuccess).Error)
	assert.Equal(t, int64(0), storedSuccess.ProviderQueryTime)
}

func TestClaimSubscriptionOrderProviderQueryWindow_RequiresMinimumAgeAndCooldown(t *testing.T) {
	cleanup := setupPaymentQueryWindowTestDB(t)
	t.Cleanup(cleanup)

	now := int64(1_700_000_200)
	order := &SubscriptionOrder{
		UserId:            203,
		PlanId:            303,
		Money:             19.99,
		TradeNo:           "subscription-query-window-cooldown",
		PaymentMethod:     PaymentMethodWxpay,
		Status:            common.TopUpStatusPending,
		CreateTime:        now - 9,
		ProviderQueryTime: 0,
	}
	require.NoError(t, DB.Create(order).Error)

	claimedOrder, claimed, err := ClaimSubscriptionOrderProviderQueryWindow(order.TradeNo, order.UserId, now, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedOrder)
	assert.False(t, claimed)
	assert.Equal(t, int64(0), claimedOrder.ProviderQueryTime)

	require.NoError(t, DB.Model(&SubscriptionOrder{}).Where("trade_no = ?", order.TradeNo).Update("create_time", now-10).Error)

	claimedOrder, claimed, err = ClaimSubscriptionOrderProviderQueryWindow(order.TradeNo, order.UserId, now, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedOrder)
	assert.True(t, claimed)
	assert.Equal(t, now, claimedOrder.ProviderQueryTime)

	var stored SubscriptionOrder
	require.NoError(t, DB.Where("trade_no = ?", order.TradeNo).First(&stored).Error)
	assert.Equal(t, now, stored.ProviderQueryTime)

	claimedOrder, claimed, err = ClaimSubscriptionOrderProviderQueryWindow(order.TradeNo, order.UserId, now+4, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedOrder)
	assert.False(t, claimed)
	assert.Equal(t, now, claimedOrder.ProviderQueryTime)

	claimedOrder, claimed, err = ClaimSubscriptionOrderProviderQueryWindow(order.TradeNo, order.UserId, now+5, 10, 5)
	require.NoError(t, err)
	require.NotNil(t, claimedOrder)
	assert.True(t, claimed)
	assert.Equal(t, now+5, claimedOrder.ProviderQueryTime)
}
