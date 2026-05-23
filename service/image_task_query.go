package service

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/dto"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"gorm.io/gorm"
)

var ErrImageTaskNotFound = errors.New("image task not found")

func QueryImageTaskStatus(userId int, taskId string) (*dto.ImageTaskQueryResponse, error) {
	imageTask, err := model.GetImageTaskByTaskID(userId, taskId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrImageTaskNotFound
		}
		return nil, err
	}

	channelModel, err := model.GetChannelById(imageTask.ChannelId, true)
	if err != nil {
		return nil, fmt.Errorf("get channel failed: %w", err)
	}

	responseBody, err := fetchUpstreamImageTask(channelModel, imageTask.TaskID)
	if err != nil {
		return nil, err
	}

	result, update, err := normalizeUpstreamImageTaskResponse(imageTask.TaskID, responseBody)
	if err != nil {
		return nil, err
	}

	if update.Status != "" || update.Progress != "" || update.FailReason != "" || update.ResponseBody != nil {
		_ = model.UpdateImageTaskStatus(userId, taskId, update)
	}

	return result, nil
}

func fetchUpstreamImageTask(channelModel *model.Channel, taskId string) ([]byte, error) {
	if channelModel == nil {
		return nil, errors.New("channel is nil")
	}

	baseURL := strings.TrimRight(channelModel.GetBaseURL(), "/")
	if baseURL == "" {
		return nil, errors.New("channel base url is empty")
	}

	req, err := http.NewRequest(http.MethodGet, baseURL+"/api/v1/tasks/"+taskId, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+channelModel.Key)

	client, err := GetHttpClientWithProxy(channelModel.GetSetting().Proxy)
	if err != nil {
		return nil, err
	}
	if client == nil {
		InitHttpClient()
		client = GetHttpClient()
		if client == nil {
			client = http.DefaultClient
		}
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer CloseResponseBodyGracefully(resp)

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("upstream image task query failed: status=%d body=%s", resp.StatusCode, string(body))
	}
	return body, nil
}

func normalizeUpstreamImageTaskResponse(taskId string, responseBody []byte) (*dto.ImageTaskQueryResponse, model.ImageTaskUpdate, error) {
	update := model.ImageTaskUpdate{ResponseBody: responseBody}

	var payload map[string]any
	if err := common.Unmarshal(responseBody, &payload); err != nil {
		return nil, update, err
	}

	status, progress, resultData, errInfo := extractImageTaskQueryState(taskId, payload)
	if status == "" {
		status = string(model.ImageTaskStatusProcessing)
	}

	resp := &dto.ImageTaskQueryResponse{
		TaskID:   taskId,
		Status:   status,
		Progress: progress,
		Data:     resultData,
		Error:    errInfo,
	}

	update.Status = model.ImageTaskStatus(status)
	update.Progress = progress
	if errInfo != nil {
		update.FailReason = errInfo.Message
	}

	return resp, update, nil
}

func extractImageTaskQueryState(taskId string, payload map[string]any) (status string, progress string, resultData any, errInfo *dto.ImageTaskQueryError) {
	if payload == nil {
		return "", "", nil, nil
	}

	if rawError, ok := payload["error"]; ok && rawError != nil {
		errInfo = &dto.ImageTaskQueryError{Message: common.Interface2String(rawError)}
		status = string(model.ImageTaskStatusFailed)
		return
	}

	data, hasData := payload["data"]
	if !hasData {
		return string(model.ImageTaskStatusProcessing), "", nil, nil
	}

	var state map[string]any
	switch typed := data.(type) {
	case []any:
		if len(typed) == 0 {
			return string(model.ImageTaskStatusProcessing), "", nil, nil
		}
		first, ok := typed[0].(map[string]any)
		if !ok {
			return string(model.ImageTaskStatusProcessing), "", nil, nil
		}
		state = first
	case map[string]any:
		state = typed
	default:
		return string(model.ImageTaskStatusProcessing), "", nil, nil
	}

	rawStatus := common.Interface2String(state["status"])
	progress = common.Interface2String(state["progress"])
	if rawStatus == "" {
		if _, ok := payload["created"]; ok {
			status = string(model.ImageTaskStatusSucceeded)
			resultData = payload
		} else if hasImageTaskContentEntry(state) {
			status = string(model.ImageTaskStatusSucceeded)
			resultData = data
		}
	}
	if status == "" {
		status = string(normalizeAsyncImageTaskStatus(rawStatus))
	}

	if status == string(model.ImageTaskStatusSucceeded) {
		if resultData == nil {
			if result, ok := state["result"]; ok && result != nil {
				resultData = result
			} else {
				resultData = data
			}
		}
		resultData = rewriteImageTaskResultURLs(taskId, resultData)
	}

	if status == string(model.ImageTaskStatusFailed) {
		message := common.Interface2String(state["message"])
		if message == "" {
			message = common.Interface2String(state["reason"])
		}
		if message == "" {
			message = "image task failed"
		}
		errInfo = &dto.ImageTaskQueryError{
			Message: message,
			Code:    common.Interface2String(state["code"]),
		}
	}

	return
}

