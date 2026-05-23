package model

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func insertUserForPaymentGuardTest(t *testing.T, id int, quota int) {
	t.Helper()
	user := &User{
		Id:       id,
		Username: "payment_guard_user",
		Status:   common.UserStatusEnabled,
		Quota:    quota,
	}
	require.NoError(t, DB.Create(user).Error)
}

func insertSubscriptionPlanForPaymentGuardTest(t *testing.T, id int) *SubscriptionPlan {
	t.Helper()
	plan := &SubscriptionPlan{
		Id:            id,
		Title:         "Guard Plan",
		PriceAmount:   9.99,
		Currency:      "USD",
		DurationUnit:  SubscriptionDurationMonth,
		DurationValue: 1,
		Enabled:       true,
		TotalAmount:   1000,
	}
	require.NoError(t, DB.Create(plan).Error)
	return plan
}

func insertUserSubscriptionForPaymentGuardTest(t *testing.T, userID int, planID int) {
	t.Helper()
	now := time.Now()
	sub := &UserSubscription{
		UserId:      userID,
		PlanId:      planID,
		AmountTotal: 1000,
		StartTime:   now.Unix(),
		EndTime:     now.Add(24 * time.Hour).Unix(),
		Status:      "active",
		Source:      "order",
		CreatedAt:   common.GetTimestamp(),
		UpdatedAt:   common.GetTimestamp(),
	}
	require.NoError(t, DB.Create(sub).Error)
}

func insertSubscriptionOrderForPaymentGuardTest(t *testing.T, tradeNo string, userID int, planID int, paymentMethod string) {
	t.Helper()
	order := &SubscriptionOrder{
		UserId:          userID,
		PlanId:          planID,
		Money:           9.99,
		TradeNo:         tradeNo,
		PaymentMethod:   paymentMethod,
		PaymentProvider: paymentMethod,
		Status:          common.TopUpStatusPending,
		CreateTime:      time.Now().Unix(),
	}
	require.NoError(t, order.Insert())
}

func insertTopUpForPaymentGuardTest(t *testing.T, tradeNo string, userID int, paymentProvider string) {
	t.Helper()
	topUp := &TopUp{
		UserId:          userID,
		Amount:          2,
		Money:           9.99,
		TradeNo:         tradeNo,
		PaymentMethod:   paymentProvider,
		PaymentProvider: paymentProvider,
		Status:          common.TopUpStatusPending,
		CreateTime:      time.Now().Unix(),
	}
	require.NoError(t, topUp.Insert())
}

func getTopUpStatusForPaymentGuardTest(t *testing.T, tradeNo string) string {
	t.Helper()
	topUp := GetTopUpByTradeNo(tradeNo)
	require.NotNil(t, topUp)
	return topUp.Status
}

func countUserSubscriptionsForPaymentGuardTest(t *testing.T, userID int) int64 {
	t.Helper()
	var count int64
	require.NoError(t, DB.Model(&UserSubscription{}).Where("user_id = ?", userID).Count(&count).Error)
	return count
}

func getUserQuotaForPaymentGuardTest(t *testing.T, userID int) int {
	t.Helper()
	var user User
	require.NoError(t, DB.Select("quota").Where("id = ?", userID).First(&user).Error)
	return user.Quota
}

func TestRechargeWaffoPancake_RejectsMismatchedPaymentMethod(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 101, 0)
	insertTopUpForPaymentGuardTest(t, "waffo-pancake-guard", 101, PaymentProviderStripe)

	err := RechargeWaffoPancake("waffo-pancake-guard")
	require.Error(t, err)

	topUp := GetTopUpByTradeNo("waffo-pancake-guard")
	require.NotNil(t, topUp)
	assert.Equal(t, common.TopUpStatusPending, topUp.Status)
	assert.Equal(t, 0, getUserQuotaForPaymentGuardTest(t, 101))
}

func TestUpdatePendingTopUpStatus_RejectsMismatchedPaymentMethod(t *testing.T) {
	testCases := []struct {
		name                    string
		tradeNo                 string
		storedPaymentProvider   string
		expectedPaymentProvider string
		targetStatus            string
	}{
		{
			name:                    "stripe expire",
			tradeNo:                 "stripe-expire-guard",
			storedPaymentProvider:   PaymentProviderCreem,
			expectedPaymentProvider: PaymentProviderStripe,
			targetStatus:            common.TopUpStatusExpired,
		},
		{
			name:                    "waffo failed",
			tradeNo:                 "waffo-failed-guard",
			storedPaymentProvider:   PaymentProviderStripe,
			expectedPaymentProvider: PaymentProviderWaffo,
			targetStatus:            common.TopUpStatusFailed,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			truncateTables(t)
			insertUserForPaymentGuardTest(t, 150, 0)
			insertTopUpForPaymentGuardTest(t, tc.tradeNo, 150, tc.storedPaymentProvider)

			err := UpdatePendingTopUpStatus(tc.tradeNo, tc.expectedPaymentProvider, tc.targetStatus)
			require.ErrorIs(t, err, ErrPaymentMethodMismatch)
			assert.Equal(t, common.TopUpStatusPending, getTopUpStatusForPaymentGuardTest(t, tc.tradeNo))
		})
	}
}

