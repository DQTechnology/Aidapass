package controller

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/stretchr/testify/require"
)

func TestSubscriptionRequestStripePay_ExpiresLocalOrderWhenCheckoutCreationFails(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 71)

	plan := seedSubscriptionWechatPlan(t, 701, 19.99)
	plan.StripePriceId = "price_sub_701"
	require.NoError(t, model.DB.Save(plan).Error)

	originalAPISecret := setting.StripeApiSecret
	originalWebhookSecret := setting.StripeWebhookSecret
	originalCreateCheckout := createSubscriptionStripeCheckout
	t.Cleanup(func() {
		setting.StripeApiSecret = originalAPISecret
		setting.StripeWebhookSecret = originalWebhookSecret
		createSubscriptionStripeCheckout = originalCreateCheckout
	})

	setting.StripeApiSecret = "sk_test_subscription"
	setting.StripeWebhookSecret = "whsec_subscription"

	createSubscriptionStripeCheckout = func(referenceID string, customerID string, email string, priceID string) (string, error) {
		stored := model.GetSubscriptionOrderByTradeNo(referenceID)
		require.NotNil(t, stored, "local subscription order must exist before Stripe checkout creation")
		require.Equal(t, common.TopUpStatusPending, stored.Status)
		require.Equal(t, model.PaymentMethodStripe, stored.PaymentMethod)
		require.Equal(t, plan.Id, stored.PlanId)
		require.Equal(t, plan.PriceAmount, stored.Money)
		require.Equal(t, plan.StripePriceId, priceID)
		return "", errors.New("stripe checkout create failed")
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/stripe/pay", map[string]any{
		"plan_id": plan.Id,
	}, 71)

	SubscriptionRequestStripePay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "error", response.Message)

	var orders []model.SubscriptionOrder
	require.NoError(t, model.DB.Where("user_id = ? AND plan_id = ?", 71, plan.Id).Find(&orders).Error)
	require.Len(t, orders, 1)
	require.Equal(t, common.TopUpStatusExpired, orders[0].Status)
	require.NotZero(t, orders[0].CompleteTime)

	var subCount int64
	require.NoError(t, model.DB.Model(&model.UserSubscription{}).Where("user_id = ? AND plan_id = ?", 71, plan.Id).Count(&subCount).Error)
	require.Zero(t, subCount)
}

func TestSubscriptionRequestCreemPay_ExpiresLocalOrderWhenCheckoutCreationFails(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 72)

	require.NoError(t, model.DB.Model(&model.User{}).Where("id = ?", 72).Update("email", "creem-user@example.com").Error)

	plan := seedSubscriptionWechatPlan(t, 702, 29.99)
	plan.CreemProductId = "creem_prod_702"
	require.NoError(t, model.DB.Save(plan).Error)

	originalWebhookSecret := setting.CreemWebhookSecret
	originalTestMode := setting.CreemTestMode
	originalCreateCheckout := createSubscriptionCreemCheckout
	t.Cleanup(func() {
		setting.CreemWebhookSecret = originalWebhookSecret
		setting.CreemTestMode = originalTestMode
		createSubscriptionCreemCheckout = originalCreateCheckout
	})

	setting.CreemWebhookSecret = "creem_whsec_subscription"
	setting.CreemTestMode = false

	createSubscriptionCreemCheckout = func(ctx context.Context, referenceID string, product *CreemProduct, email string, username string) (string, error) {
		stored := model.GetSubscriptionOrderByTradeNo(referenceID)
		require.NotNil(t, stored, "local subscription order must exist before Creem checkout creation")
		require.Equal(t, common.TopUpStatusPending, stored.Status)
		require.Equal(t, model.PaymentMethodCreem, stored.PaymentMethod)
		require.Equal(t, plan.Id, stored.PlanId)
		require.Equal(t, plan.PriceAmount, stored.Money)
		require.Equal(t, plan.CreemProductId, product.ProductId)
		require.Equal(t, "creem-user@example.com", email)
		return "", errors.New("creem checkout create failed")
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/creem/pay", map[string]any{
		"plan_id": plan.Id,
	}, 72)

	SubscriptionRequestCreemPay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "error", response.Message)

	var orders []model.SubscriptionOrder
	require.NoError(t, model.DB.Where("user_id = ? AND plan_id = ?", 72, plan.Id).Find(&orders).Error)
	require.Len(t, orders, 1)
	require.Equal(t, common.TopUpStatusExpired, orders[0].Status)
	require.NotZero(t, orders[0].CompleteTime)

	var subCount int64
	require.NoError(t, model.DB.Model(&model.UserSubscription{}).Where("user_id = ? AND plan_id = ?", 72, plan.Id).Count(&subCount).Error)
	require.Zero(t, subCount)
}
