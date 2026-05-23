package controller

import (
	"context"
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

type requestPayAPIResponse struct {
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
	URL     string          `json:"url"`
}

type walletWeChatPayResponse struct {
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

func setupTopUpWechatControllerTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	gin.SetMode(gin.TestMode)
	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false
	common.RedisEnabled = false

	dsn := "file:" + t.Name() + "?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	originalDB := model.DB
	originalLogDB := model.LOG_DB
	model.DB = db
	model.LOG_DB = db

	require.NoError(t, db.AutoMigrate(&model.User{}, &model.TopUp{}, &model.Log{}))

	t.Cleanup(func() {
		model.DB = originalDB
		model.LOG_DB = originalLogDB
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

func seedTopUpWechatControllerUser(t *testing.T, userID int) {
	t.Helper()

	user := &model.User{
		Id:       userID,
		Username: fmt.Sprintf("wechat_topup_user_%d", userID),
		Password: "password123",
		Status:   common.UserStatusEnabled,
		Group:    "default",
		AffCode:  fmt.Sprintf("wechat_aff_%d", userID),
	}
	require.NoError(t, model.DB.Create(user).Error)
}

func decodeRequestPayResponse(t *testing.T, recorderBody []byte) requestPayAPIResponse {
	t.Helper()

	var response requestPayAPIResponse
	require.NoError(t, common.Unmarshal(recorderBody, &response))
	return response
}

func signWeChatNotifyForTest(values map[string]string, apiKey string) string {
	keys := make([]string, 0, len(values))
	for key, value := range values {
		if strings.EqualFold(key, "sign") || strings.TrimSpace(value) == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys)+1)
	for _, key := range keys {
		parts = append(parts, key+"="+values[key])
	}
	parts = append(parts, "key="+strings.TrimSpace(apiKey))
	sum := md5.Sum([]byte(strings.Join(parts, "&")))
	return strings.ToUpper(fmt.Sprintf("%x", sum))
}

func buildWeChatTopUpNotifyXML(t *testing.T, topUp *model.TopUp, appID string, merchantID string, apiKey string) []byte {
	t.Helper()

	notify := &service.WeChatPayV2Notify{
		ReturnCode:    "SUCCESS",
		ReturnMsg:     "OK",
		AppID:         appID,
		MerchantID:    merchantID,
		NonceStr:      "notify-nonce",
		ResultCode:    "SUCCESS",
		TradeType:     "NATIVE",
		BankType:      "CFT",
		TotalFee:      calculateTopUpTotalFee(topUp.Money),
		FeeType:       "CNY",
		CashFee:       calculateTopUpTotalFee(topUp.Money),
		CashFeeType:   "CNY",
		TransactionID: "4200000000000000001",
		TradeNo:       topUp.TradeNo,
		TimeEnd:       "20260427153000",
	}
	notify.Sign = signWeChatNotifyForTest(notify.SignableValues(), apiKey)

	payload, err := service.MarshalWeChatV2XML(notify)
	require.NoError(t, err)
	return payload
}

func TestRequestPayWechatModeReturnsQRCodePayload(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 11)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalPrice := operation_setting.Price
	originalMinTopUp := operation_setting.MinTopUp
	originalServerAddress := system_setting.ServerAddress
	originalUnifiedOrderFn := createWalletWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		operation_setting.Price = originalPrice
		operation_setting.MinTopUp = originalMinTopUp
		system_setting.ServerAddress = originalServerAddress
		createWalletWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-test-appid"
	operation_setting.PayMethods = []map[string]string{{"type": "wxpay", "name": "微信"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"
	operation_setting.Price = 1
	operation_setting.MinTopUp = 1
	system_setting.ServerAddress = "https://console.example.com"

	expireAt := service.ResolveWeChatV2ExpireAt(time.Unix(common.GetTimestamp(), 0), time.Time{})
	createWalletWeChatUnifiedOrder = func(_ context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		stored := model.GetTopUpByTradeNo(input.TradeNo)
		require.NotNil(t, stored, "local topup must exist before unified order call")
		require.Equal(t, common.TopUpStatusPending, stored.Status)
		require.Equal(t, model.PaymentMethodWxpay, stored.PaymentMethod)
		require.Equal(t, int64(100), input.TotalFee)
		return &service.WeChatUnifiedOrderResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			CodeURL:    "weixin://wxpay/bizpayurl?pr=sampletoken",
		}, service.UnifiedOrderError{}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/user/pay", map[string]any{
		"amount":         1,
		"payment_method": model.PaymentMethodWxpay,
	}, 11)

	RequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "success", response.Message)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, setting.PaymentProviderModeWeChatNativeV2, payload.Provider)
	require.Equal(t, "qr_code", payload.DisplayMode)
	require.Equal(t, model.PaymentMethodWxpay, payload.PaymentMethod)
	require.Equal(t, "weixin://wxpay/bizpayurl?pr=sampletoken", payload.CodeURL)
	require.Equal(t, int64(100), payload.TotalFee)
	require.Equal(t, 3, payload.PollIntervalSeconds)
	require.NotEmpty(t, payload.TradeNo)
	require.InDelta(t, expireAt.Unix(), payload.ExpireAt, 2)

	topUp := model.GetTopUpByTradeNo(payload.TradeNo)
	require.NotNil(t, topUp)
	require.Equal(t, common.TopUpStatusPending, topUp.Status)
	require.JSONEq(t, `{"provider":"wechat_native_v2"}`, topUp.ProviderPayload)
}

