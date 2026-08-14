package controller

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/thanhpk/randstr"
)

type SubscriptionCreemPayRequest struct {
	PlanId int `json:"plan_id"`
}

var createSubscriptionCreemCheckout = genCreemLink

func SubscriptionRequestCreemPay(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}

	var req SubscriptionCreemPayRequest

	// Keep body for debugging consistency (like RequestCreemPay)
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		logger.LogError(c.Request.Context(), fmt.Sprintf("Creem 鐠併垽妲勯弨顖欑帛鐠囬攱鐪扮拠璇插絿婢惰精瑙?error=%q", err.Error()))
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "read query error"})
		return
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))

	if err := c.ShouldBindJSON(&req); err != nil || req.PlanId <= 0 {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "閸欏倹鏆熼柨娆掝嚖"})
		return
	}

	plan, err := model.GetSubscriptionPlanById(req.PlanId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if !plan.Enabled {
		common.ApiErrorMsg(c, "婵傛顦甸張顏勬儙閻?")
		return
	}
	if plan.CreemProductId == "" {
		common.ApiErrorMsg(c, "鐠囥儱顨滄鎰弓闁板秶鐤?CreemProductId")
		return
	}
	if setting.CreemWebhookSecret == "" && !setting.CreemTestMode {
		common.ApiErrorMsg(c, "Creem Webhook 閺堫亪鍘ょ純?")
		return
	}

	userID := c.GetInt("id")
	user, err := model.GetUserById(userID, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	if user == nil {
		common.ApiErrorMsg(c, "閻劍鍩涙稉宥呯摠閸?")
		return
	}

	if err := model.EnsureSubscriptionPurchaseAllowed(userID, plan); err != nil {
		if errors.Is(err, model.ErrSubscriptionPurchaseLimitReached) {
			common.ApiErrorMsg(c, "瀹歌尪鎻崚鎷岊嚉婵傛顦电拹顓濇嫳娑撳﹪妾?")
			return
		}
		common.ApiError(c, err)
		return
	}

	reference := "sub-creem-ref-" + randstr.String(6)
	referenceID := "sub_ref_" + common.Sha1([]byte(reference+time.Now().String()+user.Username))

	order := &model.SubscriptionOrder{
		UserId:          userID,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         referenceID,
		PaymentMethod:   model.PaymentMethodCreem,
		PaymentProvider: model.PaymentProviderCreem,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	if err := model.CreatePendingSubscriptionOrderUnderCap(order, plan); err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "閸掓稑缂撶拋銏犲礋婢惰精瑙?"})
		return
	}

	currency := "USD"
	switch operation_setting.GetGeneralSetting().QuotaDisplayType {
	case operation_setting.QuotaDisplayTypeCNY:
		currency = "CNY"
	case operation_setting.QuotaDisplayTypeUSD:
		currency = "USD"
	default:
		currency = "USD"
	}
	product := &CreemProduct{
		ProductId: plan.CreemProductId,
		Name:      plan.Title,
		Price:     plan.PriceAmount,
		Currency:  currency,
		Quota:     0,
	}

	checkoutURL, err := createSubscriptionCreemCheckout(c.Request.Context(), referenceID, product, user.Email, user.Username)
	if err != nil {
		_ = model.ExpireSubscriptionOrder(referenceID, model.PaymentProviderCreem)
		logger.LogError(c.Request.Context(), fmt.Sprintf("Creem 鐠併垽妲勯弨顖欑帛闁剧偓甯撮崚娑樼紦婢惰精瑙?trade_no=%s product_id=%s error=%q", referenceID, product.ProductId, err.Error()))
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "閹峰鎹ｉ弨顖欑帛婢惰精瑙?"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"checkout_url": checkoutURL,
			"order_id":     referenceID,
		},
	})
}
