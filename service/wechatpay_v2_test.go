package service

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

const (
	weChatV2TestSignKey                  = "secret"
	weChatV2GenericExpectedSign          = "BC4867FD816E11C30532886E44645AF6"
	weChatV2UnifiedOrderExpectedSign     = "FDBF85580743A3CFC77097C7CBB23DA5"
	weChatV2UnifiedOrderZeroSign         = "EE0BD6C8C206592017A9341E145CAE51"
	weChatV2NotifyExpectedSign           = "5479A4688786970335057BCA62E90C5D"
	weChatV2UnifiedOrderRespExpectedSign = "FB50742515B67EB32D06CDCCF0DDB9C1"
)

var weChatV2FixtureExpireAt = time.Date(2026, 2, 3, 4, 0, 0, 0, time.FixedZone("CST", 8*60*60))

type weChatV2UnifiedOrderFixture struct {
	input          WeChatUnifiedOrderInput
	expectedValues map[string]string
	expectedSign   string
	expectedXML    string
}

var weChatV2UnifiedOrderSignedFixture = weChatV2UnifiedOrderFixture{
	input: WeChatUnifiedOrderInput{
		AppID:      "wx123",
		MerchantID: "mch123",
		NonceStr:   "nonce-fixed",
		TradeNo:    "USR1NOWX123",
		Body:       "TopUp 100",
		TotalFee:   100,
		ClientIP:   "127.0.0.1",
		NotifyURL:  "https://example.com/api/user/wechat/notify",
		ExpireAt:   weChatV2FixtureExpireAt,
		SignKey:    weChatV2TestSignKey,
	},
	expectedValues: map[string]string{
		"appid":            "wx123",
		"body":             "TopUp 100",
		"mch_id":           "mch123",
		"nonce_str":        "nonce-fixed",
		"notify_url":       "https://example.com/api/user/wechat/notify",
		"out_trade_no":     "USR1NOWX123",
		"product_id":       "USR1NOWX123",
		"spbill_create_ip": "127.0.0.1",
		"time_expire":      "20260203040000",
		"total_fee":        "100",
		"trade_type":       "NATIVE",
	},
	expectedSign: weChatV2UnifiedOrderExpectedSign,
	expectedXML:  `<xml><appid>wx123</appid><mch_id>mch123</mch_id><nonce_str>nonce-fixed</nonce_str><body>TopUp 100</body><out_trade_no>USR1NOWX123</out_trade_no><product_id>USR1NOWX123</product_id><total_fee>100</total_fee><spbill_create_ip>127.0.0.1</spbill_create_ip><notify_url>https://example.com/api/user/wechat/notify</notify_url><trade_type>NATIVE</trade_type><time_expire>20260203040000</time_expire><sign>FDBF85580743A3CFC77097C7CBB23DA5</sign></xml>`,
}

var weChatV2UnifiedOrderZeroFixture = weChatV2UnifiedOrderFixture{
	input: WeChatUnifiedOrderInput{
		AppID:      "wx123",
		MerchantID: "mch123",
		NonceStr:   "nonce-zero",
		TradeNo:    "ZERO123",
		Body:       "Zero value order",
		TotalFee:   0,
		ClientIP:   "127.0.0.1",
		NotifyURL:  "https://example.com/api/user/wechat/notify",
		ExpireAt:   weChatV2FixtureExpireAt,
		SignKey:    weChatV2TestSignKey,
	},
	expectedValues: map[string]string{
		"appid":            "wx123",
		"body":             "Zero value order",
		"mch_id":           "mch123",
		"nonce_str":        "nonce-zero",
		"notify_url":       "https://example.com/api/user/wechat/notify",
		"out_trade_no":     "ZERO123",
		"product_id":       "ZERO123",
		"spbill_create_ip": "127.0.0.1",
		"time_expire":      "20260203040000",
		"total_fee":        "0",
		"trade_type":       "NATIVE",
	},
	expectedSign: weChatV2UnifiedOrderZeroSign,
	expectedXML:  `<xml><appid>wx123</appid><mch_id>mch123</mch_id><nonce_str>nonce-zero</nonce_str><body>Zero value order</body><out_trade_no>ZERO123</out_trade_no><product_id>ZERO123</product_id><total_fee>0</total_fee><spbill_create_ip>127.0.0.1</spbill_create_ip><notify_url>https://example.com/api/user/wechat/notify</notify_url><trade_type>NATIVE</trade_type><time_expire>20260203040000</time_expire><sign>EE0BD6C8C206592017A9341E145CAE51</sign></xml>`,
}

