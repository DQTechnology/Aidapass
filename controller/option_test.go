package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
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

func TestGetOptionsIncludesWeChatProviderModeAndAppID(t *testing.T) {
	gin.SetMode(gin.TestMode)
	snapshotOptionMapForTest(t)

	db, err := gorm.Open(sqlite.Open("file:option_test_wechat?mode=memory&cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open in-memory db: %v", err)
	}
	if err := db.AutoMigrate(&model.Option{}); err != nil {
		t.Fatalf("failed to migrate option table: %v", err)
	}

	originalDB := model.DB
	originalProviderMode := setting.PaymentProviderMode
	originalWeChatAppID := setting.WeChatAppID
	originalOptionMap := common.OptionMap
	t.Cleanup(func() {
		model.DB = originalDB
		setting.PaymentProviderMode = originalProviderMode
		setting.WeChatAppID = originalWeChatAppID
		common.OptionMapRWMutex.Lock()
		common.OptionMap = originalOptionMap
		common.OptionMapRWMutex.Unlock()
	})

	model.DB = db
	setting.PaymentProviderMode = setting.PaymentProviderModeWeChatNativeV2
	setting.WeChatAppID = "wx-test-appid"
	model.InitOptionMap()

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

	foundProviderMode := false
	foundAppID := false
	for _, item := range items {
		switch item.Key {
		case "PaymentProviderMode":
			foundProviderMode = true
			if item.Value != setting.PaymentProviderModeWeChatNativeV2 {
				t.Fatalf("expected PaymentProviderMode %q, got %q", setting.PaymentProviderModeWeChatNativeV2, item.Value)
			}
		case "WeChatAppID":
			foundAppID = true
			if item.Value != "wx-test-appid" {
				t.Fatalf("expected WeChatAppID %q, got %q", "wx-test-appid", item.Value)
			}
		}
	}
	if !foundProviderMode {
		t.Fatalf("expected PaymentProviderMode option to be present")
	}
	if !foundAppID {
		t.Fatalf("expected WeChatAppID option to be present")
	}
}

func TestGetOptionsNormalizesPaymentProviderMode(t *testing.T) {
	gin.SetMode(gin.TestMode)
	snapshotOptionMapForTest(t)

	testCases := []struct {
		name  string
		input string
	}{
		{name: "blank", input: ""},
		{name: "invalid", input: "not-a-real-mode"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			db, err := gorm.Open(sqlite.Open("file:option_test_provider_mode_"+tc.name+"?mode=memory&cache=shared"), &gorm.Config{})
			if err != nil {
				t.Fatalf("failed to open in-memory db: %v", err)
			}
			if err := db.AutoMigrate(&model.Option{}); err != nil {
				t.Fatalf("failed to migrate option table: %v", err)
			}

			originalDB := model.DB
			originalProviderMode := setting.PaymentProviderMode
			originalOptionMap := common.OptionMap
			t.Cleanup(func() {
				model.DB = originalDB
				setting.PaymentProviderMode = originalProviderMode
				common.OptionMapRWMutex.Lock()
				common.OptionMap = originalOptionMap
				common.OptionMapRWMutex.Unlock()
			})

			model.DB = db
			model.InitOptionMap()

			if err := model.UpdateOption("PaymentProviderMode", tc.input); err != nil {
				t.Fatalf("failed to update PaymentProviderMode: %v", err)
			}

			var stored model.Option
			if err := db.First(&stored, "key = ?", "PaymentProviderMode").Error; err != nil {
				t.Fatalf("failed to load stored option: %v", err)
			}
			if stored.Value != setting.PaymentProviderModeEpay {
				t.Fatalf("expected stored PaymentProviderMode %q, got %q", setting.PaymentProviderModeEpay, stored.Value)
			}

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
				if item.Key == "PaymentProviderMode" {
					found = true
					if item.Value != setting.PaymentProviderModeEpay {
						t.Fatalf("expected PaymentProviderMode %q, got %q", setting.PaymentProviderModeEpay, item.Value)
					}
				}
			}
			if !found {
				t.Fatalf("expected PaymentProviderMode option to be present")
			}
		})
	}
}
