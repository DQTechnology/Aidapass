package service

import (
	"fmt"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/model"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
)

func MaybeRecordAsyncImageTask(info *relaycommon.RelayInfo, responseBody []byte) (bool, error) {
	if info == nil || len(responseBody) == 0 {
		return false, nil
	}
	if info.ChannelMeta == nil {
		return false, fmt.Errorf("channel metadata is required")
	}

	taskID, status, ok := extractAsyncImageTaskMeta(responseBody)
	if !ok {
		return false, nil
	}

	var requestBody []byte
	if info.Request != nil {
		if b, err := common.Marshal(info.Request); err == nil {
			requestBody = b
		}
	}

	imageTask := &model.ImageTask{
		TaskID:       taskID,
		UserId:       info.UserId,
		ChannelId:    info.ChannelMeta.ChannelId,
		ChannelType:  info.ChannelMeta.ChannelType,
		Platform:     strings.ToLower(constant.GetChannelTypeName(info.ChannelMeta.ChannelType)),
		Model:        info.OriginModelName,
		Status:       normalizeAsyncImageTaskStatus(status),
		RequestBody:  requestBody,
		ResponseBody: responseBody,
	}
	if imageTask.Progress == "" && imageTask.Status == model.ImageTaskStatusSubmitted {
		imageTask.Progress = "0%"
	}

	if err := model.UpsertImageTask(imageTask); err != nil {
		return false, err
	}
	return true, nil
}

func extractAsyncImageTaskMeta(responseBody []byte) (taskID string, status string, ok bool) {
	var payload map[string]any
	if err := common.Unmarshal(responseBody, &payload); err != nil {
		return "", "", false
	}

	data, exists := payload["data"]
	if !exists {
		return "", "", false
	}

	switch typed := data.(type) {
	case []any:
		if len(typed) == 0 {
			return "", "", false
		}
		item, ok := typed[0].(map[string]any)
		if !ok {
			return "", "", false
		}
		taskID, _ = item["task_id"].(string)
		status, _ = item["status"].(string)
	case map[string]any:
		taskID, _ = typed["task_id"].(string)
		status, _ = typed["status"].(string)
	default:
		return "", "", false
	}

	if strings.TrimSpace(taskID) == "" {
		return "", "", false
	}
	return taskID, status, true
}

func normalizeAsyncImageTaskStatus(status string) model.ImageTaskStatus {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "submitted", "queued", "pending":
		return model.ImageTaskStatusSubmitted
	case "processing", "running", "in_progress":
		return model.ImageTaskStatusProcessing
	case "succeeded", "success", "completed":
		return model.ImageTaskStatusSucceeded
	case "failed", "error", "cancelled", "canceled":
		return model.ImageTaskStatusFailed
	default:
		return model.ImageTaskStatusSubmitted
	}
}
