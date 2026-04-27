package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	weChatV2TradeTypeNative = "NATIVE"
	weChatV2TimeLayout      = "20060102150405"
	WeChatV2ExpireWindow    = 30 * time.Minute
	weChatV2ExpireWindow    = WeChatV2ExpireWindow
)

type WeChatUnifiedOrderInput struct {
	AppID      string
	MerchantID string
	NonceStr   string
	TradeNo    string
	Body       string
	TotalFee   int64
	ClientIP   string
	NotifyURL  string
	CreateTime time.Time
	ExpireAt   time.Time
	SignKey    string
}

type WeChatUnifiedOrderRequest struct {
	XMLName    xml.Name `xml:"xml"`
	AppID      string   `xml:"appid"`
	MerchantID string   `xml:"mch_id"`
	NonceStr   string   `xml:"nonce_str"`
	Body       string   `xml:"body"`
	TradeNo    string   `xml:"out_trade_no"`
	ProductID  string   `xml:"product_id"`
	TotalFee   int64    `xml:"total_fee"`
	ClientIP   string   `xml:"spbill_create_ip"`
	NotifyURL  string   `xml:"notify_url"`
	TradeType  string   `xml:"trade_type"`
	TimeExpire string   `xml:"time_expire,omitempty"`
	Sign       string   `xml:"sign,omitempty"`
}

type WeChatUnifiedOrderResponse struct {
	XMLName       xml.Name `xml:"xml"`
	ReturnCode    string   `xml:"return_code"`
	ReturnMsg     string   `xml:"return_msg"`
	AppID         string   `xml:"appid"`
	MerchantID    string   `xml:"mch_id"`
	NonceStr      string   `xml:"nonce_str"`
	Sign          string   `xml:"sign"`
	ResultCode    string   `xml:"result_code"`
	ErrCode       string   `xml:"err_code"`
	ErrCodeDes    string   `xml:"err_code_des"`
	TradeType     string   `xml:"trade_type"`
	PrepayID      string   `xml:"prepay_id"`
	CodeURL       string   `xml:"code_url"`
	TransactionID string   `xml:"transaction_id"`
}

type WeChatPayV2Notify struct {
	XMLName       xml.Name `xml:"xml"`
	ReturnCode    string   `xml:"return_code"`
	ReturnMsg     string   `xml:"return_msg"`
	AppID         string   `xml:"appid"`
	MerchantID    string   `xml:"mch_id"`
	NonceStr      string   `xml:"nonce_str"`
	Sign          string   `xml:"sign"`
	ResultCode    string   `xml:"result_code"`
	ErrCode       string   `xml:"err_code"`
	ErrCodeDes    string   `xml:"err_code_des"`
	OpenID        string   `xml:"openid"`
	IsSubscribe   string   `xml:"is_subscribe"`
	TradeType     string   `xml:"trade_type"`
	BankType      string   `xml:"bank_type"`
	TotalFee      int64    `xml:"total_fee"`
	FeeType       string   `xml:"fee_type"`
	CashFee       int64    `xml:"cash_fee"`
	CashFeeType   string   `xml:"cash_fee_type"`
	TransactionID string   `xml:"transaction_id"`
	TradeNo       string   `xml:"out_trade_no"`
	Attach        string   `xml:"attach"`
	TimeEnd       string   `xml:"time_end"`
}

type WeChatNotifyReply struct {
	XMLName    xml.Name `xml:"xml"`
	ReturnCode string   `xml:"return_code"`
	ReturnMsg  string   `xml:"return_msg"`
}

type UnifiedOrderError struct {
	Err              error
	BusinessFailure  bool
	TransportUnknown bool
}

func (e UnifiedOrderError) Error() string {
	if e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e UnifiedOrderError) Unwrap() error {
	return e.Err
}

func BuildWeChatUnifiedOrderRequest(input WeChatUnifiedOrderInput) WeChatUnifiedOrderRequest {
	req := WeChatUnifiedOrderRequest{
		AppID:      strings.TrimSpace(input.AppID),
		MerchantID: strings.TrimSpace(input.MerchantID),
		NonceStr:   buildWeChatV2Nonce(input.NonceStr),
		Body:       strings.TrimSpace(input.Body),
		TradeNo:    strings.TrimSpace(input.TradeNo),
		ProductID:  strings.TrimSpace(input.TradeNo),
		TotalFee:   input.TotalFee,
		ClientIP:   strings.TrimSpace(input.ClientIP),
		NotifyURL:  strings.TrimSpace(input.NotifyURL),
		TradeType:  weChatV2TradeTypeNative,
		TimeExpire: formatWeChatV2Time(resolveWeChatV2ExpireAt(input)),
	}
	if strings.TrimSpace(input.SignKey) != "" {
		req.Sign = signWeChatV2(req.SignableValues(), input.SignKey)
	}
	return req
}

