package setting

import "strings"

const (
	PaymentProviderModeEpay           = "epay"
	PaymentProviderModeWeChatNativeV2 = "wechat_native_v2"
)

var PaymentProviderMode = PaymentProviderModeEpay
var WeChatAppID = ""

func NormalizePaymentProviderMode(mode string) string {
	switch strings.TrimSpace(mode) {
	case PaymentProviderModeWeChatNativeV2:
		return PaymentProviderModeWeChatNativeV2
	case PaymentProviderModeEpay:
		fallthrough
	default:
		return PaymentProviderModeEpay
	}
}

func GetPaymentProviderMode() string {
	return NormalizePaymentProviderMode(PaymentProviderMode)
}

func SetPaymentProviderMode(mode string) {
	PaymentProviderMode = NormalizePaymentProviderMode(mode)
}
