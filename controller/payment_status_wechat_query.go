package controller

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
)

const (
	weChatOrderQueryInitialDelaySeconds = int64(10)
	weChatOrderQueryCooldownSeconds     = int64(5)
	weChatOrderQueryGateway             = "https://api.mch.weixin.qq.com/pay/orderquery"
)

type weChatOrderQueryContext struct {
	TradeNo          string
	AppID            string
	MerchantID       string
	SignKey          string
	ExpectedTotalFee int64
}

var queryWeChatOrderForStatus = requestWeChatOrderQueryForStatus

func requestWeChatOrderQueryForStatus(ctx context.Context, q weChatOrderQueryContext) (*service.WeChatOrderQueryResponse, error) {
	requestPayload := service.BuildWeChatOrderQueryRequest(service.WeChatOrderQueryInput{
		AppID:      q.AppID,
		MerchantID: q.MerchantID,
		TradeNo:    q.TradeNo,
		SignKey:    q.SignKey,
	})

	requestBody, err := service.MarshalWeChatV2XML(requestPayload)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, weChatOrderQueryGateway, bytes.NewReader(requestBody))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "text/xml; charset=utf-8")

	client := service.GetHttpClient()
	if client == nil {
		client = http.DefaultClient
	}

	httpResp, err := client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer httpResp.Body.Close()

	responseBody, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, err
	}

	response, err := service.ParseWeChatOrderQueryResponse(responseBody)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(q.SignKey) != "" && !service.VerifyWeChatOrderQueryResponseSignature(response, q.SignKey) {
		return nil, errors.New("invalid WeChat order query signature")
	}

	return response, nil
}

func refreshWalletPayStatusFromWeChat(ctx context.Context, topUp *model.TopUp) string {
	if topUp == nil {
		return common.TopUpStatusPending
	}
	if !isNativeWeChatWalletTopUp(topUp) || topUp.Status != common.TopUpStatusPending {
		return topUp.Status
	}

	now := model.GetDBTimestamp()
	expireAt := service.ResolveWeChatV2ExpireAt(time.Unix(topUp.CreateTime, 0), time.Time{})
	if expireAt.Unix() <= now {
		return common.TopUpStatusPending
	}

	claimedTopUp, claimed, err := model.ClaimTopUpProviderQueryWindow(
		topUp.TradeNo,
		topUp.UserId,
		now,
		weChatOrderQueryInitialDelaySeconds,
		weChatOrderQueryCooldownSeconds,
	)
	if err != nil || !claimed {
		return common.TopUpStatusPending
	}
	topUp = claimedTopUp

	response, err := queryWeChatOrderForStatus(ctx, weChatOrderQueryContext{
		TradeNo:          topUp.TradeNo,
		AppID:            setting.WeChatAppID,
		MerchantID:       operation_setting.EpayId,
		SignKey:          operation_setting.EpayKey,
		ExpectedTotalFee: calculateTopUpTotalFee(topUp.Money),
	})
	if err != nil || response == nil {
		return common.TopUpStatusPending
	}
	if !strings.EqualFold(strings.TrimSpace(response.ReturnCode), "SUCCESS") ||
		!strings.EqualFold(strings.TrimSpace(response.ResultCode), "SUCCESS") {
		return common.TopUpStatusPending
	}
	if tradeNo := strings.TrimSpace(response.TradeNo); tradeNo != "" && tradeNo != topUp.TradeNo {
		return common.TopUpStatusPending
	}
	if appID := strings.TrimSpace(response.AppID); appID != "" && appID != strings.TrimSpace(setting.WeChatAppID) {
		return common.TopUpStatusPending
	}
	if merchantID := strings.TrimSpace(response.MerchantID); merchantID != "" && merchantID != strings.TrimSpace(operation_setting.EpayId) {
		return common.TopUpStatusPending
	}

	switch service.MapWeChatTradeStateToLocalAction(response.TradeState) {
	case service.WeChatOrderQueryActionSuccess:
		return reconcileSuccessfulWeChatWalletTopUp(ctx, topUp.TradeNo, response.TotalFee)
	case service.WeChatOrderQueryActionFailed:
		return reconcileFailedWeChatWalletTopUp(topUp.TradeNo)
	default:
		return common.TopUpStatusPending
	}
}

func reconcileSuccessfulWeChatWalletTopUp(ctx context.Context, tradeNo string, totalFee int64) string {
	LockOrder(tradeNo)
	defer UnlockOrder(tradeNo)

	topUp := model.GetTopUpByTradeNo(tradeNo)
	if topUp == nil {
		return common.TopUpStatusPending
	}
	if topUp.Status == common.TopUpStatusSuccess {
		return common.TopUpStatusSuccess
	}
	if topUp.Status != common.TopUpStatusPending || !isNativeWeChatWalletTopUp(topUp) || topUp.PaymentMethod != model.PaymentMethodWxpay {
		return topUp.Status
	}

	expectedTotalFee := calculateTopUpTotalFee(topUp.Money)
	if totalFee != expectedTotalFee {
		logger.LogError(ctx, fmt.Sprintf("wechat wallet status query amount mismatch trade_no=%s expected_total_fee=%d actual_total_fee=%d", topUp.TradeNo, expectedTotalFee, totalFee))
		return common.TopUpStatusPending
	}

	quotaToAdd := calculateTopUpQuota(topUp.Amount)
	completedTopUp, completedNow, err := model.CompletePendingTopUpWithQuota(topUp.TradeNo, model.PaymentMethodWxpay, quotaToAdd)
	if err != nil {
		logger.LogError(ctx, fmt.Sprintf("wechat wallet status query reconcile failed trade_no=%s user_id=%d quota_to_add=%d error=%q", topUp.TradeNo, topUp.UserId, quotaToAdd, err.Error()))
		return currentWalletTopUpStatus(topUp.TradeNo)
	}
	if completedNow {
		model.RecordTopupLog(
			completedTopUp.UserId,
			fmt.Sprintf("WeChat wallet topup completed via status query, quota: %v, amount: %f", logger.LogQuota(quotaToAdd), topUp.Money),
			"",
			completedTopUp.PaymentMethod,
			model.PaymentMethodWxpay,
		)
	}
	return common.TopUpStatusSuccess
}

func reconcileFailedWeChatWalletTopUp(tradeNo string) string {
	LockOrder(tradeNo)
	defer UnlockOrder(tradeNo)

	topUp := model.GetTopUpByTradeNo(tradeNo)
	if topUp == nil {
		return common.TopUpStatusPending
	}
	if topUp.Status == common.TopUpStatusSuccess {
		return common.TopUpStatusSuccess
	}
	if topUp.Status != common.TopUpStatusPending || !isNativeWeChatWalletTopUp(topUp) || topUp.PaymentMethod != model.PaymentMethodWxpay {
		return topUp.Status
	}

	if err := model.UpdatePendingTopUpStatus(topUp.TradeNo, model.PaymentMethodWxpay, common.TopUpStatusFailed); err != nil {
		return currentWalletTopUpStatus(topUp.TradeNo)
	}
	return common.TopUpStatusFailed
}

func currentWalletTopUpStatus(tradeNo string) string {
	topUp := model.GetTopUpByTradeNo(tradeNo)
	if topUp == nil {
		return common.TopUpStatusPending
	}
	return topUp.Status
}
