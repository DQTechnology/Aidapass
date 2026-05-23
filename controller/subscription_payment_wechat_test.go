package controller

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Calcium-Ion/go-epay/epay"
	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type subscriptionWeChatPayResponse struct {
	Provider            string `json:"provider"`
	DisplayMode         string `json:"display_mode"`
	TradeNo             string `json:"trade_no"`
	PaymentMethod       string `json:"payment_method"`
	CodeURL             string `json:"code_url"`
	TotalFee            int64  `json:"total_fee"`
	ExpireAt            int64  `json:"expire_at"`
	PollIntervalSeconds int    `json:"poll_interval_seconds"`
	Status              string `json:"status"`
}

func setupSubscriptionWechatControllerTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	db := setupTopUpWechatControllerTestDB(t)
	require.NoError(t, db.AutoMigrate(
		&model.SubscriptionPlan{},
		&model.SubscriptionOrder{},
		&model.UserSubscription{},
	))
	return db
}

func seedSubscriptionWechatPlan(t *testing.T, planID int, priceAmount float64) *model.SubscriptionPlan {
	t.Helper()

	plan := &model.SubscriptionPlan{
		Id:            planID,
		Title:         fmt.Sprintf("Subscription Plan %d", planID),
		PriceAmount:   priceAmount,
		Currency:      "USD",
		DurationUnit:  model.SubscriptionDurationMonth,
		DurationValue: 1,
		Enabled:       true,
		TotalAmount:   1000,
	}
	require.NoError(t, model.DB.Create(plan).Error)
	return plan
}

func buildSubscriptionWeChatNotifyXML(t *testing.T, order *model.SubscriptionOrder, appID string, merchantID string, apiKey string) []byte {
	t.Helper()

	notify := &service.WeChatPayV2Notify{
		ReturnCode:    "SUCCESS",
		ReturnMsg:     "OK",
		AppID:         appID,
		MerchantID:    merchantID,
		NonceStr:      "subscription-notify-nonce",
		ResultCode:    "SUCCESS",
		TradeType:     "NATIVE",
		BankType:      "CFT",
		TotalFee:      int64(order.Money * 100),
		FeeType:       "CNY",
		CashFee:       int64(order.Money * 100),
		CashFeeType:   "CNY",
		TransactionID: "4200000000000000011",
		TradeNo:       order.TradeNo,
		TimeEnd:       "20260427163000",
	}
	notify.Sign = signWeChatNotifyForTest(notify.SignableValues(), apiKey)

	payload, err := service.MarshalWeChatV2XML(notify)
	require.NoError(t, err)
	return payload
}

func createPendingSubscriptionOrderForWechatTest(t *testing.T, userID int, planID int, priceAmount float64, tradeNo string, paymentMethod string) *model.SubscriptionOrder {
	t.Helper()

	order := &model.SubscriptionOrder{
		UserId:        userID,
		PlanId:        planID,
		Money:         priceAmount,
		TradeNo:       tradeNo,
		PaymentMethod: paymentMethod,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}
	require.NoError(t, order.Insert())
	return order
}

func TestSubscriptionRequestWechatModeRequiresPaymentComplianceBeforeUnifiedOrder(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 30)
	plan := seedSubscriptionWechatPlan(t, 400, 9.99)

	paymentSetting := operation_setting.GetPaymentSetting()
	originalConfirmed := paymentSetting.ComplianceConfirmed
	originalTermsVersion := paymentSetting.ComplianceTermsVersion
	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalServerAddress := system_setting.ServerAddress
	originalUnifiedOrderFn := createSubscriptionWeChatUnifiedOrder
	t.Cleanup(func() {
		paymentSetting.ComplianceConfirmed = originalConfirmed
		paymentSetting.ComplianceTermsVersion = originalTermsVersion
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		system_setting.ServerAddress = originalServerAddress
		createSubscriptionWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	paymentSetting.ComplianceConfirmed = false
	paymentSetting.ComplianceTermsVersion = ""
	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.PayMethods = []map[string]string{{"type": model.PaymentMethodWxpay, "name": "wechat"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"
	system_setting.ServerAddress = "https://console.example.com"
	createSubscriptionWeChatUnifiedOrder = func(_ context.Context, _ service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		t.Fatalf("unexpected WeChat unified-order call before payment compliance is confirmed")
		return nil, service.UnifiedOrderError{}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": model.PaymentMethodWxpay,
	}, 30)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, i18n.MsgPaymentComplianceRequired, response.Message)

	var orderCount int64
	require.NoError(t, model.DB.Model(&model.SubscriptionOrder{}).Where("user_id = ? AND plan_id = ?", 30, plan.Id).Count(&orderCount).Error)
	require.Equal(t, int64(0), orderCount)
}

func TestSubscriptionRequestWechatModeReturnsQRCodePayload(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 31)
	plan := seedSubscriptionWechatPlan(t, 401, 9.99)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalServerAddress := system_setting.ServerAddress
	originalUnifiedOrderFn := createSubscriptionWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		system_setting.ServerAddress = originalServerAddress
		createSubscriptionWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.PayMethods = []map[string]string{{"type": model.PaymentMethodWxpay, "name": "wechat"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"
	system_setting.ServerAddress = "https://console.example.com"

	expireAt := service.ResolveWeChatV2ExpireAt(time.Unix(common.GetTimestamp(), 0), time.Time{})
	createSubscriptionWeChatUnifiedOrder = func(_ context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		stored := model.GetSubscriptionOrderByTradeNo(input.TradeNo)
		require.NotNil(t, stored, "local subscription order must exist before unified order call")
		require.Equal(t, common.TopUpStatusPending, stored.Status)
		require.Equal(t, model.PaymentMethodWxpay, stored.PaymentMethod)
		require.Equal(t, plan.Id, stored.PlanId)
		require.JSONEq(t, `{"provider":"wechat_native_v2","checkout_issued":false}`, stored.ProviderPayload)
		require.Equal(t, int64(999), input.TotalFee)
		return &service.WeChatUnifiedOrderResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			CodeURL:    "weixin://wxpay/bizpayurl?pr=subtoken",
		}, service.UnifiedOrderError{}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": model.PaymentMethodWxpay,
	}, 31)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "success", response.Message)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, setting.PaymentProviderModeWeChatNativeV2, payload.Provider)
	require.Equal(t, "qr_code", payload.DisplayMode)
	require.Equal(t, model.PaymentMethodWxpay, payload.PaymentMethod)
	require.Equal(t, "weixin://wxpay/bizpayurl?pr=subtoken", payload.CodeURL)
	require.Equal(t, int64(999), payload.TotalFee)
	require.Equal(t, subscriptionWeChatPayPollIntervalSeconds, payload.PollIntervalSeconds)
	require.NotEmpty(t, payload.TradeNo)
	require.InDelta(t, expireAt.Unix(), payload.ExpireAt, 2)

	order := model.GetSubscriptionOrderByTradeNo(payload.TradeNo)
	require.NotNil(t, order)
	require.Equal(t, common.TopUpStatusPending, order.Status)
	require.JSONEq(t, `{"provider":"wechat_native_v2","checkout_issued":true}`, order.ProviderPayload)
}