const weChatV2NotifyFixtureXML = `<xml>
  <return_code>SUCCESS</return_code>
  <appid>wx123</appid>
  <mch_id>mch123</mch_id>
  <nonce_str>notify-nonce</nonce_str>
  <sign>5479A4688786970335057BCA62E90C5D</sign>
  <result_code>SUCCESS</result_code>
  <trade_type>NATIVE</trade_type>
  <total_fee>100</total_fee>
  <cash_fee>100</cash_fee>
  <transaction_id>WXN123</transaction_id>
  <out_trade_no>T123</out_trade_no>
</xml>`

var weChatV2NotifyFixtureValues = map[string]string{
	"appid":          "wx123",
	"cash_fee":       "100",
	"mch_id":         "mch123",
	"nonce_str":      "notify-nonce",
	"out_trade_no":   "T123",
	"result_code":    "SUCCESS",
	"return_code":    "SUCCESS",
	"total_fee":      "100",
	"trade_type":     "NATIVE",
	"transaction_id": "WXN123",
}

const weChatV2UnifiedOrderResponseFixtureXML = `<xml>
  <return_code>SUCCESS</return_code>
  <appid>wx123</appid>
  <mch_id>mch123</mch_id>
  <nonce_str>response-nonce</nonce_str>
  <sign>FB50742515B67EB32D06CDCCF0DDB9C1</sign>
  <result_code>SUCCESS</result_code>
  <trade_type>NATIVE</trade_type>
  <prepay_id>prepay-1</prepay_id>
  <code_url>weixin://wxpay/bizpayurl?pr=token</code_url>
</xml>`

var weChatV2UnifiedOrderResponseFixtureValues = map[string]string{
	"appid":       "wx123",
	"code_url":    "weixin://wxpay/bizpayurl?pr=token",
	"mch_id":      "mch123",
	"nonce_str":   "response-nonce",
	"prepay_id":   "prepay-1",
	"result_code": "SUCCESS",
	"return_code": "SUCCESS",
	"trade_type":  "NATIVE",
}

func TestBuildUnifiedOrderRequestIncludesNativeFields(t *testing.T) {
	req := BuildWeChatUnifiedOrderRequest(WeChatUnifiedOrderInput{
		AppID:      "wx123",
		MerchantID: "mch123",
		TradeNo:    "USR1NOWX123",
		Body:       "TopUp 100",
		TotalFee:   100,
		ClientIP:   "127.0.0.1",
		NotifyURL:  "https://example.com/api/user/wechat/notify",
		ExpireAt:   weChatV2FixtureExpireAt,
	})

	require.Equal(t, "wx123", req.AppID)
	require.Equal(t, "mch123", req.MerchantID)
	require.NotEmpty(t, req.NonceStr)
	require.Equal(t, "NATIVE", req.TradeType)
	require.Equal(t, "TopUp 100", req.Body)
	require.Equal(t, "USR1NOWX123", req.TradeNo)
	require.Equal(t, "USR1NOWX123", req.ProductID)
	require.EqualValues(t, 100, req.TotalFee)
	require.Equal(t, "127.0.0.1", req.ClientIP)
	require.Equal(t, "https://example.com/api/user/wechat/notify", req.NotifyURL)
	require.Equal(t, "20260203040000", req.TimeExpire)
}

