package controller

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
)

func GetImageTaskContent(c *gin.Context) {
	taskID := c.Param("task_id")
	if taskID == "" {
		imageTaskError(c, http.StatusBadRequest, "invalid_request_error", "task_id is required")
		return
	}

	index, err := service.ParseImageTaskContentIndex(c.Param("index"))
	if err != nil {
		imageTaskError(c, http.StatusBadRequest, "invalid_request_error", "invalid image index")
		return
	}

	userID := c.GetInt("id")
	imageTask, err := model.GetImageTaskByTaskID(userID, taskID)
	if err != nil || imageTask == nil {
		imageTaskError(c, http.StatusNotFound, "invalid_request_error", "Task not found")
		return
	}

	contentURL, err := service.ExtractImageTaskContentURL(imageTask, index)
	if err != nil {
		imageTaskError(c, http.StatusBadGateway, "server_error", "Failed to resolve image content")
		return
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(contentURL)), "data:") {
		if err := writeImageTaskDataURLContent(c, contentURL); err != nil {
			imageTaskError(c, http.StatusBadGateway, "server_error", "Failed to resolve image content")
		}
		return
	}

	channelModel, err := model.GetChannelById(imageTask.ChannelId, true)
	if err != nil {
		imageTaskError(c, http.StatusInternalServerError, "server_error", "Failed to retrieve channel information")
		return
	}

	fetchSetting := system_setting.GetFetchSetting()
	if err := common.ValidateURLWithFetchSetting(contentURL, fetchSetting.EnableSSRFProtection, fetchSetting.AllowPrivateIp, fetchSetting.DomainFilterMode, fetchSetting.IpFilterMode, fetchSetting.DomainList, fetchSetting.IpList, fetchSetting.AllowedPorts, fetchSetting.ApplyIPFilterForDomain); err != nil {
		imageTaskError(c, http.StatusForbidden, "server_error", fmt.Sprintf("request blocked: %v", err))
		return
	}

	client, err := service.GetHttpClientWithProxy(channelModel.GetSetting().Proxy)
	if err != nil {
		imageTaskError(c, http.StatusInternalServerError, "server_error", "Failed to create proxy client")
		return
	}
	if client == nil {
		service.InitHttpClient()
		client = service.GetHttpClient()
		if client == nil {
			client = http.DefaultClient
		}
	}

	ctx, cancel := context.WithTimeout(c.Request.Context(), 60*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "", nil)
	if err != nil {
		imageTaskError(c, http.StatusInternalServerError, "server_error", "Failed to create proxy request")
		return
	}
	req.URL, err = url.Parse(contentURL)
	if err != nil {
		imageTaskError(c, http.StatusInternalServerError, "server_error", "Failed to create proxy request")
		return
	}

	resp, err := client.Do(req)
	if err != nil {
		imageTaskError(c, http.StatusBadGateway, "server_error", "Failed to fetch image content")
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		imageTaskError(c, http.StatusBadGateway, "server_error", fmt.Sprintf("Upstream service returned status %d", resp.StatusCode))
		return
	}

	copyAllowedHeaders(resp, c)
	c.Writer.Header().Set("Cache-Control", "no-store")
	c.Writer.WriteHeader(resp.StatusCode)
	if _, err = io.Copy(c.Writer, resp.Body); err != nil {
		return
	}
}

func writeImageTaskDataURLContent(c *gin.Context, dataURL string) error {
	header, encoded, ok := strings.Cut(strings.TrimSpace(dataURL), ";base64,")
	if !ok || !strings.HasPrefix(strings.ToLower(header), "data:") {
		return fmt.Errorf("invalid data url")
	}
	mimeType := strings.TrimPrefix(header, "data:")
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(encoded))
	if err != nil {
		return err
	}
	c.Writer.Header().Set("Content-Type", mimeType)
	c.Writer.Header().Set("Cache-Control", "no-store")
	c.Writer.WriteHeader(http.StatusOK)
	_, err = c.Writer.Write(decoded)
	return err
}

func copyAllowedHeaders(resp *http.Response, c *gin.Context) {
	if resp == nil || c == nil || c.Writer == nil {
		return
	}
	allowed := map[string]bool{
		"Content-Type":   true,
		"Content-Length": true,
		"ETag":           true,
		"Last-Modified":  true,
	}
	for key, values := range resp.Header {
		if !allowed[key] {
			continue
		}
		for _, value := range values {
			c.Writer.Header().Add(key, value)
		}
	}
}
