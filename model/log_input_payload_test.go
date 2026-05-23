package model

import (
	"context"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupLogInputPayloadTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false

	dsn := "file:log_input_payload_test?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	originalDB := DB
	originalLogDB := LOG_DB
	DB = db
	LOG_DB = db

	require.NoError(t, db.AutoMigrate(&Log{}, &LogInputPayload{}))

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

func TestCreateLogInputPayloadIngress_InsertOnceAndPreservePayload(t *testing.T) {
	setupLogInputPayloadTestDB(t)

	first := &LogInputPayload{
		RequestId:          "req-insert-once",
		CreatedAt:          time.Now().Unix(),
		ExpiresAt:          time.Now().Add(180 * 24 * time.Hour).Unix(),
		UserId:             11,
		TokenId:            22,
		RequestedModelName: "gpt-4.1-mini",
		RequestPath:        "/v1/chat/completions",
		CaptureStatus:      LogInputPayloadStatusCaptured,
		PayloadEncoding:    LogInputPayloadEncodingGzip,
		PayloadBytes:       []byte("first-payload"),
		PayloadSize:        int64(len("first-payload")),
		PayloadSHA256:      "sha-first",
	}
	require.NoError(t, CreateLogInputPayloadIngress(first))

	second := &LogInputPayload{
		RequestId:          "req-insert-once",
		CreatedAt:          time.Now().Unix(),
		ExpiresAt:          time.Now().Add(180 * 24 * time.Hour).Unix(),
		UserId:             11,
		TokenId:            22,
		RequestedModelName: "gpt-4.1-nano",
		RequestPath:        "/v1/chat/completions",
		CaptureStatus:      LogInputPayloadStatusCaptured,
		PayloadEncoding:    LogInputPayloadEncodingGzip,
		PayloadBytes:       []byte("second-payload"),
		PayloadSize:        int64(len("second-payload")),
		PayloadSHA256:      "sha-second",
	}
	require.NoError(t, CreateLogInputPayloadIngress(second))

	stored, err := GetLogInputPayloadByRequestID("req-insert-once")
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, []byte("first-payload"), stored.PayloadBytes)
	assert.Equal(t, "sha-first", stored.PayloadSHA256)
	assert.Equal(t, "gpt-4.1-mini", stored.RequestedModelName)
}

func TestEnrichLogInputPayload_UpdatesSettledFieldsOnly(t *testing.T) {
	setupLogInputPayloadTestDB(t)

	base := &LogInputPayload{
		RequestId:          "req-enrich",
		CreatedAt:          time.Now().Unix(),
		ExpiresAt:          time.Now().Add(180 * 24 * time.Hour).Unix(),
		UserId:             1,
		TokenId:            2,
		RequestedModelName: "requested-model",
		RequestPath:        "/v1/responses",
		CaptureStatus:      LogInputPayloadStatusCaptured,
		PayloadEncoding:    LogInputPayloadEncodingGzip,
		PayloadBytes:       []byte("payload"),
		PayloadSize:        int64(len("payload")),
		PayloadSHA256:      "sha-payload",
	}
	require.NoError(t, CreateLogInputPayloadIngress(base))

	enrichment := LogInputPayloadEnrichment{
		FinalModelName: "final-model",
		ChannelId:      99,
		RetryCount:     2,
		FailureReason:  "upstream retry",
		EnrichedAt:     time.Now().Unix(),
	}
	require.NoError(t, EnrichLogInputPayload("req-enrich", enrichment))

	stored, err := GetLogInputPayloadByRequestID("req-enrich")
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, "requested-model", stored.RequestedModelName)
	assert.Equal(t, "final-model", stored.FinalModelName)
	assert.Equal(t, 99, stored.ChannelId)
	assert.Equal(t, 2, stored.RetryCount)
	assert.Equal(t, "upstream retry", stored.FailureReason)
	assert.Equal(t, []byte("payload"), stored.PayloadBytes)
}

