package controller

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	neturl "net/url"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

const (
	walletWeChatPayPollIntervalSeconds = 3
)

var createWalletWeChatUnifiedOrder = requestWalletWeChatUnifiedOrder

func RequestWeChatNativeTopUp(c *gin.Context) {
	var req EpayRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "invalid request"})
		return
	}
	if req.Amount < getMinTopup() {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": fmt.Sprintf("amount must be at least %d", getMinTopup())})
		return
	}
	if req.PaymentMethod != model.PaymentMethodWxpay {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "payment_method must be wxpay in WeChat mode"})
		return
	}
	if !isWechatNativeV2WebhookConfigured() {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "wechat pay is not configured"})
		return
	}
	if !operation_setting.ContainsPayMethod(model.PaymentMethodWxpay) {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "payment_method is not enabled"})
		return
	}

	userID := c.GetInt("id")
	user, err := model.GetUserById(userID, false)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "failed to load user"})
		return
	}

	payMoney := getPayMoney(req.Amount, user.Group)
	if payMoney < 0.01 {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "payment amount is too small"})
		return
	}

	createTime := time.Now()
	expireAt := service.ResolveWeChatV2ExpireAt(createTime, time.Time{})
	tradeNo := fmt.Sprintf("%s%dNO%s%d", model.NativeWeChatWalletTradeNoPrefix, userID, common.GetRandomString(6), createTime.Unix())

	amount := req.Amount
	if operation_setting.GetQuotaDisplayType() == operation_setting.QuotaDisplayTypeTokens {
		dAmount := decimal.NewFromInt(amount)
		dQuotaPerUnit := decimal.NewFromFloat(common.QuotaPerUnit)
		amount = dAmount.Div(dQuotaPerUnit).IntPart()
	}

	topUp := &model.TopUp{
		UserId:          userID,
		Amount:          amount,
		Money:           payMoney,
		TradeNo:         tradeNo,
		PaymentMethod:   model.PaymentMethodWxpay,
		PaymentProvider: model.PaymentMethodWxpay,
		CreateTime:      createTime.Unix(),
		Status:          common.TopUpStatusPending,
		ProviderPayload: common.GetJsonString(map[string]string{
			"provider": setting.PaymentProviderModeWeChatNativeV2,
		}),
	}
	if err := topUp.Insert(); err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "failed to create order"})
		return
	}

	unifiedOrderInput := service.WeChatUnifiedOrderInput{
		AppID:      setting.WeChatAppID,
		MerchantID: operation_setting.EpayId,
		TradeNo:    tradeNo,
		Body:       fmt.Sprintf("TUC%d", req.Amount),
		TotalFee:   int64(math.Round(payMoney * 100)),
		ClientIP:   c.ClientIP(),
		NotifyURL:  strings.TrimRight(service.GetCallbackAddress(), "/") + "/api/user/wechat/notify",
		CreateTime: createTime,
		ExpireAt:   expireAt,
		SignKey:    operation_setting.EpayKey,
	}

	resp, orderErr := createWalletWeChatUnifiedOrder(c.Request.Context(), unifiedOrderInput)
	if orderErr.Err != nil {
		if orderErr.TransportUnknown {
			c.JSON(http.StatusOK, gin.H{
				"message": "error",
				"data": gin.H{
					"provider":              setting.PaymentProviderModeWeChatNativeV2,
					"trade_no":              tradeNo,
					"payment_method":        model.PaymentMethodWxpay,
					"status":                common.TopUpStatusPending,
					"expire_at":             expireAt.Unix(),
					"poll_interval_seconds": walletWeChatPayPollIntervalSeconds,
				},
			})
			return
		}

		_ = model.UpdatePendingTopUpStatus(tradeNo, model.PaymentMethodWxpay, common.TopUpStatusFailed)
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "failed to create WeChat order"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"provider":              setting.PaymentProviderModeWeChatNativeV2,
			"display_mode":          "qr_code",
			"trade_no":              tradeNo,
			"payment_method":        model.PaymentMethodWxpay,
			"code_url":              resp.CodeURL,
			"total_fee":             unifiedOrderInput.TotalFee,
			"expire_at":             expireAt.Unix(),
			"poll_interval_seconds": walletWeChatPayPollIntervalSeconds,
		},
	})
}

func requestWalletWeChatUnifiedOrder(ctx context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
	if strings.TrimSpace(operation_setting.PayAddress) == "" {
		return nil, service.UnifiedOrderError{
			Err:             errors.New("missing WeChat pay address"),
			BusinessFailure: true,
		}
	}

	requestPayload := service.BuildWeChatUnifiedOrderRequest(input)
	requestBody, err := service.MarshalWeChatV2XML(requestPayload)
	if err != nil {
		return nil, service.UnifiedOrderError{
			Err:             err,
			BusinessFailure: true,
		}
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, operation_setting.PayAddress, bytes.NewReader(requestBody))
	if err != nil {
		return nil, service.UnifiedOrderError{
			Err:             err,
			BusinessFailure: true,
		}
	}
	httpReq.Header.Set("Content-Type", "text/xml; charset=utf-8")

	client := service.GetHttpClient()
	if client == nil {
		client = http.DefaultClient
	}

	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, classifyWalletWeChatUnifiedOrderError(err)
	}
	defer httpResp.Body.Close()

	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, classifyWalletWeChatUnifiedOrderError(err)
	}

	response, err := service.ParseWeChatUnifiedOrderResponse(responseBody)
	if err != nil {
		return nil, service.UnifiedOrderError{
			Err:             err,
			BusinessFailure: true,
		}
	}

	if classified := service.ClassifyWeChatUnifiedOrderResponse(response); classified.Err != nil {
		return nil, classified
	}
	if strings.TrimSpace(input.SignKey) != "" && !service.VerifyWeChatUnifiedOrderResponseSignature(response, input.SignKey) {
		return nil, service.UnifiedOrderError{
			Err:             errors.New("invalid WeChat unified order signature"),
			BusinessFailure: true,
		}
	}
	if strings.TrimSpace(response.CodeURL) == "" {
		return nil, service.UnifiedOrderError{
			Err:             errors.New("missing WeChat code_url"),
			BusinessFailure: true,
		}
	}
	return response, service.UnifiedOrderError{}
}

