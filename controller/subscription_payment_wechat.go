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
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
)

const subscriptionWeChatPayPollIntervalSeconds = 3

var createSubscriptionWeChatUnifiedOrder = requestSubscriptionWeChatUnifiedOrder

func SubscriptionRequestWeChatNative(c *gin.Context) {
	var req SubscriptionEpayPayRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.PlanId <= 0 {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "invalid request"})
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

	plan, err := model.GetSubscriptionPlanById(req.PlanId)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "failed to load subscription plan"})
		return
	}
	if !plan.Enabled {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "subscription plan is not enabled"})
		return
	}
	if plan.PriceAmount < 0.01 {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "payment amount is too small"})
		return
	}

	userID := c.GetInt("id")
	if err := model.EnsureSubscriptionPurchaseAllowed(userID, plan); err != nil {
		if errors.Is(err, model.ErrSubscriptionPurchaseLimitReached) {
			c.JSON(http.StatusOK, gin.H{"message": "error", "data": "subscription purchase limit reached"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "failed to validate subscription purchase limit"})
		return
	}

	createTime := time.Now()
	expireAt := service.ResolveWeChatV2ExpireAt(createTime, time.Time{})
	tradeNo := fmt.Sprintf("SUBUSR%dNO%s%d", userID, common.GetRandomString(6), createTime.Unix())
	weChatProviderPayload := common.GetJsonString(map[string]any{
		"provider":        setting.PaymentProviderModeWeChatNativeV2,
		"checkout_issued": false,
	})

	order := &model.SubscriptionOrder{
		UserId:          userID,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         tradeNo,
		PaymentMethod:   model.PaymentMethodWxpay,
		PaymentProvider: model.PaymentMethodWxpay,
		CreateTime:      createTime.Unix(),
		Status:          common.TopUpStatusPending,
		ProviderPayload: weChatProviderPayload,
	}
	if err := model.CreatePendingSubscriptionOrderUnderCap(order, plan); err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "failed to create order"})
		return
	}

	totalFee := calculateSubscriptionTotalFee(plan.PriceAmount)
	unifiedOrderInput := service.WeChatUnifiedOrderInput{
		AppID:      setting.WeChatAppID,
		MerchantID: operation_setting.EpayId,
		TradeNo:    tradeNo,
		Body:       fmt.Sprintf("SUB:%s", plan.Title),
		TotalFee:   totalFee,
		ClientIP:   c.ClientIP(),
		NotifyURL:  strings.TrimRight(service.GetCallbackAddress(), "/") + "/api/subscription/wechat/notify",
		CreateTime: createTime,
		ExpireAt:   expireAt,
		SignKey:    operation_setting.EpayKey,
	}

	resp, orderErr := createSubscriptionWeChatUnifiedOrder(c.Request.Context(), unifiedOrderInput)
	if orderErr.Err != nil {
		if orderErr.TransportUnknown {
			c.JSON(http.StatusOK, gin.H{
				"message": "error",
				"data": gin.H{
					"provider":              setting.PaymentProviderModeWeChatNativeV2,
					"trade_no":              tradeNo,
					"payment_method":        model.PaymentMethodWxpay,
					"status":                common.TopUpStatusPending,
					"total_fee":             totalFee,
					"expire_at":             expireAt.Unix(),
					"poll_interval_seconds": subscriptionWeChatPayPollIntervalSeconds,
				},
			})
			return
		}

		_ = model.UpdatePendingSubscriptionOrderStatus(tradeNo, model.PaymentMethodWxpay, common.TopUpStatusFailed)
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "failed to create WeChat order"})
		return
	}

	order.ProviderPayload = common.GetJsonString(map[string]any{
		"provider":        setting.PaymentProviderModeWeChatNativeV2,
		"checkout_issued": true,
	})
	if err := order.Update(); err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "failed to persist WeChat checkout state"})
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
			"total_fee":             totalFee,
			"expire_at":             expireAt.Unix(),
			"poll_interval_seconds": subscriptionWeChatPayPollIntervalSeconds,
		},
	})
}

func SubscriptionWeChatNotify(c *gin.Context) {
	payload, err := io.ReadAll(c.Request.Body)
	if err != nil {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "read body failed")
		return
	}

	notify, err := service.ParseWeChatNotify(payload)
	if err != nil {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "parse notify failed")
		return
	}
	if !strings.EqualFold(strings.TrimSpace(notify.ReturnCode), "SUCCESS") ||
		!strings.EqualFold(strings.TrimSpace(notify.ResultCode), "SUCCESS") {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "payment failed")
		return
	}
	if !service.VerifyWeChatNotifySignature(notify, operation_setting.EpayKey) {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "signature error")
		return
	}
	if strings.TrimSpace(notify.AppID) != strings.TrimSpace(setting.WeChatAppID) ||
		strings.TrimSpace(notify.MerchantID) != strings.TrimSpace(operation_setting.EpayId) {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "merchant mismatch")
		return
	}
	if strings.TrimSpace(notify.TradeNo) == "" {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "missing trade no")
		return
	}

	LockOrder(notify.TradeNo)
	defer UnlockOrder(notify.TradeNo)

	order := model.GetSubscriptionOrderByTradeNo(notify.TradeNo)
	if order == nil {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "order not found")
		return
	}
	if order.PaymentMethod != model.PaymentMethodWxpay {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "payment method mismatch")
		return
	}
	if notify.TotalFee != calculateSubscriptionTotalFee(order.Money) {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "amount mismatch")
		return
	}
	if order.Status == common.TopUpStatusSuccess {
		writeSubscriptionWeChatNotifyReply(c, "SUCCESS", "OK")
		return
	}
	if order.Status != common.TopUpStatusPending {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "invalid order status")
		return
	}

	if err := model.CompleteSubscriptionOrder(order.TradeNo, common.GetJsonString(notify), model.PaymentMethodWxpay); err != nil {
		writeSubscriptionWeChatNotifyReply(c, "FAIL", "complete order failed")
		return
	}
	writeSubscriptionWeChatNotifyReply(c, "SUCCESS", "OK")
}

func requestSubscriptionWeChatUnifiedOrder(ctx context.Context, input service.WeChatUnifiedOrderInput) (*service.WeChatUnifiedOrderResponse, service.UnifiedOrderError) {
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
		return nil, classifySubscriptionWeChatUnifiedOrderError(err)
	}
	defer httpResp.Body.Close()

	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, classifySubscriptionWeChatUnifiedOrderError(err)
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

func classifySubscriptionWeChatUnifiedOrderError(err error) service.UnifiedOrderError {
	if err == nil {
		return service.UnifiedOrderError{}
	}
	if isSubscriptionWeChatTransportUnknownError(err) {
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

func isSubscriptionWeChatTransportUnknownError(err error) bool {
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

func writeSubscriptionWeChatNotifyReply(c *gin.Context, returnCode string, returnMsg string) {
	reply, err := service.MarshalWeChatV2XML(service.BuildWeChatNotifyReply(returnCode, returnMsg))
	if err != nil {
		c.String(http.StatusOK, "<xml><return_code>FAIL</return_code><return_msg>marshal reply failed</return_msg></xml>")
		return
	}
	c.Header("Content-Type", "application/xml; charset=utf-8")
	c.Status(http.StatusOK)
	_, _ = c.Writer.Write(reply)
}

func calculateSubscriptionTotalFee(payMoney float64) int64 {
	return int64(math.Round(payMoney * 100))
}