func TestRequestPayWechatModeMarksFailedOnBusinessFailure(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 16)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalPrice := operation_setting.Price
	originalMinTopUp := operation_setting.MinTopUp
	originalUnifiedOrderFn := createWalletWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		operation_setting.Price = originalPrice
		operation_setting.MinTopUp = originalMinTopUp
		createWalletWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-test-appid"
	operation_setting.PayMethods = []map[string]string{{"type": "wxpay", "name": "寰俊"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"
	operation_setting.Price = 1
	operation_setting.MinTopUp = 1

	createWalletWeChatUnifiedOrder = func(_ context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		require.NotNil(t, model.GetTopUpByTradeNo(input.TradeNo))
		return nil, service.UnifiedOrderError{
			Err:             fmt.Errorf("upstream rejected order"),
			BusinessFailure: true,
		}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/user/pay", map[string]any{
		"amount":         1,
		"payment_method": model.PaymentMethodWxpay,
	}, 16)

	RequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "error", response.Message)

	topUps, _, err := model.GetUserTopUps(16, common.GetPageQuery(ctx))
	require.NoError(t, err)
	require.Len(t, topUps, 1)
	require.Equal(t, common.TopUpStatusFailed, topUps[0].Status)
}

func TestRequestPayWechatModeKeepsPendingOnTransportTimeout(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 12)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayMethods := append([]map[string]string(nil), operation_setting.PayMethods...)
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalPrice := operation_setting.Price
	originalMinTopUp := operation_setting.MinTopUp
	originalUnifiedOrderFn := createWalletWeChatUnifiedOrder
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayMethods = originalPayMethods
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		operation_setting.Price = originalPrice
		operation_setting.MinTopUp = originalMinTopUp
		createWalletWeChatUnifiedOrder = originalUnifiedOrderFn
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-test-appid"
	operation_setting.PayMethods = []map[string]string{{"type": "wxpay", "name": "微信"}}
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"
	operation_setting.Price = 1
	operation_setting.MinTopUp = 1

	createWalletWeChatUnifiedOrder = func(_ context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
		require.NotNil(t, model.GetTopUpByTradeNo(input.TradeNo))
		return nil, service.UnifiedOrderError{
			Err:              context.DeadlineExceeded,
			TransportUnknown: true,
		}
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodPost, "/api/user/pay", map[string]any{
		"amount":         1,
		"payment_method": model.PaymentMethodWxpay,
	}, 12)

	RequestEpay(ctx)

	response := decodeRequestPayResponse(t, recorder.Body.Bytes())
	require.Equal(t, "error", response.Message)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.NotEmpty(t, payload.TradeNo)
	require.Equal(t, common.TopUpStatusPending, payload.Status)

	topUp := model.GetTopUpByTradeNo(payload.TradeNo)
	require.NotNil(t, topUp)
	require.Equal(t, common.TopUpStatusPending, topUp.Status)
	require.JSONEq(t, `{"provider":"wechat_native_v2"}`, topUp.ProviderPayload)
}