func TestSubscriptionRequestWechatModeKeepsPendingOnTransportTimeout(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 32)
	plan := seedSubscriptionWechatPlan(t, 402, 5.01)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalUnifiedOrderFn := createSubscriptionWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		createSubscriptionWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.PayMethods = []map[string]string{{"type": model.PaymentMethodWxpay, "name": "wechat"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	createSubscriptionWeChatUnifiedOrder = func(_ context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		require.NotNil(t, model.GetSubscriptionOrderByTradeNo(input.TradeNo))
		return nil, service.UnifiedOrderError{
			Err:              context.DeadlineExceeded,
			TransportUnknown: true,
		}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": model.PaymentMethodWxpay,
	}, 32)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "error", response.Message)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.NotEmpty(t, payload.TradeNo)
	require.Equal(t, common.TopUpStatusPending, payload.Status)

	order := model.GetSubscriptionOrderByTradeNo(payload.TradeNo)
	require.NotNil(t, order)
	require.Equal(t, common.TopUpStatusPending, order.Status)
	require.JSONEq(t, `{"provider":"wechat_native_v2","checkout_issued":false}`, order.ProviderPayload)
}

func TestSubscriptionRequestWechatModeReturnsErrorWhenCheckoutIssuedPersistenceFails(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 54)
	plan := seedSubscriptionWechatPlan(t, 431, 8.88)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalUnifiedOrderFn := createSubscriptionWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		createSubscriptionWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.PayMethods = []map[string]string{{"type": model.PaymentMethodWxpay, "name": "wechat"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	createSubscriptionWeChatUnifiedOrder = func(_ context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		stored := model.GetSubscriptionOrderByTradeNo(input.TradeNo)
		require.NotNil(t, stored, "local subscription order must exist before unified order call")
		require.JSONEq(t, `{"provider":"wechat_native_v2","checkout_issued":false}`, stored.ProviderPayload)
		return &service.WeChatUnifiedOrderResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			CodeURL:    "weixin://wxpay/bizpayurl?pr=subtoken-persist-fail",
		}, service.UnifiedOrderError{}
	}

	const failSubscriptionOrderUpdateCallback = "test_fail_subscription_wechat_checkout_persistence"
	require.NoError(t, model.DB.Callback().Update().Before("gorm:update").Register(failSubscriptionOrderUpdateCallback, func(tx *gorm.DB) {
		if tx.Statement != nil && tx.Statement.Schema != nil && tx.Statement.Schema.Name == "SubscriptionOrder" {
			tx.AddError(errors.New("forced subscription order update failure"))
		}
	}))
	t.Cleanup(func() {
		_ = model.DB.Callback().Update().Remove(failSubscriptionOrderUpdateCallback)
	})

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": model.PaymentMethodWxpay,
	}, 54)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "error", response.Message)
	require.JSONEq(t, `"failed to persist WeChat checkout state"`, string(response.Data))

	var orders []model.SubscriptionOrder
	require.NoError(t, model.DB.Where("user_id = ? AND plan_id = ?", 54, plan.Id).Order("id asc").Find(&orders).Error)
	require.Len(t, orders, 1)
	require.Equal(t, common.TopUpStatusPending, orders[0].Status)
	require.JSONEq(t, `{"provider":"wechat_native_v2","checkout_issued":false}`, orders[0].ProviderPayload)
}

