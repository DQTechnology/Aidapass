package service

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupImageTaskSubmitTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false

	dsn := "file:image_task_submit_test?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	originalDB := model.DB
	originalLogDB := model.LOG_DB
	model.DB = db
	model.LOG_DB = db

	require.NoError(t, db.AutoMigrate(&model.ImageTask{}))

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

func TestMaybeRecordAsyncImageTask_CreatesRecordForAsyncSubmitResponse(t *testing.T) {
	setupImageTaskSubmitTestDB(t)

	info := &relaycommon.RelayInfo{
		UserId:          501,
		OriginModelName: "gpt-image-2",
		Request: &dto.ImageRequest{
			Model:  "gpt-image-2",
			Prompt: "cute things",
		},
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelId:   77,
			ChannelType: 1,
		},
	}

	recorded, err := MaybeRecordAsyncImageTask(info, []byte(`{"code":200,"data":[{"status":"submitted","task_id":"task_async_1"}]}`))
	require.NoError(t, err)
	assert.True(t, recorded)

	stored, err := model.GetImageTaskByTaskID(501, "task_async_1")
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, 77, stored.ChannelId)
	assert.Equal(t, "gpt-image-2", stored.Model)
	assert.Equal(t, model.ImageTaskStatusSubmitted, stored.Status)
}

func TestMaybeRecordAsyncImageTask_NoOpForFinalImageResponse(t *testing.T) {
	setupImageTaskSubmitTestDB(t)

	info := &relaycommon.RelayInfo{
		UserId:          502,
		OriginModelName: "gpt-image-2",
		ChannelMeta: &relaycommon.ChannelMeta{
			ChannelId:   88,
			ChannelType: 1,
		},
	}

	recorded, err := MaybeRecordAsyncImageTask(info, []byte(`{"created":123,"data":[{"url":"https://example.com/a.png"}]}`))
	require.NoError(t, err)
	assert.False(t, recorded)

	stored, err := model.GetImageTaskByTaskID(502, "task_async_missing")
	require.Error(t, err)
	assert.Nil(t, stored)
}
