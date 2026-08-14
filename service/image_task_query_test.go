package service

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
)

func setupImageTaskQueryTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false
	common.MemoryCacheEnabled = false

	dsn := "file:image_task_query_test?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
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

func TestQueryImageTaskStatus_UsesOriginalChannelAndNormalizesSubmitted(t *testing.T) {
	setupImageTaskQueryTestDB(t)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/v1/tasks/task_query_1", r.URL.Path)
		assert.Equal(t, "Bearer sk-image", r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"data":[{"status":"submitted","task_id":"task_query_1"}]}`))
	}))
	defer upstream.Close()

	baseURL := upstream.URL
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:      9001,
		Type:    constant.ChannelTypeOpenAI,
		Key:     "sk-image",
		Name:    "image-channel",
		BaseURL: &baseURL,
		Status:  common.ChannelStatusEnabled,
	}).Error)

	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:      "task_query_1",
		UserId:      601,
		ChannelId:   9001,
		ChannelType: constant.ChannelTypeOpenAI,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      model.ImageTaskStatusSubmitted,
	}))

	result, err := QueryImageTaskStatus(601, "task_query_1")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "task_query_1", result.TaskID)
	assert.Equal(t, "submitted", result.Status)
	assert.Nil(t, result.Data)
	assert.Nil(t, result.Error)
}

func TestQueryImageTaskStatus_ReturnsNotFoundForWrongUser(t *testing.T) {
	setupImageTaskQueryTestDB(t)

	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:      "task_query_2",
		UserId:      701,
		ChannelId:   1,
		ChannelType: constant.ChannelTypeOpenAI,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      model.ImageTaskStatusSubmitted,
	}))

	result, err := QueryImageTaskStatus(702, "task_query_2")
	require.Error(t, err)
	assert.Nil(t, result)
}

func TestQueryImageTaskStatus_NormalizesSuccessAndUpdatesSnapshot(t *testing.T) {
	setupImageTaskQueryTestDB(t)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"data":{"task_id":"task_query_3","status":"success","result":{"created":123,"data":[{"url":"https://example.com/final.png"}]}}}`))
	}))
	defer upstream.Close()

	baseURL := upstream.URL
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:      9002,
		Type:    constant.ChannelTypeOpenAI,
		Key:     "sk-image",
		Name:    "image-channel-2",
		BaseURL: &baseURL,
		Status:  common.ChannelStatusEnabled,
	}).Error)

	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:      "task_query_3",
		UserId:      801,
		ChannelId:   9002,
		ChannelType: constant.ChannelTypeOpenAI,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      model.ImageTaskStatusSubmitted,
	}))

	result, err := QueryImageTaskStatus(801, "task_query_3")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "succeeded", result.Status)
	require.NotNil(t, result.Data)
	resultMap, ok := result.Data.(map[string]any)
	require.True(t, ok)
	dataItems, ok := resultMap["data"].([]any)
	require.True(t, ok)
	firstItem, ok := dataItems[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "http://localhost:3000/v1/images/tasks/task_query_3/content/0", firstItem["url"])

	stored, err := model.GetImageTaskByTaskID(801, "task_query_3")
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, model.ImageTaskStatusSucceeded, stored.Status)
	assert.NotEmpty(t, stored.ResponseBody)

	sourceURL, err := ExtractImageTaskContentURL(stored, 0)
	require.NoError(t, err)
	assert.Equal(t, "https://example.com/final.png", sourceURL)
}