func (req WeChatUnifiedOrderRequest) SignableValues() map[string]string {
	return canonicalWeChatV2SignableValues(map[string]string{
		"appid":            req.AppID,
		"mch_id":           req.MerchantID,
		"nonce_str":        req.NonceStr,
		"body":             req.Body,
		"out_trade_no":     req.TradeNo,
		"product_id":       req.ProductID,
		"total_fee":        strconv.FormatInt(req.TotalFee, 10),
		"spbill_create_ip": req.ClientIP,
		"notify_url":       req.NotifyURL,
		"trade_type":       req.TradeType,
		"time_expire":      req.TimeExpire,
	})
}

func (resp *WeChatUnifiedOrderResponse) SignableValues() map[string]string {
	if resp == nil {
		return nil
	}
	return canonicalWeChatV2SignableValues(map[string]string{
		"return_code":    resp.ReturnCode,
		"return_msg":     resp.ReturnMsg,
		"appid":          resp.AppID,
		"mch_id":         resp.MerchantID,
		"nonce_str":      resp.NonceStr,
		"result_code":    resp.ResultCode,
		"err_code":       resp.ErrCode,
		"err_code_des":   resp.ErrCodeDes,
		"trade_type":     resp.TradeType,
		"prepay_id":      resp.PrepayID,
		"code_url":       resp.CodeURL,
		"transaction_id": resp.TransactionID,
	})
}

func (resp *WeChatUnifiedOrderResponse) IsSuccess() bool {
	return resp != nil &&
		strings.EqualFold(strings.TrimSpace(resp.ReturnCode), "SUCCESS") &&
		strings.EqualFold(strings.TrimSpace(resp.ResultCode), "SUCCESS")
}

func (resp *WeChatUnifiedOrderResponse) FailureMessage() string {
	if resp == nil {
		return "missing unified order response"
	}
	for _, value := range []string{resp.ErrCodeDes, resp.ReturnMsg, resp.ErrCode, resp.ResultCode} {
		if strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}
	return "unified order failed"
}

func (notify *WeChatPayV2Notify) SignableValues() map[string]string {
	if notify == nil {
		return nil
	}
	return canonicalWeChatV2SignableValues(map[string]string{
		"return_code":    notify.ReturnCode,
		"return_msg":     notify.ReturnMsg,
		"appid":          notify.AppID,
		"mch_id":         notify.MerchantID,
		"nonce_str":      notify.NonceStr,
		"result_code":    notify.ResultCode,
		"err_code":       notify.ErrCode,
		"err_code_des":   notify.ErrCodeDes,
		"openid":         notify.OpenID,
		"is_subscribe":   notify.IsSubscribe,
		"trade_type":     notify.TradeType,
		"bank_type":      notify.BankType,
		"fee_type":       notify.FeeType,
		"cash_fee_type":  notify.CashFeeType,
		"transaction_id": notify.TransactionID,
		"out_trade_no":   notify.TradeNo,
		"attach":         notify.Attach,
		"time_end":       notify.TimeEnd,
		"total_fee":      strconv.FormatInt(notify.TotalFee, 10),
		"cash_fee":       strconv.FormatInt(notify.CashFee, 10),
	})
}

func ParseWeChatUnifiedOrderResponse(payload []byte) (*WeChatUnifiedOrderResponse, error) {
	var response WeChatUnifiedOrderResponse
	if err := parseWeChatV2XML(payload, &response); err != nil {
		return nil, err
	}
	return &response, nil
}

func ParseWeChatNotify(payload []byte) (*WeChatPayV2Notify, error) {
	var notify WeChatPayV2Notify
	if err := parseWeChatV2XML(payload, &notify); err != nil {
		return nil, err
	}
	return &notify, nil
}

func MarshalWeChatV2XML(value any) ([]byte, error) {
	body, err := xml.Marshal(value)
	if err != nil {
		return nil, fmt.Errorf("marshal WeChat Pay v2 XML: %w", err)
	}
	return body, nil
}

