package service

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	relayconstant "github.com/QuantumNous/new-api/relay/constant"
	"github.com/QuantumNous/new-api/types"

	"github.com/bytedance/gopkg/util/gopool"
	"github.com/gin-gonic/gin"
)

const (
	logInputRetentionDays           = 180
	logInputWriterTickCleanup       = 1 * time.Hour
	logInputCleanupBatchSize        = 500
	defaultLogInputMaxBytes   int64 = 1 << 20
)

type LogInputCaptureMeta struct {
	RequestID          string
	UserID             int
	TokenID            int
	RequestedModelName string
	RequestPath        string
}

var (
	logInputWriterOnce    sync.Once
	logInputCleanupOnce   sync.Once
	logInputWriterQueue   chan *model.LogInputPayload
	logInputCleanupActive atomic.Bool
)

func StartLogInputAsyncWriter() {
	logInputWriterOnce.Do(func() {
		workers := common.GetEnvOrDefault("RAW_INPUT_LOG_WORKERS", 2)
		if workers <= 0 {
			workers = 1
		}
		queueSize := common.GetEnvOrDefault("RAW_INPUT_LOG_QUEUE_SIZE", 2048)
		if queueSize <= 0 {
			queueSize = 256
		}
		logInputWriterQueue = make(chan *model.LogInputPayload, queueSize)

		for i := 0; i < workers; i++ {
			gopool.Go(func() {
				for payload := range logInputWriterQueue {
					if payload == nil {
						continue
					}
					if err := model.CreateLogInputPayloadIngress(payload); err != nil {
						common.SysError(fmt.Sprintf(
							"log input retention insert failed: request_id=%s status=%s size=%d error=%v",
							payload.RequestId,
							payload.CaptureStatus,
							payload.PayloadSize,
							err,
						))
					}
				}
			})
		}

		common.SysLog(fmt.Sprintf(
			"log input retention async writer started: workers=%d queue_size=%d max_bytes=%d",
			workers,
			queueSize,
			maxLogInputCaptureBytes(),
		))
	})
}

func StartLogInputPayloadCleanupTask() {
	logInputCleanupOnce.Do(func() {
		if !common.IsMasterNode {
			return
		}

		gopool.Go(func() {
			ticker := time.NewTicker(logInputWriterTickCleanup)
			defer ticker.Stop()

			runLogInputPayloadCleanupOnce()
			for range ticker.C {
				runLogInputPayloadCleanupOnce()
			}
		})
	})
}

func runLogInputPayloadCleanupOnce() {
	if !logInputCleanupActive.CompareAndSwap(false, true) {
		return
	}
	defer logInputCleanupActive.Store(false)

	deleted, err := model.DeleteExpiredLogInputPayloads(
		nil,
		time.Now().Unix(),
		logInputCleanupBatchSize,
	)
	if err != nil {
		common.SysError(fmt.Sprintf("log input retention cleanup failed: %v", err))
		return
	}
	if deleted > 0 {
		common.SysLog(fmt.Sprintf("log input retention cleanup deleted=%d", deleted))
	}
}

func ShouldCaptureLogInput(info *relaycommon.RelayInfo) bool {
	if info == nil {
		return false
	}

	switch info.RelayFormat {
	case types.RelayFormatOpenAI:
		switch info.RelayMode {
		case relayconstant.RelayModeChatCompletions,
			relayconstant.RelayModeCompletions,
			relayconstant.RelayModeEmbeddings,
			relayconstant.RelayModeModerations,
			relayconstant.RelayModeEdits:
			return true
		default:
			return false
		}
	case types.RelayFormatEmbedding:
		return true
	case types.RelayFormatOpenAIResponses, types.RelayFormatOpenAIResponsesCompaction:
		return true
	case types.RelayFormatClaude:
		return true
	case types.RelayFormatGemini:
		path := normalizeLogInputRequestPath(info.RequestURLPath)
		return !strings.Contains(path, "embedContent") && !strings.Contains(path, "batchEmbedContents")
	case types.RelayFormatRerank:
		return true
	default:
		return false
	}
}

func TryCaptureLogInput(c *gin.Context, relayInfo *relaycommon.RelayInfo) {
	if c == nil || relayInfo == nil || !ShouldCaptureLogInput(relayInfo) {
		return
	}

	StartLogInputAsyncWriter()

	storage, err := common.GetBodyStorage(c)
	if err != nil {
		common.SysError(fmt.Sprintf(
			"log input retention body access failed: request_id=%s path=%s error=%v",
			relayInfo.RequestId,
			normalizeLogInputRequestPath(relayInfo.RequestURLPath),
			err,
		))
		return
	}

	payload, err := BuildLogInputPayloadIngress(LogInputCaptureMeta{
		RequestID:          relayInfo.RequestId,
		UserID:             relayInfo.UserId,
		TokenID:            relayInfo.TokenId,
		RequestedModelName: relayInfo.OriginModelName,
		RequestPath:        normalizeLogInputRequestPath(relayInfo.RequestURLPath),
	}, storage, maxLogInputCaptureBytes(), time.Now())
	if err != nil {
		common.SysError(fmt.Sprintf(
			"log input retention build failed: request_id=%s path=%s size=%d error=%v",
			relayInfo.RequestId,
			normalizeLogInputRequestPath(relayInfo.RequestURLPath),
			storage.Size(),
			err,
		))
		return
	}
	if payload == nil {
		return
	}

	if !enqueueLogInputPayload(payload) {
		reason := payload.FailureReason
		if reason == "" {
			reason = "queue is full"
		}
		common.SysError(fmt.Sprintf(
			"log input retention dropped: request_id=%s status=%s reason=%s size=%d",
			payload.RequestId,
			model.LogInputPayloadStatusEnqueueDropped,
			reason,
			payload.PayloadSize,
		))
	}
}

