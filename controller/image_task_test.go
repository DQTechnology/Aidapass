package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	"github.com/gin-gonic/gin"
)

func setupImageTaskControllerTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false
	common.MemoryCacheEnabled = false

	db, err := gorm.Open(sqlite.Open("file:image_task_controller_test?mode=memory&cache=shared"), &gorm.Config{})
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

func TestGetImageTaskStatus_ReturnsNormalizedPayload(t *testing.T) {
	setupImageTaskControllerTestDB(t)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"data":[{"status":"submitted","task_id":"task_controller_1"}]}`))
	}))
	defer upstream.Close()

	baseURL := upstream.URL
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:      9101,
		Type:    constant.ChannelTypeOpenAI,
		Key:     "sk-controller",
		Name:    "controller-channel",
		BaseURL: &baseURL,
		Status:  common.ChannelStatusEnabled,
	}).Error)
	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:      "task_controller_1",
		UserId:      901,
		ChannelId:   9101,
		ChannelType: constant.ChannelTypeOpenAI,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      model.ImageTaskStatusSubmitted,
	}))

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest(http.MethodGet, "/v1/images/tasks/task_controller_1", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "task_id", Value: "task_controller_1"}}
	c.Set("id", 901)

	GetImageTaskStatus(c)

	require.Equal(t, http.StatusOK, rec.Code)
	var payload map[string]any
	require.NoError(t, common.Unmarshal(rec.Body.Bytes(), &payload))
	assert.Equal(t, "task_controller_1", payload["task_id"])
	assert.Equal(t, "submitted", payload["status"])
}

func TestGetImageTaskStatus_Returns404WhenTaskMissing(t *testing.T) {
	setupImageTaskControllerTestDB(t)

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest(http.MethodGet, "/v1/images/tasks/task_missing", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "task_id", Value: "task_missing"}}
	c.Set("id", 902)

	GetImageTaskStatus(c)

	require.Equal(t, http.StatusNotFound, rec.Code)
	assert.Contains(t, rec.Body.String(), "Task not found")
}

func TestGetImageTaskStatus_Returns502WhenUpstreamFails(t *testing.T) {
	setupImageTaskControllerTestDB(t)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"bad gateway"}`, http.StatusBadGateway)
	}))
	defer upstream.Close()

	baseURL := upstream.URL
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:      9102,
		Type:    constant.ChannelTypeOpenAI,
		Key:     "sk-controller",
		Name:    "controller-channel-2",
		BaseURL: &baseURL,
		Status:  common.ChannelStatusEnabled,
	}).Error)
	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:      "task_controller_2",
		UserId:      903,
		ChannelId:   9102,
		ChannelType: constant.ChannelTypeOpenAI,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      model.ImageTaskStatusSubmitted,
	}))

	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	req := httptest.NewRequest(http.MethodGet, "/v1/images/tasks/task_controller_2", nil)
	c.Request = req
	c.Params = gin.Params{{Key: "task_id", Value: "task_controller_2"}}
	c.Set("id", 903)

	GetImageTaskStatus(c)

	require.Equal(t, http.StatusBadGateway, rec.Code)
	assert.Contains(t, rec.Body.String(), "Failed to query image task")
}