func BuildWeChatNotifyReply(returnCode string, returnMsg string) WeChatNotifyReply {
	return WeChatNotifyReply{
		ReturnCode: strings.TrimSpace(returnCode),
		ReturnMsg:  strings.TrimSpace(returnMsg),
	}
}

func VerifyWeChatNotifySignature(notify *WeChatPayV2Notify, apiKey string) bool {
	if notify == nil {
		return false
	}
	return verifyWeChatV2Signature(notify.SignableValues(), notify.Sign, apiKey)
}

func VerifyWeChatUnifiedOrderResponseSignature(resp *WeChatUnifiedOrderResponse, apiKey string) bool {
	if resp == nil {
		return false
	}
	return verifyWeChatV2Signature(resp.SignableValues(), resp.Sign, apiKey)
}

func ClassifyWeChatUnifiedOrderResponse(resp *WeChatUnifiedOrderResponse) UnifiedOrderError {
	if resp == nil {
		return UnifiedOrderError{
			Err:             fmt.Errorf("missing unified order response"),
			BusinessFailure: true,
		}
	}
	if resp.IsSuccess() {
		return UnifiedOrderError{}
	}
	return UnifiedOrderError{
		Err:             fmt.Errorf("WeChat unified order failed: %s", resp.FailureMessage()),
		BusinessFailure: true,
	}
}

func signWeChatV2(values map[string]string, apiKey string) string {
	keys := make([]string, 0, len(values))
	for key, value := range values {
		if strings.EqualFold(key, "sign") || strings.TrimSpace(value) == "" {
			continue
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	parts := make([]string, 0, len(keys)+1)
	for _, key := range keys {
		parts = append(parts, key+"="+values[key])
	}
	parts = append(parts, "key="+strings.TrimSpace(apiKey))

	sum := md5.Sum([]byte(strings.Join(parts, "&")))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func verifyWeChatV2Signature(values map[string]string, actualSignature string, apiKey string) bool {
	if strings.TrimSpace(actualSignature) == "" {
		return false
	}
	return signWeChatV2(values, apiKey) == strings.ToUpper(strings.TrimSpace(actualSignature))
}

func canonicalWeChatV2SignableValues(values map[string]string) map[string]string {
	if len(values) == 0 {
		return nil
	}

	canonical := make(map[string]string, len(values))
	for key, value := range values {
		if strings.EqualFold(key, "sign") || strings.TrimSpace(value) == "" {
			continue
		}
		canonical[key] = value
	}
	return canonical
}

func classifyUnifiedOrderError(err error) UnifiedOrderError {
	if err == nil {
		return UnifiedOrderError{}
	}
	if isWeChatTransportUnknownError(err) {
		return UnifiedOrderError{
			Err:              err,
			TransportUnknown: true,
		}
	}
	return UnifiedOrderError{
		Err:             err,
		BusinessFailure: true,
	}
}

func parseWeChatV2XML(payload []byte, target any) error {
	if len(payload) == 0 {
		return fmt.Errorf("empty WeChat Pay v2 XML payload")
	}
	if err := xml.Unmarshal(payload, target); err != nil {
		return fmt.Errorf("parse WeChat Pay v2 XML: %w", err)
	}
	return nil
}

func buildWeChatV2Nonce(nonce string) string {
	trimmed := strings.TrimSpace(nonce)
	if trimmed != "" {
		return trimmed
	}
	sum := md5.Sum([]byte(strconv.FormatInt(time.Now().UnixNano(), 10)))
	return hex.EncodeToString(sum[:16])
}

func ResolveWeChatV2ExpireAt(createTime time.Time, expireAt time.Time) time.Time {
	if !expireAt.IsZero() {
		return expireAt
	}
	if !createTime.IsZero() {
		return createTime.Add(WeChatV2ExpireWindow)
	}
	return time.Now().Add(WeChatV2ExpireWindow)
}

func resolveWeChatV2ExpireAt(input WeChatUnifiedOrderInput) time.Time {
	return ResolveWeChatV2ExpireAt(input.CreateTime, input.ExpireAt)
}

func formatWeChatV2Time(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.Format(weChatV2TimeLayout)
}

func isWeChatTransportUnknownError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) ||
		errors.Is(err, context.Canceled) ||
		errors.Is(err, io.EOF) ||
		errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}

	var urlErr *url.Error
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