func TestCreateLogInputPayloadIngress_AppliesIngressDataAfterEarlyEnrichment(t *testing.T) {
	setupLogInputPayloadTestDB(t)

	enrichment := LogInputPayloadEnrichment{
		FinalModelName: "final-model",
		ChannelId:      77,
		RetryCount:     3,
		FailureReason:  "retry exhausted",
		EnrichedAt:     time.Now().Unix(),
	}
	require.NoError(t, EnrichLogInputPayload("req-race", enrichment))

	ingress := &LogInputPayload{
		RequestId:          "req-race",
		CreatedAt:          time.Now().Unix(),
		ExpiresAt:          time.Now().Add(180 * 24 * time.Hour).Unix(),
		UserId:             9,
		TokenId:            10,
		RequestedModelName: "requested-model",
		RequestPath:        "/v1/chat/completions",
		CaptureStatus:      LogInputPayloadStatusCaptured,
		PayloadEncoding:    LogInputPayloadEncodingGzip,
		PayloadBytes:       []byte("payload-after-enrich"),
		PayloadSize:        int64(len("payload-after-enrich")),
		PayloadSHA256:      "sha-after-enrich",
	}
	require.NoError(t, CreateLogInputPayloadIngress(ingress))

	stored, err := GetLogInputPayloadByRequestID("req-race")
	require.NoError(t, err)
	require.NotNil(t, stored)
	assert.Equal(t, "requested-model", stored.RequestedModelName)
	assert.Equal(t, "/v1/chat/completions", stored.RequestPath)
	assert.Equal(t, LogInputPayloadStatusCaptured, stored.CaptureStatus)
	assert.Equal(t, []byte("payload-after-enrich"), stored.PayloadBytes)
	assert.Equal(t, "sha-after-enrich", stored.PayloadSHA256)
	assert.Equal(t, "final-model", stored.FinalModelName)
	assert.Equal(t, 77, stored.ChannelId)
	assert.Equal(t, 3, stored.RetryCount)
	assert.Equal(t, "retry exhausted", stored.FailureReason)
	assert.NotZero(t, stored.CreatedAt)
	assert.NotZero(t, stored.ExpiresAt)
}

func TestDeleteExpiredLogInputPayloads_DeletesOnlyExpiredRows(t *testing.T) {
	setupLogInputPayloadTestDB(t)

	now := time.Now().Unix()
	expired := &LogInputPayload{
		RequestId:          "req-expired",
		CreatedAt:          now - 1000,
		ExpiresAt:          now - 1,
		RequestedModelName: "expired-model",
		RequestPath:        "/v1/chat/completions",
		CaptureStatus:      LogInputPayloadStatusCaptured,
	}
	active := &LogInputPayload{
		RequestId:          "req-active",
		CreatedAt:          now,
		ExpiresAt:          now + 1000,
		RequestedModelName: "active-model",
		RequestPath:        "/v1/chat/completions",
		CaptureStatus:      LogInputPayloadStatusCaptured,
	}
	require.NoError(t, LOG_DB.Create(expired).Error)
	require.NoError(t, LOG_DB.Create(active).Error)

	deleted, err := DeleteExpiredLogInputPayloads(context.Background(), now, 100)
	require.NoError(t, err)
	assert.EqualValues(t, 1, deleted)

	missing, err := GetLogInputPayloadByRequestID("req-expired")
	require.Error(t, err)
	assert.Nil(t, missing)

	stillThere, err := GetLogInputPayloadByRequestID("req-active")
	require.NoError(t, err)
	require.NotNil(t, stillThere)
	assert.Equal(t, "req-active", stillThere.RequestId)
}

func TestDeleteExpiredLogInputPayloads_RespectsBatchLimit(t *testing.T) {
	setupLogInputPayloadTestDB(t)

	now := time.Now().Unix()
	for i := 0; i < 5; i++ {
		require.NoError(t, LOG_DB.Create(&LogInputPayload{
			RequestId:     "req-expired-limit-" + string(rune('a'+i)),
			CreatedAt:     now - 1000,
			ExpiresAt:     now - 1,
			CaptureStatus: LogInputPayloadStatusCaptured,
		}).Error)
	}

	deleted, err := DeleteExpiredLogInputPayloads(context.Background(), now, 3)
	require.NoError(t, err)
	assert.EqualValues(t, 3, deleted)

	var remainingExpired int64
	require.NoError(t, LOG_DB.Model(&LogInputPayload{}).
		Where("expires_at <= ?", now).
		Count(&remainingExpired).Error)
	assert.EqualValues(t, 2, remainingExpired)
}
