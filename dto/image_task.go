package dto

type ImageTaskQueryError struct {
	Message string `json:"message"`
	Code    string `json:"code,omitempty"`
}

type ImageTaskQueryResponse struct {
	TaskID   string               `json:"task_id"`
	Status   string               `json:"status"`
	Progress string               `json:"progress,omitempty"`
	Data     any                  `json:"data"`
	Error    *ImageTaskQueryError `json:"error"`
}
