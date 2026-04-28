package service

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
)

const weChatV2OrderQueryGateway = "https://api.mch.weixin.qq.com/pay/orderquery"

type WeChatOrderQueryInput struct {
	AppID      string
	MerchantID string
	NonceStr   string
	TradeNo    string
	SignKey    string
}

type WeChatOrderQueryRequest struct {
	XMLName    xml.Name `xml:"xml"`
	AppID      string   `xml:"appid"`
	MerchantID string   `xml:"mch_id"`
	NonceStr   string   `xml:"nonce_str"`
	TradeNo    string   `xml:"out_trade_no"`
	Sign       string   `xml:"sign,omitempty"`
}

type WeChatOrderQueryResponse struct {
	XMLName            xml.Name `xml:"xml"`
	ReturnCode         string   `xml:"return_code"`
	ReturnMsg          string   `xml:"return_msg"`
	AppID              string   `xml:"appid"`
	MerchantID         string   `xml:"mch_id"`
	NonceStr           string   `xml:"nonce_str"`
	Sign               string   `xml:"sign"`
	ResultCode         string   `xml:"result_code"`
	ErrCode            string   `xml:"err_code"`
	ErrCodeDes         string   `xml:"err_code_des"`
	OpenID             string   `xml:"openid"`
	IsSubscribe        string   `xml:"is_subscribe"`
	TradeType          string   `xml:"trade_type"`
	TradeState         string   `xml:"trade_state"`
	TradeStateDesc     string   `xml:"trade_state_desc"`
	BankType           string   `xml:"bank_type"`
	TotalFee           int64    `xml:"total_fee"`
	SettlementTotalFee int64    `xml:"settlement_total_fee"`
	FeeType            string   `xml:"fee_type"`
	CashFee            int64    `xml:"cash_fee"`
	CashFeeType        string   `xml:"cash_fee_type"`
	TransactionID      string   `xml:"transaction_id"`
	TradeNo            string   `xml:"out_trade_no"`
	Attach             string   `xml:"attach"`
	TimeEnd            string   `xml:"time_end"`
	rawXMLValues       map[string]string
}

type WeChatOrderQueryAction string

const (
	WeChatOrderQueryActionSuccess WeChatOrderQueryAction = "success"
	WeChatOrderQueryActionPending WeChatOrderQueryAction = "pending"
	WeChatOrderQueryActionFailed  WeChatOrderQueryAction = "failed"
	WeChatOrderQueryActionUnknown WeChatOrderQueryAction = "unknown"
)

func BuildWeChatOrderQueryRequest(input WeChatOrderQueryInput) WeChatOrderQueryRequest {
	req := WeChatOrderQueryRequest{
		AppID:      strings.TrimSpace(input.AppID),
		MerchantID: strings.TrimSpace(input.MerchantID),
		NonceStr:   buildWeChatV2Nonce(input.NonceStr),
		TradeNo:    strings.TrimSpace(input.TradeNo),
	}
	if strings.TrimSpace(input.SignKey) != "" {
		req.Sign = signWeChatV2(req.SignableValues(), input.SignKey)
	}
	return req
}

func (req WeChatOrderQueryRequest) SignableValues() map[string]string {
	return canonicalWeChatV2SignableValues(map[string]string{
		"appid":        req.AppID,
		"mch_id":       req.MerchantID,
		"nonce_str":    req.NonceStr,
		"out_trade_no": req.TradeNo,
	})
}

func (resp *WeChatOrderQueryResponse) SignableValues() map[string]string {
	if resp == nil {
		return nil
	}
	if len(resp.rawXMLValues) > 0 {
		return canonicalWeChatV2SignableValues(resp.rawXMLValues)
	}
	return canonicalWeChatV2SignableValues(map[string]string{
		"return_code":          resp.ReturnCode,
		"return_msg":           resp.ReturnMsg,
		"appid":                resp.AppID,
		"mch_id":               resp.MerchantID,
		"nonce_str":            resp.NonceStr,
		"result_code":          resp.ResultCode,
		"err_code":             resp.ErrCode,
		"err_code_des":         resp.ErrCodeDes,
		"openid":               resp.OpenID,
		"is_subscribe":         resp.IsSubscribe,
		"trade_type":           resp.TradeType,
		"trade_state":          resp.TradeState,
		"trade_state_desc":     resp.TradeStateDesc,
		"bank_type":            resp.BankType,
		"fee_type":             resp.FeeType,
		"cash_fee_type":        resp.CashFeeType,
		"transaction_id":       resp.TransactionID,
		"out_trade_no":         resp.TradeNo,
		"attach":               resp.Attach,
		"time_end":             resp.TimeEnd,
		"total_fee":            strconv.FormatInt(resp.TotalFee, 10),
		"settlement_total_fee": strconv.FormatInt(resp.SettlementTotalFee, 10),
		"cash_fee":             strconv.FormatInt(resp.CashFee, 10),
	})
}

func ParseWeChatOrderQueryResponse(payload []byte) (*WeChatOrderQueryResponse, error) {
	var response WeChatOrderQueryResponse
	if err := parseWeChatV2XML(payload, &response); err != nil {
		return nil, err
	}
	values, err := parseWeChatV2XMLFieldValues(payload)
	if err != nil {
		return nil, err
	}
	response.rawXMLValues = values
	return &response, nil
}

func VerifyWeChatOrderQueryResponseSignature(resp *WeChatOrderQueryResponse, apiKey string) bool {
	if resp == nil {
		return false
	}
	return verifyWeChatV2Signature(resp.SignableValues(), resp.Sign, apiKey)
}

func MapWeChatTradeStateToLocalAction(tradeState string) WeChatOrderQueryAction {
	switch strings.ToUpper(strings.TrimSpace(tradeState)) {
	case "SUCCESS":
		return WeChatOrderQueryActionSuccess
	case "NOTPAY", "USERPAYING":
		return WeChatOrderQueryActionPending
	case "CLOSED", "REVOKED", "PAYERROR":
		return WeChatOrderQueryActionFailed
	case "REFUND", "ACCEPT":
		return WeChatOrderQueryActionUnknown
	default:
		return WeChatOrderQueryActionUnknown
	}
}

func parseWeChatV2XMLFieldValues(payload []byte) (map[string]string, error) {
	decoder := xml.NewDecoder(bytes.NewReader(payload))
	values := make(map[string]string)
	seenRoot := false

	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				return values, nil
			}
			return nil, fmt.Errorf("parse WeChat Pay v2 XML fields: %w", err)
		}

		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if !seenRoot {
			seenRoot = true
			continue
		}

		var value string
		if err := decoder.DecodeElement(&value, &start); err != nil {
			return nil, fmt.Errorf("parse WeChat Pay v2 XML fields: %w", err)
		}
		values[start.Name.Local] = value
	}
}
