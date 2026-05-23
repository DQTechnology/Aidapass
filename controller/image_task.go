package controller

import (
	"errors"
	"net/http"

	"github.com/QuantumNous/new-api/service"
	"github.com/gin-gonic/gin"
)

func imageTaskError(c *gin.Context, status int, errType, message string) {
	c.JSON(status, gin.H{
		"error": gin.H{
			"message": message,
			"type":    errType,
		},
	})
}

func GetImageTaskStatus(c *gin.Context) {
	taskID := c.Param("task_id")
	if taskID == "" {
		imageTaskError(c, http.StatusBadRequest, "invalid_request_error", "task_id is required")
		return
	}

	userID := c.GetInt("id")
	result, err := service.QueryImageTaskStatus(userID, taskID)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrImageTaskNotFound):
			imageTaskError(c, http.StatusNotFound, "invalid_request_error", "Task not found")
		default:
			imageTaskError(c, http.StatusBadGateway, "server_error", "Failed to query image task")
		}
		return
	}

	c.JSON(http.StatusOK, result)
}
