package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	weChatV2OrderQueryExpectedSign     = "81CC759AA1F40E94C187025669A674CA"
	weChatV2OrderQueryRespExpectedSign = "15CEE763570A4F039591905BE6247639"
	weChatV2OrderQueryRawRespSign      = "937E3B8E1AAA45B86A90014F30B5C989"
)

const weChatV2OrderQueryResponseFixtureXML = `<xml>
  <return_code>SUCCESS</return_code>
  <appid>wx123</appid>
  <mch_id>mch123</mch_id>
  <nonce_str>query-response-nonce</nonce_str>
  <sign>15CEE763570A4F039591905BE6247639</sign>
  <result_code>SUCCESS</result_code>
  <trade_state>SUCCESS</trade_state>
  <transaction_id>WXTX123</transaction_id>
  <out_trade_no>ORDER123</out_trade_no>
  <total_fee>100</total_fee>
  <settlement_total_fee>0</settlement_total_fee>
  <cash_fee>0</cash_fee>
  <time_end>20260203040000</time_end>
</xml>`

const weChatV2OrderQueryRawResponseFixtureXML = `<xml>
  <return_code>SUCCESS</return_code>
  <appid>wx123</appid>
  <mch_id>mch123</mch_id>
  <nonce_str>query-raw-nonce</nonce_str>
  <sign>937E3B8E1AAA45B86A90014F30B5C989</sign>
  <result_code>SUCCESS</result_code>
  <trade_state>SUCCESS</trade_state>
  <trade_state_desc>Payment settled</trade_state_desc>
  <bank_type>CFT</bank_type>
  <transaction_id>WXTX456</transaction_id>
  <out_trade_no>ORDER456</out_trade_no>
  <total_fee>100</total_fee>
  <attach>raw-extra</attach>
  <coupon_fee>5</coupon_fee>
  <time_end>20260203050000</time_end>
</xml>`

var weChatV2OrderQueryFixtureValues = map[string]string{
	"appid":        "wx123",
	"mch_id":       "mch123",
	"nonce_str":    "query-nonce-fixed",
	"out_trade_no": "ORDER123",
}

var weChatV2OrderQueryResponseFixtureValues = map[string]string{
	"appid":                "wx123",
	"cash_fee":             "0",
	"mch_id":               "mch123",
	"nonce_str":            "query-response-nonce",
	"out_trade_no":         "ORDER123",
	"result_code":          "SUCCESS",
	"return_code":          "SUCCESS",
	"settlement_total_fee": "0",
	"time_end":             "20260203040000",
	"total_fee":            "100",
	"trade_state":          "SUCCESS",
	"transaction_id":       "WXTX123",
}

var weChatV2OrderQueryRawResponseFixtureValues = map[string]string{
	"appid":            "wx123",
	"attach":           "raw-extra",
	"bank_type":        "CFT",
	"coupon_fee":       "5",
	"mch_id":           "mch123",
	"nonce_str":        "query-raw-nonce",
	"out_trade_no":     "ORDER456",
	"result_code":      "SUCCESS",
	"return_code":      "SUCCESS",
	"time_end":         "20260203050000",
	"total_fee":        "100",
	"trade_state":      "SUCCESS",
	"trade_state_desc": "Payment settled",
	"transaction_id":   "WXTX456",
}

func TestBuildWeChatOrderQueryRequestIncludesSignedFields(t *testing.T) {
	req := BuildWeChatOrderQueryRequest(WeChatOrderQueryInput{
		AppID:      "wx123",
		MerchantID: "mch123",
		NonceStr:   "query-nonce-fixed",
		TradeNo:    "ORDER123",
		SignKey:    weChatV2TestSignKey,
	})

	require.Equal(t, "wx123", req.AppID)
	require.Equal(t, "mch123", req.MerchantID)
	require.Equal(t, "query-nonce-fixed", req.NonceStr)
	require.Equal(t, "ORDER123", req.TradeNo)
	require.Equal(t, weChatV2OrderQueryExpectedSign, req.Sign)
	require.Equal(t, weChatV2OrderQueryFixtureValues, req.SignableValues())
	require.NotContains(t, req.SignableValues(), "sign")

	payload, err := MarshalWeChatV2XML(req)
	require.NoError(t, err)
	require.Equal(t, `<xml><appid>wx123</appid><mch_id>mch123</mch_id><nonce_str>query-nonce-fixed</nonce_str><out_trade_no>ORDER123</out_trade_no><sign>81CC759AA1F40E94C187025669A674CA</sign></xml>`, string(payload))
}

