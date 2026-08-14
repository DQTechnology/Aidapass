package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type topUpInfoAPIResponse struct {
	Success bool `json:"success"`
	Data    struct {
		EnableOnlineTopUp bool                `json:"enable_online_topup"`
		PayMethods        []map[string]string `json:"pay_methods"`
	} `json:"data"`
}

func TestGetTopUpInfoWechatNativeV2EnablesOnlineTopUpAndFiltersPayMethods(t *testing.T) {
	confirmPaymentComplianceForTest(t)

	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalPayAddress := operation_setting.PayAddress
	originalEpayID := operation_setting.EpayId
	originalEpayKey := operation_setting.EpayKey
	originalPayMethods := operation_setting.PayMethods
	t.Cleanup(func() {
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		operation_setting.PayAddress = originalPayAddress
		operation_setting.EpayId = originalEpayID
		operation_setting.EpayKey = originalEpayKey
		operation_setting.PayMethods = originalPayMethods
	})

	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-test-appid"
	operation_setting.PayAddress = "https://pay.example.com/unifiedorder"
	operation_setting.EpayId = "wx-merchant-id"
	operation_setting.EpayKey = "wx-api-key"
	operation_setting.PayMethods = []map[string]string{
		{"type": "alipay", "name": "支付宝"},
		{"type": "wxpay", "name": "微信"},
		{"type": "custom1", "name": "自定义"},
	}

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/user/topup", nil)

	GetTopUpInfo(ctx)

	var response topUpInfoAPIResponse
	require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
	require.True(t, response.Success)
	require.True(t, response.Data.EnableOnlineTopUp)
	require.Len(t, response.Data.PayMethods, 1)
	require.Equal(t, "wxpay", response.Data.PayMethods[0]["type"])
}
