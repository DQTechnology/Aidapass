package controller

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/logger"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/gin-gonic/gin"
	"github.com/stripe/stripe-go/v81"
	"github.com/stripe/stripe-go/v81/checkout/session"
	"github.com/thanhpk/randstr"
)

type SubscriptionStripePayRequest struct {
	PlanId int `json:"plan_id"`
}

var createSubscriptionStripeCheckout = genStripeSubscriptionLink

func SubscriptionRequestStripePay(c *gin.Context) {
	if !requirePaymentCompliance(c) {
		return
	}

	var req SubscriptionStripePayRequest
	if err := c.ShouldBindJSON(&req); err != nil || req.PlanId <= 0 {
		common.ApiErrorMsg(c, "閸欏倹鏆熼柨娆掝嚖")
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
	if plan.StripePriceId == "" {
		common.ApiErrorMsg(c, "鐠囥儱顨滄鎰弓闁板秶鐤?StripePriceId")
		return
	}
	if !strings.HasPrefix(setting.StripeApiSecret, "sk_") && !strings.HasPrefix(setting.StripeApiSecret, "rk_") {
		common.ApiErrorMsg(c, "Stripe 閺堫亪鍘ょ純顔藉灗鐎靛棝鎸滈弮鐘虫櫏")
		return
	}
	if setting.StripeWebhookSecret == "" {
		common.ApiErrorMsg(c, "Stripe Webhook 閺堫亪鍘ょ純?")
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

	reference := fmt.Sprintf("sub-stripe-ref-%d-%d-%s", user.Id, time.Now().UnixMilli(), randstr.String(4))
	referenceID := "sub_ref_" + common.Sha1([]byte(reference))

	order := &model.SubscriptionOrder{
		UserId:          userID,
		PlanId:          plan.Id,
		Money:           plan.PriceAmount,
		TradeNo:         referenceID,
		PaymentMethod:   model.PaymentMethodStripe,
		PaymentProvider: model.PaymentProviderStripe,
		CreateTime:      time.Now().Unix(),
		Status:          common.TopUpStatusPending,
	}
	if err := model.CreatePendingSubscriptionOrderUnderCap(order, plan); err != nil {
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "閸掓稑缂撶拋銏犲礋婢惰精瑙?"})
		return
	}

	payLink, err := createSubscriptionStripeCheckout(referenceID, user.StripeCustomer, user.Email, plan.StripePriceId)
	if err != nil {
		_ = model.ExpireSubscriptionOrder(referenceID, model.PaymentProviderStripe)
		logger.LogError(c.Request.Context(), fmt.Sprintf("Stripe 鐠併垽妲勯弨顖欑帛闁剧偓甯撮崚娑樼紦婢惰精瑙?trade_no=%s plan_id=%d error=%q", referenceID, plan.Id, err.Error()))
		c.JSON(http.StatusOK, gin.H{"message": "error", "data": "閹峰鎹ｉ弨顖欑帛婢惰精瑙?"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "success",
		"data": gin.H{
			"pay_link": payLink,
		},
	})
}

func genStripeSubscriptionLink(referenceID string, customerID string, email string, priceID string) (string, error) {
	stripe.Key = setting.StripeApiSecret

	params := &stripe.CheckoutSessionParams{
		ClientReferenceID: stripe.String(referenceID),
		SuccessURL:        stripe.String(paymentReturnPath("/console/topup")),
		CancelURL:         stripe.String(paymentReturnPath("/console/topup")),
		LineItems: []*stripe.CheckoutSessionLineItemParams{
			{
				Price:    stripe.String(priceID),
				Quantity: stripe.Int64(1),
			},
		},
		Mode: stripe.String(string(stripe.CheckoutSessionModeSubscription)),
	}

	if customerID == "" {
		if email != "" {
			params.CustomerEmail = stripe.String(email)
		}
		params.CustomerCreation = stripe.String(string(stripe.CheckoutSessionCustomerCreationAlways))
	} else {
		params.Customer = stripe.String(customerID)
	}

	result, err := session.New(params)
	if err != nil {
		return "", err
	}
	return result.URL, nil
}