func TestBuildUnifiedOrderRequestSignsWhenSignKeyProvided(t *testing.T) {
	t.Run("uses fixed canonical request fixture", func(t *testing.T) {
		req := BuildWeChatUnifiedOrderRequest(weChatV2UnifiedOrderSignedFixture.input)

		require.Equal(t, "nonce-fixed", req.NonceStr)
		require.Equal(t, weChatV2UnifiedOrderSignedFixture.expectedSign, req.Sign)
		require.Equal(t, weChatV2UnifiedOrderSignedFixture.expectedValues, req.SignableValues())
		require.NotContains(t, req.SignableValues(), "sign")

		payload, err := MarshalWeChatV2XML(req)
		require.NoError(t, err)
		require.Equal(t, weChatV2UnifiedOrderSignedFixture.expectedXML, string(payload))
	})

	t.Run("preserves zero value fields in signed payload", func(t *testing.T) {
		req := BuildWeChatUnifiedOrderRequest(weChatV2UnifiedOrderZeroFixture.input)

		require.Equal(t, weChatV2UnifiedOrderZeroFixture.expectedSign, req.Sign)
		require.Equal(t, weChatV2UnifiedOrderZeroFixture.expectedValues, req.SignableValues())
		require.Equal(t, "0", req.SignableValues()["total_fee"])
		require.NotContains(t, req.SignableValues(), "sign")

		payload, err := MarshalWeChatV2XML(req)
		require.NoError(t, err)
		require.Equal(t, weChatV2UnifiedOrderZeroFixture.expectedXML, string(payload))
		require.Contains(t, string(payload), "<total_fee>0</total_fee>")
	})
}

func TestClassifyUnifiedOrderTransportErrorAsPending(t *testing.T) {
	classified := classifyUnifiedOrderError(context.DeadlineExceeded)

	require.True(t, classified.TransportUnknown)
	require.False(t, classified.BusinessFailure)
	require.ErrorIs(t, classified.Err, context.DeadlineExceeded)
}

func TestSignWeChatV2(t *testing.T) {
	signature := signWeChatV2(map[string]string{
		"appid":        "wx123",
		"body":         "TopUp",
		"mch_id":       "mch123",
		"nonce_str":    "nonce",
		"out_trade_no": "T123",
		"total_fee":    "100",
		"trade_type":   "NATIVE",
		"attach":       "   ",
	}, weChatV2TestSignKey)

	require.Equal(t, "E776AF44E28721851CE7E1A77A0ED862", signature)
}

func TestSignWeChatV2DefensivelyIgnoresSignField(t *testing.T) {
	values := map[string]string{
		"appid":        "wx123",
		"mch_id":       "mch123",
		"nonce_str":    "nonce",
		"out_trade_no": "T123",
		"sign":         "EXTRA",
	}

	canonical := canonicalWeChatV2SignableValues(values)

	require.NotContains(t, canonical, "sign")
	require.Equal(t,
		signWeChatV2(canonical, weChatV2TestSignKey),
		signWeChatV2(values, weChatV2TestSignKey),
	)
}

func TestVerifyWeChatNotifySignature(t *testing.T) {
	notify, err := ParseWeChatNotify([]byte(weChatV2NotifyFixtureXML))
	require.NoError(t, err)

	require.Equal(t, weChatV2NotifyFixtureValues, notify.SignableValues())
	require.NotContains(t, notify.SignableValues(), "sign")
	require.True(t, VerifyWeChatNotifySignature(notify, weChatV2TestSignKey))

	notify.Sign = "BAD"
	require.False(t, VerifyWeChatNotifySignature(notify, weChatV2TestSignKey))
}

func TestVerifyWeChatV2SignatureNormalizesIncomingSignature(t *testing.T) {
	values := map[string]string{
		"appid":       "wx123",
		"mch_id":      "mch123",
		"nonce_str":   "nonce-1",
		"return_code": "SUCCESS",
	}

	require.True(t, verifyWeChatV2Signature(values, "  "+strings.ToLower(weChatV2GenericExpectedSign)+"  ", weChatV2TestSignKey))
}