func TestSubscriptionRequestWechatModeMarksFailedOnBusinessFailure(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 33)
	plan := seedSubscriptionWechatPlan(t, 403, 6.66)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalUnifiedOrderFn := createSubscriptionWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		createSubscriptionWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.PayMethods = []map[string]string{{"type": model.PaymentMethodWxpay, "name": "wechat"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	createSubscriptionWeChatUnifiedOrder = func(_ context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		require.NotNil(t, model.GetSubscriptionOrderByTradeNo(input.TradeNo))
		return nil, service.UnifiedOrderError{
			Err:             fmt.Errorf("business rejected"),
			BusinessFailure: true,
		}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": model.PaymentMethodWxpay,
	}, 33)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "error", response.Message)

	var order model.SubscriptionOrder
	require.NoError(t, model.DB.Where("user_id = ?", 33).First(&order).Error)
	require.Equal(t, common.TopUpStatusFailed, order.Status)
}

func TestSubscriptionRequestWechatModeBlocksWhenActiveAndPendingReachCap(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 47)
	plan := seedSubscriptionWechatPlan(t, 416, 6.66)
	plan.MaxPurchasePerUser = 2
	require.NoError(t, model.DB.Save(plan).Error)
	require.NoError(t, model.DB.Create(&model.UserSubscription{
		UserId:      47,
		PlanId:      plan.Id,
		AmountTotal: plan.TotalAmount,
		StartTime:   common.GetTimestamp(),
		EndTime:     common.GetTimestamp() + 3600,
		Status:      "active",
		Source:      "order",
		CreatedAt:   common.GetTimestamp(),
		UpdatedAt:   common.GetTimestamp(),
	}).Error)
	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:        47,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-wechat-cap-pending",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}).Error)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalUnifiedOrderFn := createSubscriptionWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		createSubscriptionWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.PayMethods = []map[string]string{{"type": model.PaymentMethodWxpay, "name": "wechat"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"
	createSubscriptionWeChatUnifiedOrder = func(_ context.Context, _ service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		t.Fatalf("unexpected unified-order call when purchase cap is reached")
		return nil, service.UnifiedOrderError{}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": model.PaymentMethodWxpay,
	}, 47)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "error", response.Message)

	var orderCount int64
	require.NoError(t, model.DB.Model(&model.SubscriptionOrder{}).Where("user_id = ? AND plan_id = ?", 47, plan.Id).Count(&orderCount).Error)
	require.Equal(t, int64(1), orderCount)
}

func TestSubscriptionRequestWechatModeIgnoresExpiredNativePendingOrdersAtCap(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 49)
	plan := seedSubscriptionWechatPlan(t, 418, 6.66)
	plan.MaxPurchasePerUser = 1
	require.NoError(t, model.DB.Save(plan).Error)
	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:        49,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-wechat-expired-native-pending",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    time.Now().Add(-service.WeChatV2ExpireWindow - time.Minute).Unix(),
		Status:        common.TopUpStatusPending,
		ProviderPayload: common.GetJsonString(map[string]any{
			"provider":        setting.PaymentProviderModeWeChatNativeV2,
			"checkout_issued": true,
		}),
	}).Error)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalUnifiedOrderFn := createSubscriptionWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		createSubscriptionWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.PayMethods = []map[string]string{{"type": model.PaymentMethodWxpay, "name": "wechat"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"
	createSubscriptionWeChatUnifiedOrder = func(_ context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		require.NotNil(t, model.GetSubscriptionOrderByTradeNo(input.TradeNo))
		return &service.WeChatUnifiedOrderResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			CodeURL:    "weixin://wxpay/bizpayurl?pr=subtoken-expired-pending",
		}, service.UnifiedOrderError{}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": model.PaymentMethodWxpay,
	}, 49)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "success", response.Message)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.NotEmpty(t, payload.TradeNo)

	var orderCount int64
	require.NoError(t, model.DB.Model(&model.SubscriptionOrder{}).Where("user_id = ? AND plan_id = ?", 49, plan.Id).Count(&orderCount).Error)
	require.Equal(t, int64(2), orderCount)
}

func TestSubscriptionRequestWechatModeDoesNotCountTransportUnknownPendingOrdersAtCap(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 52)
	plan := seedSubscriptionWechatPlan(t, 419, 6.66)
	plan.MaxPurchasePerUser = 1
	require.NoError(t, model.DB.Save(plan).Error)
	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:          52,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         "sub-wechat-transport-unknown-pending",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      common.GetTimestamp(),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2","checkout_issued":false}`,
	}).Error)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalUnifiedOrderFn := createSubscriptionWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		createSubscriptionWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.PayMethods = []map[string]string{{"type": model.PaymentMethodWxpay, "name": "wechat"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"
	createSubscriptionWeChatUnifiedOrder = func(_ context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		stored := model.GetSubscriptionOrderByTradeNo(input.TradeNo)
		require.NotNil(t, stored, "new checkout-capable subscription order must be created")
		return &service.WeChatUnifiedOrderResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			CodeURL:    "weixin://wxpay/bizpayurl?pr=subretry",
		}, service.UnifiedOrderError{}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": model.PaymentMethodWxpay,
	}, 52)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "success", response.Message)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.NotEmpty(t, payload.TradeNo)
	require.NotEqual(t, "sub-wechat-transport-unknown-pending", payload.TradeNo)

	var orders []model.SubscriptionOrder
	require.NoError(t, model.DB.Where("user_id = ? AND plan_id = ?", 52, plan.Id).Order("id asc").Find(&orders).Error)
	require.Len(t, orders, 2)
	require.Equal(t, "sub-wechat-transport-unknown-pending", orders[0].TradeNo)
	require.Equal(t, common.TopUpStatusPending, orders[0].Status)
	require.JSONEq(t, `{"provider":"wechat_native_v2","checkout_issued":false}`, orders[0].ProviderPayload)
	require.Equal(t, payload.TradeNo, orders[1].TradeNo)
	require.Equal(t, common.TopUpStatusPending, orders[1].Status)
	require.JSONEq(t, `{"provider":"wechat_native_v2","checkout_issued":true}`, orders[1].ProviderPayload)
}

