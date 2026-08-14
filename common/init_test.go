package common

import "testing"

func withRateLimitEnvTestState(t *testing.T) {
	t.Helper()

	originalGlobalAPIEnable := GlobalApiRateLimitEnable
	originalGlobalAPI := GlobalApiRateLimitNum
	originalGlobalAPIDuration := GlobalApiRateLimitDuration
	originalGlobalWebEnable := GlobalWebRateLimitEnable
	originalGlobalWeb := GlobalWebRateLimitNum
	originalGlobalWebDuration := GlobalWebRateLimitDuration
	originalCriticalEnable := CriticalRateLimitEnable
	originalCritical := CriticalRateLimitNum
	originalCriticalDuration := CriticalRateLimitDuration

	GlobalApiRateLimitEnable = false
	GlobalApiRateLimitNum = -1
	GlobalApiRateLimitDuration = -1
	GlobalWebRateLimitEnable = false
	GlobalWebRateLimitNum = -1
	GlobalWebRateLimitDuration = -1
	CriticalRateLimitEnable = false
	CriticalRateLimitNum = -1
	CriticalRateLimitDuration = -1

	t.Cleanup(func() {
		GlobalApiRateLimitEnable = originalGlobalAPIEnable
		GlobalApiRateLimitNum = originalGlobalAPI
		GlobalApiRateLimitDuration = originalGlobalAPIDuration
		GlobalWebRateLimitEnable = originalGlobalWebEnable
		GlobalWebRateLimitNum = originalGlobalWeb
		GlobalWebRateLimitDuration = originalGlobalWebDuration
		CriticalRateLimitEnable = originalCriticalEnable
		CriticalRateLimitNum = originalCritical
		CriticalRateLimitDuration = originalCriticalDuration
	})
}

func TestInitRateLimitEnvDefaults(t *testing.T) {
	withRateLimitEnvTestState(t)
	t.Setenv("GLOBAL_API_RATE_LIMIT_ENABLE", "")
	t.Setenv("GLOBAL_API_RATE_LIMIT", "")
	t.Setenv("GLOBAL_API_RATE_LIMIT_DURATION", "")
	t.Setenv("GLOBAL_WEB_RATE_LIMIT_ENABLE", "")
	t.Setenv("GLOBAL_WEB_RATE_LIMIT", "")
	t.Setenv("GLOBAL_WEB_RATE_LIMIT_DURATION", "")
	t.Setenv("CRITICAL_RATE_LIMIT_ENABLE", "")
	t.Setenv("CRITICAL_RATE_LIMIT", "")
	t.Setenv("CRITICAL_RATE_LIMIT_DURATION", "")

	initRateLimitEnv()

	if !GlobalApiRateLimitEnable || GlobalApiRateLimitNum != 900 || GlobalApiRateLimitDuration != 180 {
		t.Fatalf("unexpected GLOBAL_API_RATE_LIMIT defaults: enable=%t num=%d duration=%d", GlobalApiRateLimitEnable, GlobalApiRateLimitNum, GlobalApiRateLimitDuration)
	}
	if !GlobalWebRateLimitEnable || GlobalWebRateLimitNum != 900 || GlobalWebRateLimitDuration != 180 {
		t.Fatalf("unexpected GLOBAL_WEB_RATE_LIMIT defaults: enable=%t num=%d duration=%d", GlobalWebRateLimitEnable, GlobalWebRateLimitNum, GlobalWebRateLimitDuration)
	}
	if !CriticalRateLimitEnable || CriticalRateLimitNum != 150 || CriticalRateLimitDuration != 20*60 {
		t.Fatalf("unexpected CRITICAL_RATE_LIMIT defaults: enable=%t num=%d duration=%d", CriticalRateLimitEnable, CriticalRateLimitNum, CriticalRateLimitDuration)
	}
}

func TestInitRateLimitEnvOverrides(t *testing.T) {
	withRateLimitEnvTestState(t)
	t.Setenv("GLOBAL_API_RATE_LIMIT_ENABLE", "false")
	t.Setenv("GLOBAL_API_RATE_LIMIT", "321")
	t.Setenv("GLOBAL_API_RATE_LIMIT_DURATION", "111")
	t.Setenv("GLOBAL_WEB_RATE_LIMIT_ENABLE", "false")
	t.Setenv("GLOBAL_WEB_RATE_LIMIT", "654")
	t.Setenv("GLOBAL_WEB_RATE_LIMIT_DURATION", "222")
	t.Setenv("CRITICAL_RATE_LIMIT_ENABLE", "false")
	t.Setenv("CRITICAL_RATE_LIMIT", "987")
	t.Setenv("CRITICAL_RATE_LIMIT_DURATION", "333")

	initRateLimitEnv()

	if GlobalApiRateLimitEnable || GlobalApiRateLimitNum != 321 || GlobalApiRateLimitDuration != 111 {
		t.Fatalf("unexpected GLOBAL_API_RATE_LIMIT overrides: enable=%t num=%d duration=%d", GlobalApiRateLimitEnable, GlobalApiRateLimitNum, GlobalApiRateLimitDuration)
	}
	if GlobalWebRateLimitEnable || GlobalWebRateLimitNum != 654 || GlobalWebRateLimitDuration != 222 {
		t.Fatalf("unexpected GLOBAL_WEB_RATE_LIMIT overrides: enable=%t num=%d duration=%d", GlobalWebRateLimitEnable, GlobalWebRateLimitNum, GlobalWebRateLimitDuration)
	}
	if CriticalRateLimitEnable || CriticalRateLimitNum != 987 || CriticalRateLimitDuration != 333 {
		t.Fatalf("unexpected CRITICAL_RATE_LIMIT overrides: enable=%t num=%d duration=%d", CriticalRateLimitEnable, CriticalRateLimitNum, CriticalRateLimitDuration)
	}
}
