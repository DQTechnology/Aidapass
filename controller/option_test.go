package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
)

type optionResponseItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

func snapshotOptionMapForTest(t *testing.T) {
	t.Helper()

	common.OptionMapRWMutex.RLock()
	original := make(map[string]string, len(common.OptionMap))
	for key, value := range common.OptionMap {
		original[key] = value
	}
	common.OptionMapRWMutex.RUnlock()

	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		common.OptionMap = original
		common.OptionMapRWMutex.Unlock()
	})
}

func TestGetOptionsIncludesTokenCredentialModeOption(t *testing.T) {
	gin.SetMode(gin.TestMode)
	snapshotOptionMapForTest(t)

	original := operation_setting.GetTokenSetting().UsernamePasswordModeEnabled
	operation_setting.GetTokenSetting().UsernamePasswordModeEnabled = true
	t.Cleanup(func() {
		operation_setting.GetTokenSetting().UsernamePasswordModeEnabled = original
	})

	common.OptionMapRWMutex.Lock()
	common.OptionMap = config.GlobalConfig.ExportAllConfigs()
	common.OptionMapRWMutex.Unlock()

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/option/", nil)

	GetOptions(ctx)

	var response tokenAPIResponse
	if err := common.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode option response: %v", err)
	}
	if !response.Success {
		t.Fatalf("expected success response, got message: %s", response.Message)
	}

	var items []optionResponseItem
	if err := common.Unmarshal(response.Data, &items); err != nil {
		t.Fatalf("failed to decode option data: %v", err)
	}

	found := false
	for _, item := range items {
		if item.Key == "token_setting.username_password_mode_enabled" {
			found = true
			if item.Value != "true" {
				t.Fatalf("expected option value true, got %q", item.Value)
			}
		}
	}
	if !found {
		t.Fatalf("expected token credential mode option to be present")
	}
}