func TestGetSubscriptionPayStatusExpiresFromCreateTime(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 34)
	plan := seedSubscriptionWechatPlan(t, 404, 3.21)

	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:          34,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         "sub-expired-trade",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      time.Now().Add(-service.WeChatV2ExpireWindow - time.Minute).Unix(),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2","checkout_issued":true}`,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no=sub-expired-trade", nil, 34)

	GetSubscriptionPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, "sub-expired-trade", payload.TradeNo)
	require.Equal(t, common.TopUpStatusExpired, payload.Status)
	require.Equal(t, model.PaymentMethodWxpay, payload.PaymentMethod)
}

func TestGetSubscriptionPayStatus_DoesNotQueryWechatBeforeInitialDelay(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 55)
	plan := seedSubscriptionWechatPlan(t, 432, 3.21)

	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	now := model.GetDBTimestamp()
	order := &model.SubscriptionOrder{
		UserId:          55,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         "sub-query-delay",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds - 3),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2","checkout_issued":true}`,
	}
	require.NoError(t, order.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, order.TradeNo, q.TradeNo)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			TradeState: "SUCCESS",
			TotalFee:   calculateSubscriptionTotalFee(order.Money),
			TradeNo:    order.TradeNo,
		}, nil
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no="+order.TradeNo, nil, 55)

	GetSubscriptionPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, common.TopUpStatusPending, payload.Status)
	require.Equal(t, 0, queryCount)

	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
	require.Equal(t, int64(0), stored.ProviderQueryTime)
}

func TestGetSubscriptionPayStatus_QueriesWechatAfterInitialDelayAndCompletesOrder(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 56)
	plan := seedSubscriptionWechatPlan(t, 433, 9.99)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	now := model.GetDBTimestamp()
	order := &model.SubscriptionOrder{
		UserId:          56,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         "sub-query-success",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds + 1),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2","checkout_issued":true}`,
	}
	require.NoError(t, order.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, order.TradeNo, q.TradeNo)
		require.Equal(t, setting.WeChatAppID, q.AppID)
		require.Equal(t, operation_setting.EpayId, q.MerchantID)
		require.Equal(t, operation_setting.EpayKey, q.SignKey)
		require.Equal(t, calculateSubscriptionTotalFee(order.Money), q.ExpectedTotalFee)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			AppID:      setting.WeChatAppID,
			MerchantID: operation_setting.EpayId,
			TradeState: "SUCCESS",
			TotalFee:   calculateSubscriptionTotalFee(order.Money),
			TradeNo:    order.TradeNo,
		}, nil
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no="+order.TradeNo, nil, 56)

	GetSubscriptionPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, common.TopUpStatusSuccess, payload.Status)
	require.Equal(t, 1, queryCount)

	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusSuccess, stored.Status)
	require.NotZero(t, stored.CompleteTime)
	require.NotZero(t, stored.ProviderQueryTime)

	var count int64
	require.NoError(t, model.DB.Model(&model.UserSubscription{}).Where("user_id = ? AND plan_id = ?", 56, plan.Id).Count(&count).Error)
	require.Equal(t, int64(1), count)
}

func TestGetSubscriptionPayStatus_MapsClosedOrderToFailed(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 57)
	plan := seedSubscriptionWechatPlan(t, 434, 6.66)

	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	now := model.GetDBTimestamp()
	order := &model.SubscriptionOrder{
		UserId:          57,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         "sub-query-closed",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds + 1),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2","checkout_issued":true}`,
	}
	require.NoError(t, order.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, order.TradeNo, q.TradeNo)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			TradeState: "CLOSED",
			TotalFee:   calculateSubscriptionTotalFee(order.Money),
			TradeNo:    order.TradeNo,
		}, nil
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no="+order.TradeNo, nil, 57)

	GetSubscriptionPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, common.TopUpStatusFailed, payload.Status)
	require.Equal(t, 1, queryCount)

	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusFailed, stored.Status)
	require.NotZero(t, stored.CompleteTime)

	var count int64
	require.NoError(t, model.DB.Model(&model.UserSubscription{}).Where("user_id = ? AND plan_id = ?", 57, plan.Id).Count(&count).Error)
	require.Equal(t, int64(0), count)
}

