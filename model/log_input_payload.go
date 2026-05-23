package model

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	LogInputPayloadStatusCaptured        = "captured"
	LogInputPayloadStatusSkippedTooLarge = "skipped_too_large"
	LogInputPayloadStatusSkippedReadFail = "skipped_read_failed"
	LogInputPayloadStatusEnqueueDropped  = "dropped_queue_full"
)

const (
	LogInputPayloadEncodingNone = "none"
	LogInputPayloadEncodingGzip = "gzip"
)

type LogInputPayload struct {
	Id                 int    `json:"id" gorm:"primaryKey"`
	RequestId          string `json:"request_id" gorm:"type:varchar(64);uniqueIndex"`
	CreatedAt          int64  `json:"created_at" gorm:"bigint;index"`
	ExpiresAt          int64  `json:"expires_at" gorm:"bigint;index"`
	CaptureStatus      string `json:"capture_status" gorm:"type:varchar(32);index"`
	UserId             int    `json:"user_id" gorm:"index"`
	TokenId            int    `json:"token_id" gorm:"index"`
	RequestedModelName string `json:"requested_model_name" gorm:"type:varchar(255);default:''"`
	FinalModelName     string `json:"final_model_name" gorm:"type:varchar(255);default:''"`
	RequestPath        string `json:"request_path" gorm:"type:varchar(255);default:''"`
	PayloadEncoding    string `json:"payload_encoding" gorm:"type:varchar(32);default:''"`
	PayloadBytes       []byte `json:"payload_bytes,omitempty"`
	PayloadSize        int64  `json:"payload_size" gorm:"bigint;default:0"`
	PayloadSHA256      string `json:"payload_sha256" gorm:"type:varchar(64);default:''"`
	ChannelId          int    `json:"channel_id" gorm:"index"`
	RetryCount         int    `json:"retry_count" gorm:"default:0"`
	EnrichedAt         int64  `json:"enriched_at" gorm:"bigint;default:0"`
	FailureReason      string `json:"failure_reason" gorm:"type:text"`
}

type LogInputPayloadEnrichment struct {
	FinalModelName string
	ChannelId      int
	RetryCount     int
	EnrichedAt     int64
	FailureReason  string
}

func CreateLogInputPayloadIngress(payload *LogInputPayload) error {
	if payload == nil {
		return nil
	}

	result := LOG_DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "request_id"}},
		DoNothing: true,
	}).Create(payload)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected != 0 {
		return nil
	}

	return mergeLogInputPayloadIngress(payload)
}

func EnrichLogInputPayload(requestID string, enrichment LogInputPayloadEnrichment) error {
	if requestID == "" {
		return nil
	}

	updates := make(map[string]any)
	if enrichment.FinalModelName != "" {
		updates["final_model_name"] = enrichment.FinalModelName
	}
	if enrichment.ChannelId != 0 {
		updates["channel_id"] = enrichment.ChannelId
	}
	if enrichment.RetryCount > 0 {
		updates["retry_count"] = enrichment.RetryCount
	}
	if enrichment.EnrichedAt != 0 {
		updates["enriched_at"] = enrichment.EnrichedAt
	}
	if enrichment.FailureReason != "" {
		updates["failure_reason"] = enrichment.FailureReason
	}
	if len(updates) == 0 {
		return nil
	}

	return LOG_DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "request_id"}},
		DoUpdates: clause.Assignments(updates),
	}).Create(&LogInputPayload{
		RequestId:      requestID,
		FinalModelName: enrichment.FinalModelName,
		ChannelId:      enrichment.ChannelId,
		RetryCount:     enrichment.RetryCount,
		EnrichedAt:     enrichment.EnrichedAt,
		FailureReason:  enrichment.FailureReason,
	}).Error
}