func TestWeChatTopUpNotifyCreditsQuota(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 17)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-test-appid"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"

	topUp := &model.TopUp{
		UserId:        17,
		Amount:        2,
		Money:         1.25,
		TradeNo:       "wallet-notify-credit",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	payload := buildWeChatTopUpNotifyXML(t, topUp, setting.WeChatAppID, operation_setting.EpayId, operation_setting.EpayKey)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/wechat/notify", strings.NewReader(string(payload)))

	WeChatTopUpNotify(ctx)

	require.Contains(t, recorder.Body.String(), "<return_code>SUCCESS</return_code>")

	stored := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusSuccess, stored.Status)
	require.NotZero(t, stored.CompleteTime)

	user, err := model.GetUserById(17, false)
	require.NoError(t, err)
	require.Equal(t, calculateTopUpQuota(topUp.Amount), user.Quota)
}

func TestWeChatTopUpNotifyRejectsInvalidSignature(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 18)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-test-appid"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"

	topUp := &model.TopUp{
		UserId:        18,
		Amount:        1,
		Money:         1.25,
		TradeNo:       "wallet-notify-bad-sign",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	notify := &service.WeChatPayV2Notify{
		ReturnCode:    "SUCCESS",
		ReturnMsg:     "OK",
		AppID:         setting.WeChatAppID,
		MerchantID:    operation_setting.EpayId,
		NonceStr:      "notify-bad-sign",
		ResultCode:    "SUCCESS",
		TradeType:     "NATIVE",
		BankType:      "CFT",
		TotalFee:      calculateTopUpTotalFee(topUp.Money),
		FeeType:       "CNY",
		CashFee:       calculateTopUpTotalFee(topUp.Money),
		CashFeeType:   "CNY",
		TransactionID: "4200000000000000002",
		TradeNo:       topUp.TradeNo,
		TimeEnd:       "20260427153100",
		Sign:          "BAD_SIGNATURE",
	}
	payload, err := service.MarshalWeChatV2XML(notify)
	require.NoError(t, err)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/wechat/notify", strings.NewReader(string(payload)))

	WeChatTopUpNotify(ctx)

	require.Contains(t, recorder.Body.String(), "<return_code>FAIL</return_code>")
	stored := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
}

func TestWeChatTopUpNotifyIsIdempotent(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 19)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-test-appid"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"

	topUp := &model.TopUp{
		UserId:        19,
		Amount:        3,
		Money:         1.50,
		TradeNo:       "wallet-notify-idempotent",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	payload := buildWeChatTopUpNotifyXML(t, topUp, setting.WeChatAppID, operation_setting.EpayId, operation_setting.EpayKey)

	for i := 0; i < 2; i++ {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/wechat/notify", strings.NewReader(string(payload)))
		WeChatTopUpNotify(ctx)
		require.Contains(t, recorder.Body.String(), "<return_code>SUCCESS</return_code>")
	}

	user, err := model.GetUserById(19, false)
	require.NoError(t, err)
	require.Equal(t, calculateTopUpQuota(topUp.Amount), user.Quota)
}

