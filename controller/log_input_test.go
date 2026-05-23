package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func setupLogInputControllerTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	gin.SetMode(gin.TestMode)
	common.UsingSQLite = true
	common.UsingMySQL = false
	common.UsingPostgreSQL = false

	dsn := "file:log_input_controller_test?mode=memory&cache=shared"
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	require.NoError(t, err)

	originalDB := model.DB
	originalLogDB := model.LOG_DB
	model.DB = db
	model.LOG_DB = db
	require.NoError(t, db.AutoMigrate(&model.LogInputPayload{}))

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

func TestGetLogInputPayloadRejectsNonAdmin(t *testing.T) {
	setupLogInputControllerTestDB(t)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/log/raw/req-denied", nil)
	ctx.Params = gin.Params{{Key: "request_id", Value: "req-denied"}}
	ctx.Set("role", common.RoleCommonUser)

	GetLogInputPayload(ctx)

	require.Equal(t, http.StatusForbidden, recorder.Code)
}

func TestGetLogInputPayloadReturnsPayloadForAdmin(t *testing.T) {
	setupLogInputControllerTestDB(t)

	require.NoError(t, model.LOG_DB.Create(&model.LogInputPayload{
		RequestId:          "req-admin-read",
		CreatedAt:          time.Now().Unix(),
		ExpiresAt:          time.Now().Add(180 * 24 * time.Hour).Unix(),
		RequestedModelName: "gpt-4.1-mini",
		RequestPath:        "/v1/chat/completions",
		CaptureStatus:      model.LogInputPayloadStatusCaptured,
		PayloadEncoding:    model.LogInputPayloadEncodingGzip,
		PayloadBytes:       []byte("payload"),
		PayloadSize:        int64(len("payload")),
		PayloadSHA256:      "sha",
	}).Error)

	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = httptest.NewRequest(http.MethodGet, "/api/log/raw/req-admin-read", nil)
	ctx.Params = gin.Params{{Key: "request_id", Value: "req-admin-read"}}
	ctx.Set("role", common.RoleAdminUser)

	GetLogInputPayload(ctx)

	require.Equal(t, http.StatusOK, recorder.Code)
	require.Contains(t, recorder.Body.String(), "req-admin-read")
	require.Contains(t, recorder.Body.String(), "payload")
}
