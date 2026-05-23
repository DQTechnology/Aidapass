package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
)

func setOptionMapValueForMiscTest(t *testing.T, key string, value string) {
	t.Helper()

	common.OptionMapRWMutex.Lock()
	originalOptionMap := common.OptionMap
	var snapshot map[string]string
	if originalOptionMap != nil {
		snapshot = make(map[string]string, len(originalOptionMap))
		for optionKey, optionValue := range originalOptionMap {
			snapshot[optionKey] = optionValue
		}
	}
	nextOptionMap := make(map[string]string, len(originalOptionMap)+1)
	for optionKey, optionValue := range originalOptionMap {
		nextOptionMap[optionKey] = optionValue
	}
	nextOptionMap[key] = value
	common.OptionMap = nextOptionMap
	common.OptionMapRWMutex.Unlock()

	t.Cleanup(func() {
		common.OptionMapRWMutex.Lock()
		common.OptionMap = snapshot
		common.OptionMapRWMutex.Unlock()
	})
}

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

func TestGetAgentSquareContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setOptionMapValueForMiscTest(t, "AgentSquareContent", "<iframe src=\"http://10.86.168.123:3000\"></iframe>")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/agent_square_content", nil)

	GetAgentSquareContent(ctx)

	var response tokenAPIResponse
	if err := common.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode agent square response: %v", err)
	}
	if !response.Success {
		t.Fatalf("expected success response, got message: %s", response.Message)
	}

	var content string
	if err := common.Unmarshal(response.Data, &content); err != nil {
		t.Fatalf("failed to decode agent square content: %v", err)
	}
	if content != "<iframe src=\"http://10.86.168.123:3000\"></iframe>" {
		t.Fatalf("unexpected agent square content: %q", content)
	}
}

func TestGetConfigGuideContent(t *testing.T) {
	gin.SetMode(gin.TestMode)
	setOptionMapValueForMiscTest(t, "ConfigGuideContent", "<iframe src=\"https://aipass.digquant.com/config-guide/\"></iframe>")

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/config_guide_content", nil)

	GetConfigGuideContent(ctx)

	var response tokenAPIResponse
	if err := common.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode config guide response: %v", err)
	}
	if !response.Success {
		t.Fatalf("expected success response, got message: %s", response.Message)
	}

	var content string
	if err := common.Unmarshal(response.Data, &content); err != nil {
		t.Fatalf("failed to decode config guide content: %v", err)
	}
	if content != "<iframe src=\"https://aipass.digquant.com/config-guide/\"></iframe>" {
		t.Fatalf("unexpected config guide content: %q", content)
	}
}