func TestVerifyWeChatNotifySignatureNormalizesIncomingSignature(t *testing.T) {
	notify, err := ParseWeChatNotify([]byte(weChatV2NotifyFixtureXML))
	require.NoError(t, err)
	notify.Sign = "  " + strings.ToLower(weChatV2NotifyExpectedSign) + "  "

	require.True(t, VerifyWeChatNotifySignature(notify, weChatV2TestSignKey))
}

func TestWeChatNotifySignableValuesIncludeZeroAmounts(t *testing.T) {
	notify := &WeChatPayV2Notify{
		AppID:      "wx123",
		MerchantID: "mch123",
		NonceStr:   "nonce-1",
		ReturnCode: "SUCCESS",
		ResultCode: "SUCCESS",
		TradeNo:    "T123",
		TotalFee:   0,
		CashFee:    0,
	}

	values := notify.SignableValues()

	require.Equal(t, "0", values["total_fee"])
	require.Equal(t, "0", values["cash_fee"])
}

func TestMarshalAndParseWeChatV2XML(t *testing.T) {
	reply := BuildWeChatNotifyReply("SUCCESS", "OK")

	payload, err := MarshalWeChatV2XML(reply)
	require.NoError(t, err)
	require.Contains(t, string(payload), "<return_code>SUCCESS</return_code>")

	parsed, err := ParseWeChatUnifiedOrderResponse([]byte(`
<xml>
  <return_code>SUCCESS</return_code>
  <result_code>SUCCESS</result_code>
  <appid>wx123</appid>
  <mch_id>mch123</mch_id>
  <nonce_str>nonce-1</nonce_str>
  <code_url>weixin://wxpay/bizpayurl?pr=token</code_url>
</xml>`))
	require.NoError(t, err)
	require.Equal(t, "SUCCESS", parsed.ReturnCode)
	require.Equal(t, "weixin://wxpay/bizpayurl?pr=token", parsed.CodeURL)

	notify, err := ParseWeChatNotify([]byte(`
<xml>
  <return_code>SUCCESS</return_code>
  <result_code>SUCCESS</result_code>
  <appid>wx123</appid>
  <mch_id>mch123</mch_id>
  <nonce_str>nonce-2</nonce_str>
  <out_trade_no>T123</out_trade_no>
  <transaction_id>WXN123</transaction_id>
  <total_fee>0</total_fee>
  <cash_fee>0</cash_fee>
</xml>`))
	require.NoError(t, err)
	require.Equal(t, "SUCCESS", notify.ReturnCode)
	require.Equal(t, "nonce-2", notify.NonceStr)
	require.Equal(t, "T123", notify.TradeNo)
	require.EqualValues(t, 0, notify.TotalFee)
	require.EqualValues(t, 0, notify.CashFee)
}

func TestVerifyWeChatUnifiedOrderResponseSignature(t *testing.T) {
	resp, err := ParseWeChatUnifiedOrderResponse([]byte(weChatV2UnifiedOrderResponseFixtureXML))
	require.NoError(t, err)

	require.Equal(t, weChatV2UnifiedOrderResponseFixtureValues, resp.SignableValues())
	require.NotContains(t, resp.SignableValues(), "sign")
	require.True(t, VerifyWeChatUnifiedOrderResponseSignature(resp, weChatV2TestSignKey))

	resp.Sign = "BAD"
	require.False(t, VerifyWeChatUnifiedOrderResponseSignature(resp, weChatV2TestSignKey))
}

func TestClassifyWeChatUnifiedOrderResponse(t *testing.T) {
	success := ClassifyWeChatUnifiedOrderResponse(&WeChatUnifiedOrderResponse{
		ReturnCode: "SUCCESS",
		ResultCode: "SUCCESS",
	})
	require.NoError(t, success.Err)
	require.False(t, success.BusinessFailure)
	require.False(t, success.TransportUnknown)

	failure := ClassifyWeChatUnifiedOrderResponse(&WeChatUnifiedOrderResponse{
		ReturnCode: "FAIL",
		ReturnMsg:  "bad request",
	})
	require.Error(t, failure.Err)
	require.True(t, failure.BusinessFailure)
	require.False(t, failure.TransportUnknown)
	require.Contains(t, failure.Err.Error(), "bad request")
}