func rewriteImageTaskResultURLs(taskId string, resultData any) any {
	switch typed := resultData.(type) {
	case []any:
		return rewriteImageTaskItemsURLs(taskId, typed)
	case map[string]any:
		if hasImageTaskContentEntry(typed) {
			return rewriteImageTaskItemURL(taskId, typed, 0)
		}
		if result, ok := typed["result"]; ok && result != nil {
			typed["result"] = rewriteImageTaskResultURLs(taskId, result)
		}
		if data, ok := typed["data"]; ok && data != nil {
			typed["data"] = rewriteImageTaskResultURLs(taskId, data)
		}
		return typed
	default:
		return resultData
	}
}

func rewriteImageTaskItemsURLs(taskId string, items []any) []any {
	for i, item := range items {
		itemMap, ok := item.(map[string]any)
		if !ok {
			continue
		}
		items[i] = rewriteImageTaskItemURL(taskId, itemMap, i)
	}
	return items
}

func rewriteImageTaskItemURL(taskId string, itemMap map[string]any, index int) map[string]any {
	if !hasImageTaskContentEntry(itemMap) {
		return itemMap
	}
	itemMap["url"] = buildImageTaskContentURL(taskId, index)
	delete(itemMap, "b64_json")
	return itemMap
}

func hasImageTaskContentEntry(itemMap map[string]any) bool {
	if itemMap == nil {
		return false
	}
	if strings.TrimSpace(common.Interface2String(itemMap["url"])) != "" {
		return true
	}
	if strings.TrimSpace(common.Interface2String(itemMap["b64_json"])) != "" {
		return true
	}
	return false
}

func buildImageTaskContentURL(taskId string, index int) string {
	return fmt.Sprintf("%s/v1/images/tasks/%s/content/%d", system_setting.ServerAddress, taskId, index)
}

func ExtractImageTaskContentURL(imageTask *model.ImageTask, index int) (string, error) {
	if imageTask == nil {
		return "", errors.New("image task is nil")
	}
	if imageTask.Status != model.ImageTaskStatusSucceeded {
		return "", errors.New("image task is not completed")
	}
	if index < 0 {
		return "", errors.New("index must be non-negative")
	}

	var payload map[string]any
	if err := common.Unmarshal(imageTask.ResponseBody, &payload); err != nil {
		return "", err
	}

	candidates := collectImageTaskContentCandidates(payload)
	if index >= len(candidates) {
		return "", fmt.Errorf("image content index out of range: %d", index)
	}

	itemMap := candidates[index]
	url := common.Interface2String(itemMap["url"])
	if strings.TrimSpace(url) != "" {
		return url, nil
	}

	b64JSON := common.Interface2String(itemMap["b64_json"])
	if strings.TrimSpace(b64JSON) != "" {
		return buildImageTaskDataURL(b64JSON), nil
	}
	return "", errors.New("image content source is empty")
}

func collectImageTaskContentCandidates(payload map[string]any) []map[string]any {
	var candidates []map[string]any
	appendItem := func(item any) {
		itemMap, ok := item.(map[string]any)
		if !ok || !hasImageTaskContentEntry(itemMap) {
			return
		}
		candidates = append(candidates, itemMap)
	}
	appendItems := func(items []any) {
		for _, item := range items {
			appendItem(item)
		}
	}

	if data, ok := payload["data"].(map[string]any); ok {
		if result, ok := data["result"].(map[string]any); ok {
			if items, ok := result["data"].([]any); ok {
				appendItems(items)
			} else {
				appendItem(result)
			}
		}
	}
	if data, ok := payload["data"]; ok {
		switch typed := data.(type) {
		case []any:
			appendItems(typed)
		case map[string]any:
			appendItem(typed)
			switch nested := typed["data"].(type) {
			case []any:
				appendItems(nested)
			case map[string]any:
				appendItem(nested)
			}
		}
	}
	if len(candidates) == 0 {
		appendItem(payload)
	}
	return candidates
}

func buildImageTaskDataURL(b64JSON string) string {
	trimmed := strings.TrimSpace(b64JSON)
	if strings.HasPrefix(strings.ToLower(trimmed), "data:") {
		return trimmed
	}
	return "data:image/png;base64," + trimmed
}

func ParseImageTaskContentIndex(raw string) (int, error) {
	index, err := strconv.Atoi(strings.TrimSpace(raw))
	if err != nil {
		return 0, fmt.Errorf("invalid image content index: %w", err)
	}
	if index < 0 {
		return 0, errors.New("image content index must be non-negative")
	}
	return index, nil
}