func TestGetSubscriptionPayStatus_NotifyAfterQueryDoesNotDoubleComplete(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 58)
	plan := seedSubscriptionWechatPlan(t, 435, 8.88)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	now := model.GetDBTimestamp()
	order := &model.SubscriptionOrder{
		UserId:          58,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         "sub-query-then-notify",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds + 1),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2","checkout_issued":true}`,
	}
	require.NoError(t, order.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, order.TradeNo, q.TradeNo)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			AppID:      setting.WeChatAppID,
			MerchantID: operation_setting.EpayId,
			TradeState: "SUCCESS",
			TotalFee:   calculateSubscriptionTotalFee(order.Money),
			TradeNo:    order.TradeNo,
		}, nil
	}

	statusCtx, statusRecorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no="+order.TradeNo, nil, 58)
	GetSubscriptionPayStatus(statusCtx)

	statusResponse := decodeAPIResponse(t, statusRecorder)
	require.True(t, statusResponse.Success)

	var statusPayload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(statusResponse.Data, &statusPayload))
	require.Equal(t, common.TopUpStatusSuccess, statusPayload.Status)
	require.Equal(t, 1, queryCount)

	notifyPayload := buildSubscriptionWeChatNotifyXML(t, order, setting.WeChatAppID, operation_setting.EpayId, operation_setting.EpayKey)
	notifyRecorder := httptest.NewRecorder()
	notifyCtx, _ := gin.CreateTestContext(notifyRecorder)
	notifyCtx.Request = httptest.NewRequest(http.MethodPost, "/api/subscription/wechat/notify", strings.NewReader(string(notifyPayload)))

	SubscriptionWeChatNotify(notifyCtx)

	require.Contains(t, notifyRecorder.Body.String(), "<return_code>SUCCESS</return_code>")

	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusSuccess, stored.Status)

	var count int64
	require.NoError(t, model.DB.Model(&model.UserSubscription{}).Where("user_id = ? AND plan_id = ?", 58, plan.Id).Count(&count).Error)
	require.Equal(t, int64(1), count)
}

func TestGetSubscriptionPayStatusKeepsTransportUnknownPendingBeforeExpiryWithoutCheckoutIssued(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 53)
	plan := seedSubscriptionWechatPlan(t, 430, 3.21)

	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:          53,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         "sub-transport-unknown-status",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      time.Now().Add(-service.WeChatV2ExpireWindow + time.Minute).Unix(),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2","checkout_issued":false}`,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no=sub-transport-unknown-status", nil, 53)

	GetSubscriptionPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, "sub-transport-unknown-status", payload.TradeNo)
	require.Equal(t, common.TopUpStatusPending, payload.Status)
	require.Equal(t, model.PaymentMethodWxpay, payload.PaymentMethod)
}

func TestGetSubscriptionPayStatusExpiresTransportUnknownAfterExpiryWithoutCheckoutIssued(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 54)
	plan := seedSubscriptionWechatPlan(t, 431, 3.21)

	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:          54,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         "sub-transport-unknown-expired-status",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      time.Now().Add(-service.WeChatV2ExpireWindow - time.Minute).Unix(),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2","checkout_issued":false}`,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no=sub-transport-unknown-expired-status", nil, 54)

	GetSubscriptionPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, "sub-transport-unknown-expired-status", payload.TradeNo)
	require.Equal(t, common.TopUpStatusExpired, payload.Status)
	require.Equal(t, model.PaymentMethodWxpay, payload.PaymentMethod)
}

func TestGetSubscriptionPayStatusDoesNotExpireNonWechatOrders(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 40)
	plan := seedSubscriptionWechatPlan(t, 409, 3.45)

	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:        40,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-legacy-pending-trade",
		PaymentMethod: "alipay",
		CreateTime:    time.Now().Add(-service.WeChatV2ExpireWindow - time.Minute).Unix(),
		Status:        common.TopUpStatusPending,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no=sub-legacy-pending-trade", nil, 40)

	GetSubscriptionPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, "sub-legacy-pending-trade", payload.TradeNo)
	require.Equal(t, common.TopUpStatusPending, payload.Status)
	require.Equal(t, "alipay", payload.PaymentMethod)
}

func TestGetSubscriptionPayStatusDoesNotExpireLegacyEpayWxpayOrders(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 46)
	plan := seedSubscriptionWechatPlan(t, 415, 3.65)

	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:          46,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         "sub-legacy-wxpay-pending-trade",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      time.Now().Add(-service.WeChatV2ExpireWindow - time.Minute).Unix(),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"epay"}`,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no=sub-legacy-wxpay-pending-trade", nil, 46)

	GetSubscriptionPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload subscriptionWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, "sub-legacy-wxpay-pending-trade", payload.TradeNo)
	require.Equal(t, common.TopUpStatusPending, payload.Status)
	require.Equal(t, model.PaymentMethodWxpay, payload.PaymentMethod)
}

func TestGetWalletPayStatus_QueryAfterNotifyDoesNotDoubleComplete(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 29)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	setting.WeChatAppID = "wx-test-appid"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"

	now := model.GetDBTimestamp()
	topUp := &model.TopUp{
		UserId:          29,
		Amount:          2,
		Money:           1.25,
		TradeNo:         "WXUSR29NOnotify-then-query",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds + 1),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2"}`,
	}
	require.NoError(t, topUp.Insert())

	notifyPayload := buildWeChatTopUpNotifyXML(t, topUp, setting.WeChatAppID, operation_setting.EpayId, operation_setting.EpayKey)
	notifyRecorder := httptest.NewRecorder()
	notifyCtx, _ := gin.CreateTestContext(notifyRecorder)
	notifyCtx.Request = httptest.NewRequest(http.MethodPost, "/api/user/wechat/notify", strings.NewReader(string(notifyPayload)))

	WeChatTopUpNotify(notifyCtx)

	require.Contains(t, notifyRecorder.Body.String(), "<return_code>SUCCESS</return_code>")

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, topUp.TradeNo, q.TradeNo)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			AppID:      setting.WeChatAppID,
			MerchantID: operation_setting.EpayId,
			TradeState: "SUCCESS",
			TotalFee:   calculateTopUpTotalFee(topUp.Money),
			TradeNo:    topUp.TradeNo,
		}, nil
	}

	statusCtx, statusRecorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no="+topUp.TradeNo, nil, 29)
	GetWalletPayStatus(statusCtx)

	statusResponse := decodeAPIResponse(t, statusRecorder)
	require.True(t, statusResponse.Success)

	var statusPayload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(statusResponse.Data, &statusPayload))
	require.Equal(t, common.TopUpStatusSuccess, statusPayload.Status)
	require.Equal(t, 0, queryCount)

	user, err := model.GetUserById(29, false)
	require.NoError(t, err)
	require.Equal(t, calculateTopUpQuota(topUp.Amount), user.Quota)
}