func TestWeChatTopUpNotifyRetriesAfterQuotaCreditFailure(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 20)

	originalWeChatAppID := setting.WeChatAppID
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	t.Cleanup(func() {
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
	})

	setting.WeChatAppID = "wx-test-appid"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"

	topUp := &model.TopUp{
		UserId:        20,
		Amount:        4,
		Money:         2.00,
		TradeNo:       "wallet-notify-retry-after-quota-failure",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}
	require.NoError(t, topUp.Insert())

	const failQuotaUpdateCallback = "test_fail_wallet_wechat_quota_credit"
	require.NoError(t, model.DB.Callback().Update().Before("gorm:update").Register(failQuotaUpdateCallback, func(tx *gorm.DB) {
		if tx.Statement != nil && tx.Statement.Schema != nil && tx.Statement.Schema.Name == "User" {
			tx.AddError(errors.New("forced quota credit failure"))
		}
	}))
	t.Cleanup(func() {
		_ = model.DB.Callback().Update().Remove(failQuotaUpdateCallback)
	})

	payload := buildWeChatTopUpNotifyXML(t, topUp, setting.WeChatAppID, operation_setting.EpayId, operation_setting.EpayKey)

	firstRecorder := httptest.NewRecorder()
	firstCtx, _ := gin.CreateTestContext(firstRecorder)
	firstCtx.Request = httptest.NewRequest(http.MethodPost, "/api/user/wechat/notify", strings.NewReader(string(payload)))
	WeChatTopUpNotify(firstCtx)

	require.Contains(t, firstRecorder.Body.String(), "<return_code>FAIL</return_code>")

	storedAfterFailure := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, storedAfterFailure)
	require.Equal(t, common.TopUpStatusPending, storedAfterFailure.Status)
	require.Zero(t, storedAfterFailure.CompleteTime)

	userAfterFailure, err := model.GetUserById(20, false)
	require.NoError(t, err)
	require.Zero(t, userAfterFailure.Quota)

	require.NoError(t, model.DB.Callback().Update().Remove(failQuotaUpdateCallback))

	retryRecorder := httptest.NewRecorder()
	retryCtx, _ := gin.CreateTestContext(retryRecorder)
	retryCtx.Request = httptest.NewRequest(http.MethodPost, "/api/user/wechat/notify", strings.NewReader(string(payload)))
	WeChatTopUpNotify(retryCtx)

	require.Contains(t, retryRecorder.Body.String(), "<return_code>SUCCESS</return_code>")

	storedAfterRetry := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, storedAfterRetry)
	require.Equal(t, common.TopUpStatusSuccess, storedAfterRetry.Status)
	require.NotZero(t, storedAfterRetry.CompleteTime)

	userAfterRetry, err := model.GetUserById(20, false)
	require.NoError(t, err)
	require.Equal(t, calculateTopUpQuota(topUp.Amount), userAfterRetry.Quota)
}

func TestGetWalletPayStatusExpiresFromCreateTime(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 13)

	require.NoError(t, model.DB.Create(&model.TopUp{
		UserId:        13,
		Amount:        1,
		Money:         1,
		TradeNo:       model.NativeWeChatWalletTradeNoPrefix + "13NOexpired",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    time.Now().Add(-service.WeChatV2ExpireWindow - time.Minute).Unix(),
		Status:        common.TopUpStatusPending,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no="+model.NativeWeChatWalletTradeNoPrefix+"13NOexpired", nil, 13)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, model.NativeWeChatWalletTradeNoPrefix+"13NOexpired", payload.TradeNo)
	require.Equal(t, common.TopUpStatusExpired, payload.Status)
	require.Equal(t, model.PaymentMethodWxpay, payload.PaymentMethod)
}

func TestGetWalletPayStatusExpiresMarkedNativeTopUpWithoutPrefix(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 22)

	require.NoError(t, model.DB.Create(&model.TopUp{
		UserId:          22,
		Amount:          1,
		Money:           1,
		TradeNo:         "USR22NOmarkednative",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      time.Now().Add(-service.WeChatV2ExpireWindow - time.Minute).Unix(),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2"}`,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no=USR22NOmarkednative", nil, 22)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, "USR22NOmarkednative", payload.TradeNo)
	require.Equal(t, common.TopUpStatusExpired, payload.Status)
	require.Equal(t, model.PaymentMethodWxpay, payload.PaymentMethod)
}

func TestGetWalletPayStatus_DoesNotQueryWechatBeforeInitialDelay(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 23)

	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	now := model.GetDBTimestamp()
	topUp := &model.TopUp{
		UserId:          23,
		Amount:          1,
		Money:           1,
		TradeNo:         "WXUSR23NOpending-delay",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds - 3),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2"}`,
	}
	require.NoError(t, topUp.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, topUp.TradeNo, q.TradeNo)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			TradeState: "SUCCESS",
			TotalFee:   calculateTopUpTotalFee(topUp.Money),
		}, nil
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no="+topUp.TradeNo, nil, 23)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, common.TopUpStatusPending, payload.Status)
	require.Equal(t, 0, queryCount)

	stored := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, int64(0), stored.ProviderQueryTime)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
}