func TryEnrichLogInput(relayInfo *relaycommon.RelayInfo) {
	if relayInfo == nil || !ShouldCaptureLogInput(relayInfo) || relayInfo.RequestId == "" {
		return
	}

	finalModelName := ""
	channelID := 0
	if relayInfo.ChannelMeta != nil {
		finalModelName = relayInfo.ChannelMeta.UpstreamModelName
		channelID = relayInfo.ChannelMeta.ChannelId
	}
	if finalModelName == "" {
		finalModelName = relayInfo.OriginModelName
	}

	failureReason := ""
	if relayInfo.LastError != nil {
		failureReason = relayInfo.LastError.MaskSensitiveErrorWithStatusCode()
	}

	enrichment := model.LogInputPayloadEnrichment{
		FinalModelName: finalModelName,
		ChannelId:      channelID,
		RetryCount:     relayInfo.RetryIndex,
		EnrichedAt:     time.Now().Unix(),
		FailureReason:  failureReason,
	}

	gopool.Go(func() {
		if err := model.EnrichLogInputPayload(relayInfo.RequestId, enrichment); err != nil {
			common.SysError(fmt.Sprintf(
				"log input retention enrich failed: request_id=%s error=%v",
				relayInfo.RequestId,
				err,
			))
		}
	})
}

func BuildLogInputPayloadIngress(meta LogInputCaptureMeta, body common.BodyStorage, maxBytes int64, now time.Time) (*model.LogInputPayload, error) {
	if meta.RequestID == "" || body == nil {
		return nil, nil
	}

	if maxBytes <= 0 {
		maxBytes = defaultLogInputMaxBytes
	}

	payload := &model.LogInputPayload{
		RequestId:          meta.RequestID,
		CreatedAt:          now.Unix(),
		ExpiresAt:          now.Add(logInputRetentionDays * 24 * time.Hour).Unix(),
		CaptureStatus:      model.LogInputPayloadStatusCaptured,
		UserId:             meta.UserID,
		TokenId:            meta.TokenID,
		RequestedModelName: meta.RequestedModelName,
		RequestPath:        normalizeLogInputRequestPath(meta.RequestPath),
		PayloadEncoding:    model.LogInputPayloadEncodingGzip,
		PayloadSize:        body.Size(),
	}

	if body.Size() > maxBytes {
		payload.CaptureStatus = model.LogInputPayloadStatusSkippedTooLarge
		payload.PayloadEncoding = model.LogInputPayloadEncodingNone
		payload.FailureReason = fmt.Sprintf("payload exceeds guardrail: size=%d max=%d disk=%t", body.Size(), maxBytes, body.IsDisk())
		return payload, nil
	}

	rawPayload, err := body.Bytes()
	if err != nil {
		payload.CaptureStatus = model.LogInputPayloadStatusSkippedReadFail
		payload.PayloadEncoding = model.LogInputPayloadEncodingNone
		payload.FailureReason = fmt.Sprintf("read body storage failed: %v", err)
		return payload, nil
	}

	compressedPayload, err := gzipLogInputPayload(rawPayload)
	if err != nil {
		return nil, err
	}

	shaSum := sha256.Sum256(rawPayload)
	payload.PayloadBytes = compressedPayload
	payload.PayloadSHA256 = hex.EncodeToString(shaSum[:])
	return payload, nil
}

func maxLogInputCaptureBytes() int64 {
	return int64(common.GetEnvOrDefault("RAW_INPUT_LOG_MAX_BYTES", int(defaultLogInputMaxBytes)))
}

func normalizeLogInputRequestPath(path string) string {
	if idx := strings.Index(path, "?"); idx >= 0 {
		return path[:idx]
	}
	return path
}

func enqueueLogInputPayload(payload *model.LogInputPayload) bool {
	if payload == nil {
		return true
	}
	if logInputWriterQueue == nil {
		return false
	}

	select {
	case logInputWriterQueue <- payload:
		return true
	default:
		return false
	}
}

func gzipLogInputPayload(payload []byte) ([]byte, error) {
	var buffer bytes.Buffer

	writer, err := gzip.NewWriterLevel(&buffer, gzip.BestSpeed)
	if err != nil {
		return nil, err
	}
	if _, err = writer.Write(payload); err != nil {
		_ = writer.Close()
		return nil, err
	}
	if err = writer.Close(); err != nil {
		return nil, err
	}
	compressed := make([]byte, buffer.Len())
	copy(compressed, buffer.Bytes())
	return compressed, nil
}