func TestGetWalletPayStatus_ConcurrentQueriesOnlyOneUpstreamQueryRuns(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 30)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	setting.WeChatAppID = "wx-test-appid"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"

	now := model.GetDBTimestamp()
	topUp := &model.TopUp{
		UserId:          30,
		Amount:          2,
		Money:           1.50,
		TradeNo:         "WXUSR30NOconcurrent-query",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds + 1),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2"}`,
	}
	require.NoError(t, topUp.Insert())

	const requestCount = 2

	var queryCount atomic.Int32
	var observedQueriesMu sync.Mutex
	observedQueries := make([]weChatOrderQueryContext, 0, requestCount)
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount.Add(1)
		observedQueriesMu.Lock()
		observedQueries = append(observedQueries, q)
		observedQueriesMu.Unlock()
		time.Sleep(50 * time.Millisecond)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			AppID:      setting.WeChatAppID,
			MerchantID: operation_setting.EpayId,
			TradeState: "SUCCESS",
			TotalFee:   calculateTopUpTotalFee(topUp.Money),
			TradeNo:    topUp.TradeNo,
		}, nil
	}

	type concurrentWalletStatusRequest struct {
		ctx      *gin.Context
		recorder *httptest.ResponseRecorder
	}
	requests := make([]concurrentWalletStatusRequest, requestCount)
	for i := 0; i < requestCount; i++ {
		ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no="+topUp.TradeNo, nil, 30)
		requests[i] = concurrentWalletStatusRequest{
			ctx:      ctx,
			recorder: recorder,
		}
	}

	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(requestCount)
	for i := 0; i < requestCount; i++ {
		go func(req concurrentWalletStatusRequest) {
			defer wg.Done()
			<-start
			GetWalletPayStatus(req.ctx)
		}(requests[i])
	}
	close(start)
	wg.Wait()

	for _, req := range requests {
		response := decodeAPIResponse(t, req.recorder)
		require.True(t, response.Success)

		var payload walletWeChatPayResponse
		require.NoError(t, common.Unmarshal(response.Data, &payload))
		require.Contains(t, []string{common.TopUpStatusPending, common.TopUpStatusSuccess}, payload.Status)
	}

	require.Equal(t, int32(1), queryCount.Load())
	require.Len(t, observedQueries, 1)
	require.Equal(t, topUp.TradeNo, observedQueries[0].TradeNo)
	require.Equal(t, setting.WeChatAppID, observedQueries[0].AppID)
	require.Equal(t, operation_setting.EpayId, observedQueries[0].MerchantID)
	require.Equal(t, operation_setting.EpayKey, observedQueries[0].SignKey)
	require.Equal(t, calculateTopUpTotalFee(topUp.Money), observedQueries[0].ExpectedTotalFee)

	stored := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusSuccess, stored.Status)

	user, err := model.GetUserById(30, false)
	require.NoError(t, err)
	require.Equal(t, calculateTopUpQuota(topUp.Amount), user.Quota)
}

func TestGetSubscriptionPayStatusIsUserScoped(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 35)
	seedTopUpWechatControllerUser(t, 36)
	plan := seedSubscriptionWechatPlan(t, 405, 7.77)

	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:        35,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-owned-trade",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/subscription/pay/status?trade_no=sub-owned-trade", nil, 36)

	GetSubscriptionPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.False(t, response.Success)
}

func TestSubscriptionWeChatNotifyCompletesOrder(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 37)
	plan := seedSubscriptionWechatPlan(t, 406, 8.88)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	order := &model.SubscriptionOrder{
		UserId:        37,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-notify-success",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}
	require.NoError(t, order.Insert())

	payload := buildSubscriptionWeChatNotifyXML(t, order, setting.WeChatAppID, operation_setting.EpayId, operation_setting.EpayKey)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/subscription/wechat/notify", strings.NewReader(string(payload)))

	SubscriptionWeChatNotify(ctx)

	require.Contains(t, recorder.Body.String(), "<return_code>SUCCESS</return_code>")

	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusSuccess, stored.Status)
	require.NotZero(t, stored.CompleteTime)

	var count int64
	require.NoError(t, model.DB.Model(&model.UserSubscription{}).Where("user_id = ? AND plan_id = ?", 37, plan.Id).Count(&count).Error)
	require.Equal(t, int64(1), count)
}