func TestGetWalletPayStatus_QueriesWechatAfterInitialDelayAndCompletesOrder(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 24)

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
		UserId:          24,
		Amount:          2,
		Money:           1.25,
		TradeNo:         "WXUSR24NOpending-success",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds + 1),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2"}`,
	}
	require.NoError(t, topUp.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, topUp.TradeNo, q.TradeNo)
		require.Equal(t, setting.WeChatAppID, q.AppID)
		require.Equal(t, operation_setting.EpayId, q.MerchantID)
		require.Equal(t, operation_setting.EpayKey, q.SignKey)
		require.Equal(t, calculateTopUpTotalFee(topUp.Money), q.ExpectedTotalFee)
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

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no="+topUp.TradeNo, nil, 24)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, common.TopUpStatusSuccess, payload.Status)
	require.Equal(t, 1, queryCount)

	stored := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusSuccess, stored.Status)
	require.NotZero(t, stored.CompleteTime)
	require.NotZero(t, stored.ProviderQueryTime)

	user, err := model.GetUserById(24, false)
	require.NoError(t, err)
	require.Equal(t, calculateTopUpQuota(topUp.Amount), user.Quota)

	var logCount int64
	require.NoError(t, model.DB.Model(&model.Log{}).Where("user_id = ?", 24).Count(&logCount).Error)
	require.Equal(t, int64(1), logCount)
}

func TestGetWalletPayStatus_RespectsQueryCooldown(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 25)

	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	now := model.GetDBTimestamp()
	topUp := &model.TopUp{
		UserId:            25,
		Amount:            1,
		Money:             1,
		TradeNo:           "WXUSR25NOpending-cooldown",
		PaymentMethod:     model.PaymentMethodWxpay,
		CreateTime:        now - (weChatOrderQueryInitialDelaySeconds + 1),
		ProviderQueryTime: now - (weChatOrderQueryCooldownSeconds - 2),
		Status:            common.TopUpStatusPending,
		ProviderPayload:   `{"provider":"wechat_native_v2"}`,
	}
	require.NoError(t, topUp.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, topUp.TradeNo, q.TradeNo)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			TradeState: "SUCCESS",
			TotalFee:   calculateTopUpTotalFee(topUp.Money),
		}, nil
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no="+topUp.TradeNo, nil, 25)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, common.TopUpStatusPending, payload.Status)
	require.Equal(t, 0, queryCount)

	stored := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, topUp.ProviderQueryTime, stored.ProviderQueryTime)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
}

func TestGetWalletPayStatus_QueriesWechatAfterInitialDelayAndMarksFailedOnClosedState(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 26)

	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	now := model.GetDBTimestamp()
	topUp := &model.TopUp{
		UserId:          26,
		Amount:          1,
		Money:           1.25,
		TradeNo:         "WXUSR26NOfailed-closed",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds + 1),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2"}`,
	}
	require.NoError(t, topUp.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, topUp.TradeNo, q.TradeNo)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			TradeState: "CLOSED",
			TotalFee:   calculateTopUpTotalFee(topUp.Money),
			TradeNo:    topUp.TradeNo,
		}, nil
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no="+topUp.TradeNo, nil, 26)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, common.TopUpStatusFailed, payload.Status)
	require.Equal(t, 1, queryCount)

	stored := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusFailed, stored.Status)
	require.Zero(t, stored.CompleteTime)
	require.NotZero(t, stored.ProviderQueryTime)

	user, err := model.GetUserById(26, false)
	require.NoError(t, err)
	require.Zero(t, user.Quota)
}

