package controller

import (
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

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
	expireAt := service.ResolveWeChatV2ExpireAt(time.Unix(topUp.CreateTime, 0), time.Time{})
	if status == common.TopUpStatusPending && expireAt.Unix() <= common.GetTimestamp() {
		status = common.TopUpStatusExpired
	}

	common.ApiSuccess(c, gin.H{
		"trade_no":       topUp.TradeNo,
		"status":         status,
		"payment_method": topUp.PaymentMethod,
		"complete_time":  topUp.CompleteTime,
	})
}