func GetLogInputPayloadByRequestID(requestID string) (*LogInputPayload, error) {
	if requestID == "" {
		return nil, gorm.ErrRecordNotFound
	}

	var payload LogInputPayload
	if err := LOG_DB.Where("request_id = ?", requestID).First(&payload).Error; err != nil {
		return nil, err
	}
	return &payload, nil
}

func DeleteExpiredLogInputPayloads(ctx context.Context, targetTimestamp int64, limit int) (int64, error) {
	if limit <= 0 {
		return 0, nil
	}

	db := LOG_DB
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		db = db.WithContext(ctx)
	}

	var ids []int
	if err := db.Model(&LogInputPayload{}).
		Where("expires_at <= ?", targetTimestamp).
		Order("id ASC").
		Limit(limit).
		Pluck("id", &ids).Error; err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}

	result := db.Where("id IN ?", ids).Delete(&LogInputPayload{})
	return result.RowsAffected, result.Error
}

func (payload *LogInputPayload) DecodePayloadBytes() ([]byte, error) {
	if payload == nil || len(payload.PayloadBytes) == 0 {
		return nil, nil
	}

	switch payload.PayloadEncoding {
	case "", LogInputPayloadEncodingNone:
		decoded := make([]byte, len(payload.PayloadBytes))
		copy(decoded, payload.PayloadBytes)
		return decoded, nil
	case LogInputPayloadEncodingGzip:
		reader, err := gzip.NewReader(bytes.NewReader(payload.PayloadBytes))
		if err != nil {
			return payload.PayloadBytes, nil
		}
		defer reader.Close()

		decoded, err := io.ReadAll(reader)
		if err != nil {
			return payload.PayloadBytes, nil
		}
		return decoded, nil
	default:
		decoded := make([]byte, len(payload.PayloadBytes))
		copy(decoded, payload.PayloadBytes)
		return decoded, nil
	}
}

func mergeLogInputPayloadIngress(payload *LogInputPayload) error {
	return LOG_DB.Transaction(func(tx *gorm.DB) error {
		var existing LogInputPayload
		if err := tx.Where("request_id = ?", payload.RequestId).First(&existing).Error; err != nil {
			return err
		}

		updates := make(map[string]any)
		if existing.CreatedAt == 0 && payload.CreatedAt != 0 {
			updates["created_at"] = payload.CreatedAt
		}
		if existing.ExpiresAt == 0 && payload.ExpiresAt != 0 {
			updates["expires_at"] = payload.ExpiresAt
		}
		if existing.CaptureStatus == "" && payload.CaptureStatus != "" {
			updates["capture_status"] = payload.CaptureStatus
		}
		if existing.UserId == 0 && payload.UserId != 0 {
			updates["user_id"] = payload.UserId
		}
		if existing.TokenId == 0 && payload.TokenId != 0 {
			updates["token_id"] = payload.TokenId
		}
		if existing.RequestedModelName == "" && payload.RequestedModelName != "" {
			updates["requested_model_name"] = payload.RequestedModelName
		}
		if existing.RequestPath == "" && payload.RequestPath != "" {
			updates["request_path"] = payload.RequestPath
		}
		if existing.PayloadEncoding == "" && payload.PayloadEncoding != "" {
			updates["payload_encoding"] = payload.PayloadEncoding
		}
		if existing.PayloadSize == 0 && payload.PayloadSize != 0 {
			updates["payload_size"] = payload.PayloadSize
		}
		if existing.PayloadSHA256 == "" && payload.PayloadSHA256 != "" {
			updates["payload_sha256"] = payload.PayloadSHA256
		}
		if len(existing.PayloadBytes) == 0 && len(payload.PayloadBytes) != 0 {
			updates["payload_bytes"] = payload.PayloadBytes
		}
		if existing.FailureReason == "" && payload.FailureReason != "" {
			updates["failure_reason"] = payload.FailureReason
		}
		if len(updates) == 0 {
			return nil
		}

		return tx.Model(&LogInputPayload{}).
			Where("request_id = ?", payload.RequestId).
			Updates(updates).Error
	})
}