func TestSubscriptionWeChatNotifyRejectsInvalidSignature(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 38)
	plan := seedSubscriptionWechatPlan(t, 407, 2.22)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	order := &model.SubscriptionOrder{
		UserId:        38,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-notify-bad-sign",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}
	require.NoError(t, order.Insert())

	notify := &service.WeChatPayV2Notify{
		ReturnCode:    "SUCCESS",
		ReturnMsg:     "OK",
		AppID:         setting.WeChatAppID,
		MerchantID:    operation_setting.EpayId,
		NonceStr:      "sub-notify-bad-sign",
		ResultCode:    "SUCCESS",
		TradeType:     "NATIVE",
		BankType:      "CFT",
		TotalFee:      int64(order.Money * 100),
		FeeType:       "CNY",
		CashFee:       int64(order.Money * 100),
		CashFeeType:   "CNY",
		TransactionID: "4200000000000000012",
		TradeNo:       order.TradeNo,
		TimeEnd:       "20260427163100",
		Sign:          "BAD_SIGNATURE",
	}
	payload, err := service.MarshalWeChatV2XML(notify)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/subscription/wechat/notify", strings.NewReader(string(payload)))

	SubscriptionWeChatNotify(ctx)

	require.Contains(t, recorder.Body.String(), "<return_code>FAIL</return_code>")
	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
}

func TestSubscriptionWeChatNotifyRejectsAppIDMismatch(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 41)
	plan := seedSubscriptionWechatPlan(t, 410, 5.55)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	order := createPendingSubscriptionOrderForWechatTest(t, 41, plan.Id, plan.PriceAmount, "sub-notify-bad-appid", model.PaymentMethodWxpay)
	payload := buildSubscriptionWeChatNotifyXML(t, order, "wx-other-appid", operation_setting.EpayId, operation_setting.EpayKey)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/subscription/wechat/notify", strings.NewReader(string(payload)))

	SubscriptionWeChatNotify(ctx)

	require.Contains(t, recorder.Body.String(), "<return_code>FAIL</return_code>")
	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
}

func TestSubscriptionWeChatNotifyRejectsMerchantIDMismatch(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 42)
	plan := seedSubscriptionWechatPlan(t, 411, 5.66)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	order := createPendingSubscriptionOrderForWechatTest(t, 42, plan.Id, plan.PriceAmount, "sub-notify-bad-mchid", model.PaymentMethodWxpay)
	payload := buildSubscriptionWeChatNotifyXML(t, order, setting.WeChatAppID, "wx-other-merchant", operation_setting.EpayKey)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/subscription/wechat/notify", strings.NewReader(string(payload)))

	SubscriptionWeChatNotify(ctx)

	require.Contains(t, recorder.Body.String(), "<return_code>FAIL</return_code>")
	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
}

func TestSubscriptionWeChatNotifyRejectsAmountMismatch(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 43)
	plan := seedSubscriptionWechatPlan(t, 412, 5.77)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	order := createPendingSubscriptionOrderForWechatTest(t, 43, plan.Id, plan.PriceAmount, "sub-notify-bad-amount", model.PaymentMethodWxpay)
	notify := &service.WeChatPayV2Notify{
		ReturnCode:    "SUCCESS",
		ReturnMsg:     "OK",
		AppID:         setting.WeChatAppID,
		MerchantID:    operation_setting.EpayId,
		NonceStr:      "subscription-notify-bad-amount",
		ResultCode:    "SUCCESS",
		TradeType:     "NATIVE",
		BankType:      "CFT",
		TotalFee:      int64(order.Money*100) + 1,
		FeeType:       "CNY",
		CashFee:       int64(order.Money*100) + 1,
		CashFeeType:   "CNY",
		TransactionID: "4200000000000000013",
		TradeNo:       order.TradeNo,
		TimeEnd:       "20260427163200",
	}
	notify.Sign = signWeChatNotifyForTest(notify.SignableValues(), operation_setting.EpayKey)
	payload, err := service.MarshalWeChatV2XML(notify)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/subscription/wechat/notify", strings.NewReader(string(payload)))

	SubscriptionWeChatNotify(ctx)

	require.Contains(t, recorder.Body.String(), "<return_code>FAIL</return_code>")
	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
}

func TestSubscriptionWeChatNotifyRejectsPaymentMethodMismatch(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 44)
	plan := seedSubscriptionWechatPlan(t, 413, 5.88)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	order := createPendingSubscriptionOrderForWechatTest(t, 44, plan.Id, plan.PriceAmount, "sub-notify-bad-method", "alipay")
	payload := buildSubscriptionWeChatNotifyXML(t, order, setting.WeChatAppID, operation_setting.EpayId, operation_setting.EpayKey)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/subscription/wechat/notify", strings.NewReader(string(payload)))

	SubscriptionWeChatNotify(ctx)

	require.Contains(t, recorder.Body.String(), "<return_code>FAIL</return_code>")
	stored := model.GetSubscriptionOrderByTradeNo(order.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
}

func TestSubscriptionWeChatNotifyIsIdempotent(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 39)
	plan := seedSubscriptionWechatPlan(t, 408, 4.44)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-sub-appid"
	operation_setting.EpayId = "wx-sub-merchant"
	operation_setting.EpayKey = "wx-sub-key"

	order := &model.SubscriptionOrder{
		UserId:        39,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-notify-idempotent",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}
	require.NoError(t, order.Insert())

	payload := buildSubscriptionWeChatNotifyXML(t, order, setting.WeChatAppID, operation_setting.EpayId, operation_setting.EpayKey)

	for i := 0; i < 2; i++ {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/api/subscription/wechat/notify", strings.NewReader(string(payload)))
		SubscriptionWeChatNotify(ctx)
		require.Contains(t, recorder.Body.String(), "<return_code>SUCCESS</return_code>")
	}

	var count int64
	require.NoError(t, model.DB.Model(&model.UserSubscription{}).Where("user_id = ? AND plan_id = ?", 39, plan.Id).Count(&count).Error)
	require.Equal(t, int64(1), count)
}

