package controller

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

func setupImageTaskContentTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false
	common.MemoryCacheEnabled = false

	db, err := gorm.Open(sqlite.Open("file:image_task_content_test?mode=memory&cache=shared"), &gorm.Config{})
	require.NoError(t, err)

	originalDB := model.DB
	originalLogDB := model.LOG_DB
	model.DB = db
	model.LOG_DB = db
	require.NoError(t, db.AutoMigrate(&model.Channel{}, &model.ImageTask{}))

	t.Cleanup(func() {
		model.DB = originalDB
		model.LOG_DB = originalLogDB
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

func TestGetImageTaskContent_StreamsUpstreamImage(t *testing.T) {
	setupImageTaskContentTestDB(t)
	fetchSetting := system_setting.GetFetchSetting()
	originalAllowPrivateIP := fetchSetting.AllowPrivateIp
	fetchSetting.AllowPrivateIp = true
	t.Cleanup(func() {
		fetchSetting.AllowPrivateIp = originalAllowPrivateIP
	})

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write([]byte("png-binary"))
	}))
	defer upstream.Close()
	upstreamURL, err := url.Parse(upstream.URL)
	require.NoError(t, err)
	originalAllowedPorts := append([]string{}, fetchSetting.AllowedPorts...)
	fetchSetting.AllowedPorts = append(fetchSetting.AllowedPorts, upstreamURL.Port())
	t.Cleanup(func() {
		fetchSetting.AllowedPorts = originalAllowedPorts
	})

	baseURL := "https://api.openai.com"
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:      9201,
		Type:    constant.ChannelTypeOpenAI,
		Key:     "sk-image-content",
		Name:    "image-content-channel",
		BaseURL: &baseURL,
		Status:  common.ChannelStatusEnabled,
	}).Error)

	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:       "task_content_1",
		UserId:       1001,
		ChannelId:    9201,
		ChannelType:  constant.ChannelTypeOpenAI,
		Platform:     "openai",
		Model:        "gpt-image-2",
		Status:       model.ImageTaskStatusSucceeded,
		ResponseBody: []byte(`{"code":200,"data":{"task_id":"task_content_1","status":"success","result":{"created":123,"data":[{"url":"` + upstream.URL + `/img.png"}]}}}`),
	}))

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest(http.MethodGet, "/v1/images/tasks/task_content_1/content/0", nil)
	c.Request = req
	c.Params = gin.Params{
		{Key: "task_id", Value: "task_content_1"},
		{Key: "index", Value: "0"},
	}
	c.Set("id", 1001)

	GetImageTaskContent(c)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "image/png", rec.Header().Get("Content-Type"))
	cacheControl := strings.ToLower(rec.Header().Get("Cache-Control"))
	assert.NotContains(t, cacheControl, "public")
	require.True(t, strings.Contains(cacheControl, "no-store") || strings.Contains(cacheControl, "private"))
	if strings.Contains(cacheControl, "private") {
		assert.Contains(t, rec.Header().Values("Vary"), "Authorization")
	}
	assert.Equal(t, "png-binary", rec.Body.String())
}

func TestGetImageTaskContent_StreamsStoredBase64Image(t *testing.T) {
	setupImageTaskContentTestDB(t)

	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:       "task_content_b64",
		UserId:       1002,
		Status:       model.ImageTaskStatusSucceeded,
		ResponseBody: []byte(`{"code":200,"data":{"status":"success","b64_json":"cG5nLWJpbmFyeQ=="}}`),
	}))

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest(http.MethodGet, "/v1/images/tasks/task_content_b64/content/0", nil)
	c.Request = req
	c.Params = gin.Params{
		{Key: "task_id", Value: "task_content_b64"},
		{Key: "index", Value: "0"},
	}
	c.Set("id", 1002)

	GetImageTaskContent(c)

	require.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, "image/png", rec.Header().Get("Content-Type"))
	assert.Equal(t, "no-store", rec.Header().Get("Cache-Control"))
	assert.Equal(t, "png-binary", rec.Body.String())
}
