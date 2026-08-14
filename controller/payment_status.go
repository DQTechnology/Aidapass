package controller

import (
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/gin-gonic/gin"
)

type subscriptionOrderProviderPayload struct {
	Provider       string `json:"provider"`
	CheckoutIssued *bool  `json:"checkout_issued,omitempty"`
}

type topUpProviderPayload struct {
	Provider string `json:"provider"`
}

func GetWalletPayStatus(c *gin.Context) {
	tradeNo := strings.TrimSpace(c.Query("trade_no"))
	if tradeNo == "" {
		common.ApiErrorMsg(c, "trade_no is required")
		return
	}

	topUp := model.GetTopUpByTradeNoAndUserID(tradeNo, c.GetInt("id"))
	if topUp == nil {
		common.ApiErrorMsg(c, "topup not found")
		return
	}

	status := topUp.Status
	if isNativeWeChatWalletTopUp(topUp) && status == common.TopUpStatusPending {
		status = refreshWalletPayStatusFromWeChat(c.Request.Context(), topUp)
		if refreshedTopUp := model.GetTopUpByTradeNoAndUserID(tradeNo, c.GetInt("id")); refreshedTopUp != nil {
			topUp = refreshedTopUp
			status = topUp.Status
		}
	}

	expireAt := service.ResolveWeChatV2ExpireAt(time.Unix(topUp.CreateTime, 0), time.Time{})
	if isNativeWeChatWalletTopUp(topUp) &&
		status == common.TopUpStatusPending &&
		expireAt.Unix() <= common.GetTimestamp() {
		status = common.TopUpStatusExpired
	}

	common.ApiSuccess(c, gin.H{
		"trade_no":       topUp.TradeNo,
		"status":         status,
		"payment_method": topUp.PaymentMethod,
		"complete_time":  topUp.CompleteTime,
	})
}

func GetSubscriptionPayStatus(c *gin.Context) {
	tradeNo := strings.TrimSpace(c.Query("trade_no"))
	if tradeNo == "" {
		common.ApiErrorMsg(c, "trade_no is required")
		return
	}

	order := model.GetSubscriptionOrderByTradeNoAndUserID(tradeNo, c.GetInt("id"))
	if order == nil {
		common.ApiErrorMsg(c, "subscription order not found")
		return
	}

	status := order.Status
	if isWeChatNativeSubscriptionOrder(order) && status == common.TopUpStatusPending {
		status = refreshSubscriptionPayStatusFromWeChat(c.Request.Context(), order)
		if refreshedOrder := model.GetSubscriptionOrderByTradeNoAndUserID(tradeNo, c.GetInt("id")); refreshedOrder != nil {
			order = refreshedOrder
			status = order.Status
		}
	}

	expireAt := service.ResolveWeChatV2ExpireAt(time.Unix(order.CreateTime, 0), time.Time{})
	if isWeChatNativeSubscriptionOrder(order) &&
		status == common.TopUpStatusPending &&
		expireAt.Unix() <= common.GetTimestamp() {
		status = common.TopUpStatusExpired
	}

	common.ApiSuccess(c, gin.H{
		"trade_no":       order.TradeNo,
		"status":         status,
		"payment_method": order.PaymentMethod,
		"complete_time":  order.CompleteTime,
	})
}

func isWeChatNativeSubscriptionOrder(order *model.SubscriptionOrder) bool {
	if order == nil || order.PaymentMethod != model.PaymentMethodWxpay {
		return false
	}
	payload, ok := parseSubscriptionOrderProviderPayload(order.ProviderPayload)
	if !ok {
		return false
	}
	return strings.TrimSpace(payload.Provider) == setting.PaymentProviderModeWeChatNativeV2
}

func isNativeWeChatWalletTopUp(topUp *model.TopUp) bool {
	if topUp == nil || topUp.PaymentMethod != model.PaymentMethodWxpay {
		return false
	}
	if payload, ok := parseTopUpProviderPayload(topUp.ProviderPayload); ok {
		return strings.TrimSpace(payload.Provider) == setting.PaymentProviderModeWeChatNativeV2
	}
	return model.IsNativeWeChatWalletTradeNo(topUp.TradeNo)
}

func parseSubscriptionOrderProviderPayload(raw string) (subscriptionOrderProviderPayload, bool) {
	if strings.TrimSpace(raw) == "" {
		return subscriptionOrderProviderPayload{}, false
	}

	var payload subscriptionOrderProviderPayload
	if err := common.UnmarshalJsonStr(raw, &payload); err != nil {
		return subscriptionOrderProviderPayload{}, false
	}
	return payload, true
}

func parseTopUpProviderPayload(raw string) (topUpProviderPayload, bool) {
	if strings.TrimSpace(raw) == "" {
		return topUpProviderPayload{}, false
	}

	var payload topUpProviderPayload
	if err := common.UnmarshalJsonStr(raw, &payload); err != nil {
		return topUpProviderPayload{}, false
	}
	return payload, true
}
