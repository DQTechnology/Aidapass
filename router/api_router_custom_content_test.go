package router

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

type customContentRouteResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	Data    string `json:"data"`
}

func setOptionMapValueForRouterTest(t *testing.T, key string, value string) {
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

func assertPublicCustomContentRoute(t *testing.T, path string, expected string) {
	t.Helper()

	gin.SetMode(gin.TestMode)
	engine := gin.New()
	SetApiRouter(engine)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, path, nil)
	engine.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected %s to return 200, got %d: %s", path, recorder.Code, recorder.Body.String())
	}

	var response customContentRouteResponse
	if err := common.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode %s response: %v", path, err)
	}
	if !response.Success {
		t.Fatalf("expected success response for %s, got message: %s", path, response.Message)
	}

	if response.Data != expected {
		t.Fatalf("unexpected content for %s: %q", path, response.Data)
	}

	postRecorder := httptest.NewRecorder()
	postRequest := httptest.NewRequest(http.MethodPost, path, nil)
	engine.ServeHTTP(postRecorder, postRequest)
	if postRecorder.Code != http.StatusNotFound {
		t.Fatalf("expected %s POST to be unavailable, got %d", path, postRecorder.Code)
	}
}

func TestAgentSquareContentRouteIsPublicGetOnly(t *testing.T) {
	const expected = "<iframe src=\"http://10.86.168.123:3000\"></iframe>"
	setOptionMapValueForRouterTest(t, "AgentSquareContent", expected)

	assertPublicCustomContentRoute(t, "/api/agent_square_content", expected)
}

func TestConfigGuideContentRouteIsPublicGetOnly(t *testing.T) {
	const expected = "<iframe src=\"https://aipass.digquant.com/config-guide/\"></iframe>"
	setOptionMapValueForRouterTest(t, "ConfigGuideContent", expected)

	assertPublicCustomContentRoute(t, "/api/config_guide_content", expected)
}
