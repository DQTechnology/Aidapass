package model

import (
	"encoding/json"
	"errors"
	"time"

	"gorm.io/gorm/clause"
)

type ImageTaskStatus string

const (
	ImageTaskStatusSubmitted  ImageTaskStatus = "submitted"
	ImageTaskStatusProcessing ImageTaskStatus = "processing"
	ImageTaskStatusSucceeded  ImageTaskStatus = "succeeded"
	ImageTaskStatusFailed     ImageTaskStatus = "failed"
)

type ImageTask struct {
	ID           int64           `json:"id" gorm:"primary_key;AUTO_INCREMENT"`
	CreatedAt    int64           `json:"created_at" gorm:"index"`
	UpdatedAt    int64           `json:"updated_at"`
	TaskID       string          `json:"task_id" gorm:"type:varchar(191);uniqueIndex:idx_image_tasks_user_task"`
	UserId       int             `json:"user_id" gorm:"uniqueIndex:idx_image_tasks_user_task;index"`
	ChannelId    int             `json:"channel_id" gorm:"index"`
	ChannelType  int             `json:"channel_type" gorm:"index"`
	Platform     string          `json:"platform" gorm:"type:varchar(30);index"`
	Model        string          `json:"model" gorm:"type:varchar(191);index"`
	Status       ImageTaskStatus `json:"status" gorm:"type:varchar(20);index"`
	Progress     string          `json:"progress" gorm:"type:varchar(20)"`
	FailReason   string          `json:"fail_reason"`
	RequestBody  json.RawMessage `json:"request_body" gorm:"type:json"`
	ResponseBody json.RawMessage `json:"response_body" gorm:"type:json"`
}

type ImageTaskUpdate struct {
	Status       ImageTaskStatus
	Progress     string
	FailReason   string
	ResponseBody json.RawMessage
}

func CreateImageTask(task *ImageTask) error {
	if task == nil {
		return errors.New("image task is nil")
	}
	now := time.Now().Unix()
	if task.CreatedAt == 0 {
		task.CreatedAt = now
	}
	task.UpdatedAt = now
	return DB.Create(task).Error
}

func UpsertImageTask(task *ImageTask) error {
	if task == nil {
		return errors.New("image task is nil")
	}
	now := time.Now().Unix()
	if task.CreatedAt == 0 {
		task.CreatedAt = now
	}
	task.UpdatedAt = now
	return DB.Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "task_id"},
			{Name: "user_id"},
		},
		DoUpdates: clause.Assignments(map[string]any{
			"updated_at":    task.UpdatedAt,
			"channel_id":    task.ChannelId,
			"channel_type":  task.ChannelType,
			"platform":      task.Platform,
			"model":         task.Model,
			"status":        task.Status,
			"progress":      task.Progress,
			"fail_reason":   task.FailReason,
			"request_body":  task.RequestBody,
			"response_body": task.ResponseBody,
		}),
	}).Create(task).Error
}

func GetImageTaskByTaskID(userId int, taskId string) (*ImageTask, error) {
	var task ImageTask
	err := DB.Where("user_id = ? AND task_id = ?", userId, taskId).First(&task).Error
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func UpdateImageTaskStatus(userId int, taskId string, update ImageTaskUpdate) error {
	updates := map[string]any{
		"updated_at": time.Now().Unix(),
	}
	if update.Status != "" {
		updates["status"] = update.Status
	}
	if update.Progress != "" {
		updates["progress"] = update.Progress
	}
	updates["fail_reason"] = update.FailReason
	if update.ResponseBody != nil {
		updates["response_body"] = update.ResponseBody
	}
	return DB.Model(&ImageTask{}).Where("user_id = ? AND task_id = ?", userId, taskId).Updates(updates).Error
}
