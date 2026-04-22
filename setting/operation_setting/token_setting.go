package operation_setting

import "github.com/QuantumNous/new-api/setting/config"

// TokenSetting token-related configuration.
type TokenSetting struct {
	MaxUserTokens               int  `json:"max_user_tokens"`
	UsernamePasswordModeEnabled bool `json:"username_password_mode_enabled"`
}

var tokenSetting = TokenSetting{
	MaxUserTokens:               1000,
	UsernamePasswordModeEnabled: false,
}

func init() {
	config.GlobalConfig.Register("token_setting", &tokenSetting)
}

func GetTokenSetting() *TokenSetting {
	return &tokenSetting
}

func GetMaxUserTokens() int {
	return GetTokenSetting().MaxUserTokens
}

func IsUsernamePasswordModeEnabled() bool {
	return GetTokenSetting().UsernamePasswordModeEnabled
}