func TestGetWalletPayStatus_LeavesPendingOnTotalFeeMismatch(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 27)

	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	now := model.GetDBTimestamp()
	topUp := &model.TopUp{
		UserId:          27,
		Amount:          2,
		Money:           1.25,
		TradeNo:         "WXUSR27NOpending-fee-mismatch",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds + 1),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2"}`,
	}
	require.NoError(t, topUp.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, topUp.TradeNo, q.TradeNo)
		return &service.WeChatOrderQueryResponse{
			ReturnCode: "SUCCESS",
			ResultCode: "SUCCESS",
			TradeState: "SUCCESS",
			TotalFee:   q.ExpectedTotalFee + 1,
			TradeNo:    topUp.TradeNo,
		}, nil
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no="+topUp.TradeNo, nil, 27)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, common.TopUpStatusPending, payload.Status)
	require.Equal(t, 1, queryCount)

	stored := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
	require.Zero(t, stored.CompleteTime)
	require.NotZero(t, stored.ProviderQueryTime)

	user, err := model.GetUserById(27, false)
	require.NoError(t, err)
	require.Zero(t, user.Quota)
}

func TestGetWalletPayStatus_LeavesPendingOnQueryTransportError(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 28)

	originalWeChatQueryFn := queryWeChatOrderForStatus
	t.Cleanup(func() {
		queryWeChatOrderForStatus = originalWeChatQueryFn
	})

	now := model.GetDBTimestamp()
	topUp := &model.TopUp{
		UserId:          28,
		Amount:          1,
		Money:           1,
		TradeNo:         "WXUSR28NOpending-query-error",
		PaymentMethod:   model.PaymentMethodWxpay,
		CreateTime:      now - (weChatOrderQueryInitialDelaySeconds + 1),
		Status:          common.TopUpStatusPending,
		ProviderPayload: `{"provider":"wechat_native_v2"}`,
	}
	require.NoError(t, topUp.Insert())

	queryCount := 0
	queryWeChatOrderForStatus = func(_ context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
		queryCount++
		require.Equal(t, topUp.TradeNo, q.TradeNo)
		return nil, errors.New("forced transport error")
	}

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no="+topUp.TradeNo, nil, 28)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, common.TopUpStatusPending, payload.Status)
	require.Equal(t, 1, queryCount)

	stored := model.GetTopUpByTradeNo(topUp.TradeNo)
	require.NotNil(t, stored)
	require.Equal(t, common.TopUpStatusPending, stored.Status)
	require.Zero(t, stored.CompleteTime)
	require.NotZero(t, stored.ProviderQueryTime)

	user, err := model.GetUserById(28, false)
	require.NoError(t, err)
	require.Zero(t, user.Quota)
}

func TestGetWalletPayStatusDoesNotExpireLegacyEpayWxpayTopUp(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 21)

	require.NoError(t, model.DB.Create(&model.TopUp{
		UserId:        21,
		Amount:        1,
		Money:         1,
		TradeNo:       "USR21NOlegacywxpay",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    time.Now().Add(-service.WeChatV2ExpireWindow - time.Minute).Unix(),
		Status:        common.TopUpStatusPending,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no=USR21NOlegacywxpay", nil, 21)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.True(t, response.Success)

	var payload walletWeChatPayResponse
	require.NoError(t, common.Unmarshal(response.Data, &payload))
	require.Equal(t, "USR21NOlegacywxpay", payload.TradeNo)
	require.Equal(t, common.TopUpStatusPending, payload.Status)
	require.Equal(t, model.PaymentMethodWxpay, payload.PaymentMethod)
}

func TestGetWalletPayStatusIsUserScoped(t *testing.T) {
	setupTopUpWechatControllerTestDB(t)
	seedTopUpWechatControllerUser(t, 14)
	seedTopUpWechatControllerUser(t, 15)

	require.NoError(t, model.DB.Create(&model.TopUp{
		UserId:        14,
		Amount:        1,
		Money:         1,
		TradeNo:       "wallet-owned-trade",
		PaymentMethod: model.PaymentMethodWxpay,
		CreateTime:    common.GetTimestamp(),
		Status:        common.TopUpStatusPending,
	}).Error)

	ctx, recorder := newAuthenticatedContext(t, http.MethodGet, "/api/user/pay/status?trade_no=wallet-owned-trade", nil, 15)

	GetWalletPayStatus(ctx)

	response := decodeAPIResponse(t, recorder)
	require.False(t, response.Success)
}