func TestQueryImageTaskStatus_RewritesTopLevelDataArrayURLs(t *testing.T) {
	setupImageTaskQueryTestDB(t)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"data":[{"status":"success","url":"https://upstream.example/img.png"}]}`))
	}))
	defer upstream.Close()

	baseURL := upstream.URL
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:      9003,
		Type:    constant.ChannelTypeOpenAI,
		Key:     "sk-image",
		Name:    "image-channel-3",
		BaseURL: &baseURL,
		Status:  common.ChannelStatusEnabled,
	}).Error)

	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:      "task_query_4",
		UserId:      802,
		ChannelId:   9003,
		ChannelType: constant.ChannelTypeOpenAI,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      model.ImageTaskStatusSubmitted,
	}))

	result, err := QueryImageTaskStatus(802, "task_query_4")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "succeeded", result.Status)
	dataItems, ok := result.Data.([]any)
	require.True(t, ok)
	require.Len(t, dataItems, 1)
	firstItem, ok := dataItems[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "http://localhost:3000/v1/images/tasks/task_query_4/content/0", firstItem["url"])
	assert.NotEqual(t, "https://upstream.example/img.png", firstItem["url"])
}

func TestQueryImageTaskStatus_RewritesCreatedDataArrayURLs(t *testing.T) {
	setupImageTaskQueryTestDB(t)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"created":123,"data":[{"url":"https://upstream.example/created.png"}]}`))
	}))
	defer upstream.Close()

	baseURL := upstream.URL
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:      9004,
		Type:    constant.ChannelTypeOpenAI,
		Key:     "sk-image",
		Name:    "image-channel-4",
		BaseURL: &baseURL,
		Status:  common.ChannelStatusEnabled,
	}).Error)

	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:      "task_query_5",
		UserId:      803,
		ChannelId:   9004,
		ChannelType: constant.ChannelTypeOpenAI,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      model.ImageTaskStatusSubmitted,
	}))

	result, err := QueryImageTaskStatus(803, "task_query_5")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "succeeded", result.Status)
	resultMap, ok := result.Data.(map[string]any)
	require.True(t, ok)
	dataItems, ok := resultMap["data"].([]any)
	require.True(t, ok)
	require.Len(t, dataItems, 1)
	firstItem, ok := dataItems[0].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "http://localhost:3000/v1/images/tasks/task_query_5/content/0", firstItem["url"])
	assert.NotEqual(t, "https://upstream.example/created.png", firstItem["url"])
}

func TestQueryImageTaskStatus_RewritesSingleDataURLAndKeepsStoredSourceURL(t *testing.T) {
	setupImageTaskQueryTestDB(t)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"data":{"status":"success","url":"https://upstream.example/single.png"}}`))
	}))
	defer upstream.Close()

	baseURL := upstream.URL
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:      9005,
		Type:    constant.ChannelTypeOpenAI,
		Key:     "sk-image",
		Name:    "image-channel-5",
		BaseURL: &baseURL,
		Status:  common.ChannelStatusEnabled,
	}).Error)

	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:      "task_query_6",
		UserId:      804,
		ChannelId:   9005,
		ChannelType: constant.ChannelTypeOpenAI,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      model.ImageTaskStatusSubmitted,
	}))

	result, err := QueryImageTaskStatus(804, "task_query_6")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "succeeded", result.Status)
	resultMap, ok := result.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "http://localhost:3000/v1/images/tasks/task_query_6/content/0", resultMap["url"])
	assert.NotEqual(t, "https://upstream.example/single.png", resultMap["url"])

	stored, err := model.GetImageTaskByTaskID(804, "task_query_6")
	require.NoError(t, err)
	sourceURL, err := ExtractImageTaskContentURL(stored, 0)
	require.NoError(t, err)
	assert.Equal(t, "https://upstream.example/single.png", sourceURL)
}

func TestQueryImageTaskStatus_RewritesSingleDataB64AndExtractsDataURL(t *testing.T) {
	setupImageTaskQueryTestDB(t)

	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":200,"data":{"status":"success","b64_json":"aW1hZ2UtYnl0ZXM="}}`))
	}))
	defer upstream.Close()

	baseURL := upstream.URL
	require.NoError(t, model.DB.Create(&model.Channel{
		Id:      9006,
		Type:    constant.ChannelTypeOpenAI,
		Key:     "sk-image",
		Name:    "image-channel-6",
		BaseURL: &baseURL,
		Status:  common.ChannelStatusEnabled,
	}).Error)

	require.NoError(t, model.CreateImageTask(&model.ImageTask{
		TaskID:      "task_query_7",
		UserId:      805,
		ChannelId:   9006,
		ChannelType: constant.ChannelTypeOpenAI,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      model.ImageTaskStatusSubmitted,
	}))

	result, err := QueryImageTaskStatus(805, "task_query_7")
	require.NoError(t, err)
	require.NotNil(t, result)
	assert.Equal(t, "succeeded", result.Status)
	resultMap, ok := result.Data.(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "http://localhost:3000/v1/images/tasks/task_query_7/content/0", resultMap["url"])
	assert.NotContains(t, resultMap, "b64_json")

	stored, err := model.GetImageTaskByTaskID(805, "task_query_7")
	require.NoError(t, err)
	sourceURL, err := ExtractImageTaskContentURL(stored, 0)
	require.NoError(t, err)
	assert.Equal(t, "data:image/png;base64,aW1hZ2UtYnl0ZXM=", sourceURL)
}