func classifyWalletWeChatUnifiedOrderError(err error) service.UnifiedOrderError {
	if err == nil {
		return service.UnifiedOrderError{}
	}
	if isWalletWeChatTransportUnknownError(err) {
		return service.UnifiedOrderError{
			Err:              err,
			TransportUnknown: true,
		}
	}
	return service.UnifiedOrderError{
		Err:             err,
		BusinessFailure: true,
	}
}

func WeChatTopUpNotify(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		writeWeChatTopUpNotifyReply(c, "FAIL", "read body failed")
		return
	}

	notify, err := service.ParseWeChatNotify(payload)
	if err != nil {
		writeWeChatTopUpNotifyReply(c, "FAIL", "parse notify failed")
		return
	}
	if !strings.EqualFold(strings.TrimSpace(notify.ReturnCode), "SUCCESS") ||
		!strings.EqualFold(strings.TrimSpace(notify.ResultCode), "SUCCESS") {
		writeWeChatTopUpNotifyReply(c, "FAIL", "payment failed")
		return
	}
	if !service.VerifyWeChatNotifySignature(notify, operation_setting.EpayKey) {
		writeWeChatTopUpNotifyReply(c, "FAIL", "signature error")
		return
	}
	if strings.TrimSpace(notify.AppID) != strings.TrimSpace(setting.WeChatAppID) ||
		strings.TrimSpace(notify.MerchantID) != strings.TrimSpace(operation_setting.EpayId) {
		writeWeChatTopUpNotifyReply(c, "FAIL", "merchant mismatch")
		return
	}
	if strings.TrimSpace(notify.TradeNo) == "" {
		writeWeChatTopUpNotifyReply(c, "FAIL", "missing trade no")
		return
	}

	LockOrder(notify.TradeNo)
	defer UnlockOrder(notify.TradeNo)

	topUp := model.GetTopUpByTradeNo(notify.TradeNo)
	if topUp == nil {
		writeWeChatTopUpNotifyReply(c, "FAIL", "order not found")
		return
	}
	if topUp.PaymentMethod != model.PaymentMethodWxpay {
		writeWeChatTopUpNotifyReply(c, "FAIL", "payment method mismatch")
		return
	}

	expectedTotalFee := calculateTopUpTotalFee(topUp.Money)
	if notify.TotalFee != expectedTotalFee {
		writeWeChatTopUpNotifyReply(c, "FAIL", "amount mismatch")
		return
	}

	if topUp.Status == common.TopUpStatusSuccess {
		writeWeChatTopUpNotifyReply(c, "SUCCESS", "OK")
		return
	}
	if topUp.Status != common.TopUpStatusPending {
		writeWeChatTopUpNotifyReply(c, "FAIL", "invalid order status")
		return
	}

	quotaToAdd := calculateTopUpQuota(topUp.Amount)
	completedTopUp, completedNow, err := model.CompletePendingTopUpWithQuota(topUp.TradeNo, model.PaymentMethodWxpay, quotaToAdd)
	if err != nil {
		logger.LogError(c.Request.Context(), fmt.Sprintf("wechat topup notify increase quota failed trade_no=%s user_id=%d quota_to_add=%d error=%q", topUp.TradeNo, topUp.UserId, quotaToAdd, err.Error()))
		writeWeChatTopUpNotifyReply(c, "FAIL", "increase quota failed")
		return
	}
	if !completedNow {
		writeWeChatTopUpNotifyReply(c, "SUCCESS", "OK")
		return
	}

	model.RecordTopupLog(
		completedTopUp.UserId,
		fmt.Sprintf("使用微信支付充值成功，充值金额：%v，支付金额：%f", logger.LogQuota(quotaToAdd), topUp.Money),
		c.ClientIP(),
		completedTopUp.PaymentMethod,
		model.PaymentMethodWxpay,
	)
	writeWeChatTopUpNotifyReply(c, "SUCCESS", "OK")
}

func isWalletWeChatTransportUnknownError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}

	var urlErr *neturl.Error
	if errors.As(err, &urlErr) && urlErr.Timeout() {
		return true
	}

	var netErr net.Error
	if errors.As(err, &netErr) && (netErr.Timeout() || netErr.Temporary()) {
		return true
	}

	message := strings.ToLower(err.Error())
	return strings.Contains(message, "connection reset by peer") ||
		strings.Contains(message, "broken pipe") ||
		strings.Contains(message, "use of closed network connection")
}

func writeWeChatTopUpNotifyReply(c *gin.Context, returnCode string, returnMsg string) {
	reply, err := service.MarshalWeChatV2XML(service.BuildWeChatNotifyReply(returnCode, returnMsg))
	if err != nil {
		c.String(http.StatusOK, "<xml><return_code>FAIL</return_code><return_msg>marshal reply failed</return_msg></xml>")
		return
	}
	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write(reply)
}

func calculateTopUpTotalFee(payMoney float64) int64 {
	return int64(math.Round(payMoney * 100))
}

func calculateTopUpQuota(amount int64) int {
	dAmount := decimal.NewFromInt(amount)
	dQuotaPerUnit := decimal.NewFromFloat(common.QuotaPerUnit)
	return int(dAmount.Mul(dQuotaPerUnit).IntPart())
}