func TestSubscriptionRequestEpayModeUsesLegacyPath(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 45)
	plan := seedSubscriptionWechatPlan(t, 414, 6.99)

	originalProviderMode := setting.PaymentProviderMode
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalPurchaseFn := purchaseSubscriptionEpay
	originalUnifiedOrderFn := createSubscriptionWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		purchaseSubscriptionEpay = originalPurchaseFn
		createSubscriptionWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeEpay
	operation_setting.PayMethods = []map[string]string{{"type": "alipay", "name": "alipay"}}
	operation_setting.PayAddress = "https://pay.example.com/submit.php"
	operation_setting.EpayId = "legacy-epay-id"
	operation_setting.EpayKey = "legacy-epay-key"
	createSubscriptionWeChatUnifiedOrder = func(_ context.Context, _ service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		t.Fatalf("unexpected WeChat unified-order call in epay mode")
		return nil, service.UnifiedOrderError{}
	}
	purchaseSubscriptionEpay = func(client *epay.Client, args *epay.PurchaseArgs) (string, map[string]string, error) {
		require.NotNil(t, client)
		require.Equal(t, "alipay", args.Type)
		require.Equal(t, fmt.Sprintf("SUB:%s", plan.Title), args.Name)
		require.Equal(t, "6.99", args.Money)
		require.NotEmpty(t, args.ServiceTradeNo)
		require.NotNil(t, args.NotifyUrl)
		require.NotNil(t, args.ReturnUrl)

		expectedNotifyURL, err := url.Parse(service.GetCallbackAddress() + "/api/subscription/epay/notify")
		require.NoError(t, err)
		expectedReturnURL, err := url.Parse(service.GetCallbackAddress() + "/api/subscription/epay/return")
		require.NoError(t, err)
		require.Equal(t, expectedNotifyURL.String(), args.NotifyUrl.String())
		require.Equal(t, expectedReturnURL.String(), args.ReturnUrl.String())

		return "https://pay.example.com/cashier", map[string]string{
			"service_trade_no": args.ServiceTradeNo,
			"type":             args.Type,
		}, nil
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": "alipay",
	}, 45)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "success", response.Message)
	require.Equal(t, "https://pay.example.com/cashier", response.URL)

	var payload map[string]string
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, "alipay", payload["type"])
	require.NotEmpty(t, payload["service_trade_no"])

	order := model.GetSubscriptionOrderByTradeNo(payload["service_trade_no"])
	require.NotNil(t, order)
	require.Equal(t, 45, order.UserId)
	require.Equal(t, plan.Id, order.PlanId)
	require.Equal(t, common.TopUpStatusPending, order.Status)
	require.Equal(t, "alipay", order.PaymentMethod)
	require.Equal(t, plan.PriceAmount, order.Money)
}

func TestSubscriptionRequestEpayModeBlocksWhenActiveAndPendingReachCap(t *testing.T) {
	setupSubscriptionWechatControllerTestDB(t)
	confirmPaymentComplianceForTest(t)
	seedTopUpWechatControllerUser(t, 48)
	plan := seedSubscriptionWechatPlan(t, 417, 6.99)
	plan.MaxPurchasePerUser = 2
	require.NoError(t, model.DB.Save(plan).Error)
	require.NoError(t, model.DB.Create(&model.UserSubscription{
		UserId:      48,
		PlanId:      plan.Id,
		AmountTotal: plan.TotalAmount,
		StartTime:   common.GetTimestamp(),
		EndTime:     common.GetTimestamp() + 3600,
		Status:      "active",
		Source:      "order",
		CreatedAt:   common.GetTimestamp(),
		UpdatedAt:   common.GetTimestamp(),
	}).Error)
	require.NoError(t, model.DB.Create(&model.SubscriptionOrder{
		UserId:        48,
		PlanId:        plan.Id,
		Money:         plan.PriceAmount,
		TradeNo:       "sub-epay-cap-pending",
		PaymentMethod: "alipay",
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}).Error)

	originalProviderMode := setting.PaymentProviderMode
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalPurchaseFn := purchaseSubscriptionEpay
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		purchaseSubscriptionEpay = originalPurchaseFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeEpay
	operation_setting.PayMethods = []map[string]string{{"type": "alipay", "name": "alipay"}}
	operation_setting.PayAddress = "https://pay.example.com/submit.php"
	operation_setting.EpayId = "legacy-epay-id"
	operation_setting.EpayKey = "legacy-epay-key"
	purchaseSubscriptionEpay = func(_ *epay.Client, _ *epay.PurchaseArgs) (string, map[string]string, error) {
		t.Fatalf("unexpected legacy epay purchase call when purchase cap is reached")
		return "", nil, nil
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/subscription/epay/pay", map[string]any{
		"plan_id":        plan.Id,
		"payment_method": "alipay",
	}, 48)

	SubscriptionRequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "宸茶揪鍒拌濂楅璐拱涓婇檺", response.Message)

	var orderCount int64
	require.NoError(t, model.DB.Model(&model.SubscriptionOrder{}).Where("user_id = ? AND plan_id = ?", 48, plan.Id).Count(&orderCount).Error)
	require.Equal(t, int64(1), orderCount)
}
