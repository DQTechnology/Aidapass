package model

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupImageTaskTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false

	dsn := "file:image_task_test?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	originalDB := DB
	originalLogDB := LOG_DB
	DB = db
	LOG_DB = db

	require.NoError(t, db.AutoMigrate(&ImageTask{}))

	t.Cleanup(func() {
		DB = originalDB
		LOG_DB = originalLogDB
		sqlDB, err := db.DB()
		if err == nil {
			_ = sqlDB.Close()
		}
	})

	return db
}

func TestCreateImageTask_PersistsRecord(t *testing.T) {
	setupImageTaskTestDB(t)

	task := &ImageTask{
		TaskID:      "upstream-task-1",
		UserId:      101,
		ChannelId:   11,
		ChannelType: 1,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      ImageTaskStatusSubmitted,
		Progress:    "0%",
		RequestBody: json.RawMessage(`{"model":"gpt-image-2"}`),
	}

	require.NoError(t, CreateImageTask(task))

	stored, err := GetImageTaskByTaskID(101, "upstream-task-1")
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, 11, stored.ChannelId)
	assert.Equal(t, "gpt-image-2", stored.Model)
	assert.Equal(t, ImageTaskStatusSubmitted, stored.Status)
}

func TestGetImageTaskByTaskID_IsUserScoped(t *testing.T) {
	setupImageTaskTestDB(t)

	require.NoError(t, CreateImageTask(&ImageTask{
		TaskID:      "upstream-task-2",
		UserId:      201,
		ChannelId:   22,
		ChannelType: 1,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      ImageTaskStatusSubmitted,
	}))

	stored, err := GetImageTaskByTaskID(202, "upstream-task-2")
	require.Error(t, err)
	assert.Nil(t, stored)
}

func TestUpdateImageTaskStatus_UpdatesSnapshotFields(t *testing.T) {
	setupImageTaskTestDB(t)

	require.NoError(t, CreateImageTask(&ImageTask{
		TaskID:      "upstream-task-3",
		UserId:      301,
		ChannelId:   33,
		ChannelType: 1,
		Platform:    "openai",
		Model:       "gpt-image-2",
		Status:      ImageTaskStatusSubmitted,
	}))

	before, err := GetImageTaskByTaskID(301, "upstream-task-3")
	require.NoError(t, err)
	require.NotNil(t, before)

	time.Sleep(1 * time.Second)

	require.NoError(t, UpdateImageTaskStatus(301, "upstream-task-3", ImageTaskUpdate{
		Status:       ImageTaskStatusSucceeded,
		Progress:     "100%",
		FailReason:   "",
		ResponseBody: json.RawMessage(`{"status":"succeeded"}`),
	}))

	after, err := GetImageTaskByTaskID(301, "upstream-task-3")
	require.NoError(t, err)
	require.NotNil(t, after)
	assert.Equal(t, ImageTaskStatusSucceeded, after.Status)
	assert.Equal(t, "100%", after.Progress)
	assert.JSONEq(t, `{"status":"succeeded"}`, string(after.ResponseBody))
	assert.Greater(t, after.UpdatedAt, before.UpdatedAt)
}