func TestCompleteSubscriptionOrder_RejectsMismatchedPaymentMethod(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 202, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 301)
	insertSubscriptionOrderForPaymentGuardTest(t, "sub-guard-order", 202, plan.Id, PaymentProviderStripe)

	err := CompleteSubscriptionOrder("sub-guard-order", `{"provider":"epay"}`, PaymentProviderEpay, "alipay")
	require.ErrorIs(t, err, ErrPaymentMethodMismatch)

	order := GetSubscriptionOrderByTradeNo("sub-guard-order")
	require.NotNil(t, order)
	assert.Equal(t, common.TopUpStatusPending, order.Status)
	assert.Zero(t, countUserSubscriptionsForPaymentGuardTest(t, 202))

	topUp := GetTopUpByTradeNo("sub-guard-order")
	assert.Nil(t, topUp)
}

func TestCompleteSubscriptionOrder_DoesNotRecheckMaxPurchaseLimitAtFulfillment(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 250, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 351)
	plan.MaxPurchasePerUser = 1
	require.NoError(t, DB.Save(plan).Error)

	insertSubscriptionOrderForPaymentGuardTest(t, "sub-paid-order-fulfillment", 250, plan.Id, PaymentMethodWxpay)
	insertUserSubscriptionForPaymentGuardTest(t, 250, plan.Id)

	err := CompleteSubscriptionOrder("sub-paid-order-fulfillment", `{"provider":"wechat_native_v2"}`, PaymentMethodWxpay)
	require.NoError(t, err)

	order := GetSubscriptionOrderByTradeNo("sub-paid-order-fulfillment")
	require.NotNil(t, order)
	assert.Equal(t, common.TopUpStatusSuccess, order.Status)
	assert.NotZero(t, order.CompleteTime)

	assert.Equal(t, int64(2), countUserSubscriptionsForPaymentGuardTest(t, 250))

	topUp := GetTopUpByTradeNo("sub-paid-order-fulfillment")
	require.NotNil(t, topUp)
	assert.Equal(t, common.TopUpStatusSuccess, topUp.Status)
}

func TestEnsureSubscriptionPurchaseAllowed_BlocksWhenActiveAndPendingReachCap(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 260, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 361)
	plan.MaxPurchasePerUser = 2
	require.NoError(t, DB.Save(plan).Error)

	insertUserSubscriptionForPaymentGuardTest(t, 260, plan.Id)
	insertSubscriptionOrderForPaymentGuardTest(t, "sub-pending-guard", 260, plan.Id, PaymentMethodWxpay)

	err := EnsureSubscriptionPurchaseAllowed(260, plan)
	require.ErrorIs(t, err, ErrSubscriptionPurchaseLimitReached)
}

func TestCreatePendingSubscriptionOrderUnderCap_KeepsStaleLegacyPendingOrdersCounted(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 265, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 3611)
	plan.MaxPurchasePerUser = 1
	require.NoError(t, DB.Save(plan).Error)

	require.NoError(t, DB.Create(&SubscriptionOrder{
		UserId:        265,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-stale-legacy-pending",
		PaymentMethod: PaymentMethodStripe,
		CreateTime:    time.Now().Add(-common.WeChatV2ExpireWindow - time.Minute).Unix(),
		Status:        common.TopUpStatusPending,
	}).Error)

	err := CreatePendingSubscriptionOrderUnderCap(&SubscriptionOrder{
		UserId:        265,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-stale-legacy-retry",
		PaymentMethod: PaymentMethodStripe,
		CreateTime:    time.Now().Unix(),
	}, plan)
	require.ErrorIs(t, err, ErrSubscriptionPurchaseLimitReached)

	var orderCount int64
	require.NoError(t, DB.Model(&SubscriptionOrder{}).
		Where("user_id = ? AND plan_id = ?", 265, plan.Id).
		Count(&orderCount).Error)
	assert.Equal(t, int64(1), orderCount)
}

func TestCreatePendingSubscriptionOrderUnderCap_AllowsOnlyOneConcurrentOrderAtCap(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 270, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 362)
	plan.MaxPurchasePerUser = 1
	require.NoError(t, DB.Save(plan).Error)

	const attempts = 8

	var wg sync.WaitGroup
	errs := make(chan error, attempts)
	for i := 0; i < attempts; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			errs <- CreatePendingSubscriptionOrderUnderCap(&SubscriptionOrder{
				UserId:        270,
				PlanId:        plan.Id,
				Money:         plan.PriceAmount,
				TradeNo:       fmt.Sprintf("sub-concurrent-%d", i),
				PaymentMethod: PaymentMethodStripe,
				CreateTime:    time.Now().Unix(),
			}, plan)
		}(i)
	}
	wg.Wait()
	close(errs)

	successCount := 0
	for err := range errs {
		if err == nil {
			successCount++
			continue
		}
		require.ErrorIs(t, err, ErrSubscriptionPurchaseLimitReached)
	}
	assert.Equal(t, 1, successCount)

	var orderCount int64
	require.NoError(t, DB.Model(&SubscriptionOrder{}).
		Where("user_id = ? AND plan_id = ?", 270, plan.Id).
		Count(&orderCount).Error)
	assert.Equal(t, int64(1), orderCount)
}

func TestExpireSubscriptionOrder_RejectsMismatchedPaymentMethod(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 303, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 401)
	insertSubscriptionOrderForPaymentGuardTest(t, "sub-expire-guard", 303, plan.Id, PaymentProviderStripe)

	err := ExpireSubscriptionOrder("sub-expire-guard", PaymentProviderCreem)
	require.ErrorIs(t, err, ErrPaymentMethodMismatch)

	order := GetSubscriptionOrderByTradeNo("sub-expire-guard")
	require.NotNil(t, order)
	assert.Equal(t, common.TopUpStatusPending, order.Status)
}
