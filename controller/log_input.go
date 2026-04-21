package controller

import (
	"errors"
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetLogInputPayload(c *gin.Context) {
	if c.GetInt("role") < common.RoleAdminUser {
		c.JSON(http.StatusForbidden, gin.H{
			"success": false,
			"message": "forbidden",
		})
		return
	}

	requestID := c.Param("request_id")
	payload, err := model.GetLogInputPayloadByRequestID(requestID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "log input payload not found",
			})
			return
		}
		common.ApiError(c, err)
		return
	}

	decodedPayload, decodeErr := payload.DecodePayloadBytes()
	if decodeErr != nil {
		common.ApiError(c, decodeErr)
		return
	}

	var payloadData any
	if len(decodedPayload) > 0 {
		if err = common.Unmarshal(decodedPayload, &payloadData); err != nil {
			payloadData = string(decodedPayload)
		}
	}

	common.ApiSuccess(c, gin.H{
		"request_id":           payload.RequestId,
		"created_at":           payload.CreatedAt,
		"expires_at":           payload.ExpiresAt,
		"capture_status":       payload.CaptureStatus,
		"user_id":              payload.UserId,
		"token_id":             payload.TokenId,
		"requested_model_name": payload.RequestedModelName,
		"final_model_name":     payload.FinalModelName,
		"request_path":         payload.RequestPath,
		"payload_encoding":     payload.PayloadEncoding,
		"payload_size":         payload.PayloadSize,
		"payload_sha256":       payload.PayloadSHA256,
		"channel_id":           payload.ChannelId,
		"retry_count":          payload.RetryCount,
		"enriched_at":          payload.EnrichedAt,
		"failure_reason":       payload.FailureReason,
		"payload":              payloadData,
	})
}