func TestParseWeChatOrderQueryResponseAndVerifySignature(t *testing.T) {
	t.Run("verifies typed fixture", func(t *testing.T) {
		resp, err := ParseWeChatOrderQueryResponse([]byte(weChatV2OrderQueryResponseFixtureXML))
		require.NoError(t, err)

		require.Equal(t, "SUCCESS", resp.ReturnCode)
		require.Equal(t, "SUCCESS", resp.ResultCode)
		require.Equal(t, "SUCCESS", resp.TradeState)
		require.EqualValues(t, 100, resp.TotalFee)
		require.Equal(t, weChatV2OrderQueryResponseFixtureValues, resp.SignableValues())
		require.NotContains(t, resp.SignableValues(), "sign")
		require.True(t, VerifyWeChatOrderQueryResponseSignature(resp, weChatV2TestSignKey))

		resp.Sign = "BAD"
		require.False(t, VerifyWeChatOrderQueryResponseSignature(resp, weChatV2TestSignKey))
	})

	t.Run("verifies parsed xml field set including extras and omitted numerics", func(t *testing.T) {
		resp, err := ParseWeChatOrderQueryResponse([]byte(weChatV2OrderQueryRawResponseFixtureXML))
		require.NoError(t, err)

		require.Equal(t, "SUCCESS", resp.ReturnCode)
		require.Equal(t, "SUCCESS", resp.ResultCode)
		require.Equal(t, "SUCCESS", resp.TradeState)
		require.EqualValues(t, 100, resp.TotalFee)
		require.Equal(t, "raw-extra", resp.Attach)
		require.Equal(t, weChatV2OrderQueryRawResponseFixtureValues, resp.SignableValues())
		require.NotContains(t, resp.SignableValues(), "sign")
		require.NotContains(t, resp.SignableValues(), "cash_fee")
		require.NotContains(t, resp.SignableValues(), "settlement_total_fee")
		require.Equal(t, weChatV2OrderQueryRawRespSign, resp.Sign)
		require.True(t, VerifyWeChatOrderQueryResponseSignature(resp, weChatV2TestSignKey))
	})
}

func TestMapWeChatTradeStateToLocalAction(t *testing.T) {
	require.Equal(t, WeChatOrderQueryActionSuccess, MapWeChatTradeStateToLocalAction("SUCCESS"))
	require.Equal(t, WeChatOrderQueryActionPending, MapWeChatTradeStateToLocalAction("NOTPAY"))
	require.Equal(t, WeChatOrderQueryActionPending, MapWeChatTradeStateToLocalAction("USERPAYING"))
	require.Equal(t, WeChatOrderQueryActionFailed, MapWeChatTradeStateToLocalAction("CLOSED"))
	require.Equal(t, WeChatOrderQueryActionFailed, MapWeChatTradeStateToLocalAction("REVOKED"))
	require.Equal(t, WeChatOrderQueryActionFailed, MapWeChatTradeStateToLocalAction("PAYERROR"))
	require.Equal(t, WeChatOrderQueryActionUnknown, MapWeChatTradeStateToLocalAction("REFUND"))
	require.Equal(t, WeChatOrderQueryActionUnknown, MapWeChatTradeStateToLocalAction("ACCEPT"))
	require.Equal(t, WeChatOrderQueryActionUnknown, MapWeChatTradeStateToLocalAction("SOMETHING_ELSE"))
}
