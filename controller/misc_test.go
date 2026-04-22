package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
)

func TestGetStatusIncludesTokenCredentialModeFlag(t *testing.T) {
	gin.SetMode(gin.TestMode)

	original := operation_setting.GetTokenSetting().UsernamePasswordModeEnabled
	operation_setting.GetTokenSetting().UsernamePasswordModeEnabled = true
	t.Cleanup(func() {
		operation_setting.GetTokenSetting().UsernamePasswordModeEnabled = original
	})

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/status", nil)

	GetStatus(ctx)

	var response tokenAPIResponse
	if err := common.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode status response: %v", err)
	}
	if !response.Success {
		t.Fatalf("expected success response, got message: %s", response.Message)
	}

	var data map[string]any
	if err := common.Unmarshal(response.Data, &data); err != nil {
		t.Fatalf("failed to decode status data: %v", err)
	}

	flag, ok := data["token_username_password_mode_enabled"].(bool)
	if !ok {
		t.Fatalf("expected token_username_password_mode_enabled boolean flag")
	}
	if !flag {
		t.Fatalf("expected token_username_password_mode_enabled to be true")
	}
}
