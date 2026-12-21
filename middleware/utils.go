package middleware

import (
	"bytes"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/songquanpeng/one-api/common"
	"github.com/songquanpeng/one-api/common/helper"
	"github.com/songquanpeng/one-api/common/logger"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/songquanpeng/one-api/common/ctxkey"
	"github.com/songquanpeng/one-api/model"
)

func abortWithMessage(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, gin.H{
		"error": gin.H{
			"message": helper.MessageWithRequestId(message, c.GetString(helper.RequestIdKey)),
			"type":    "one_api_error",
		},
	})
	c.Abort()
	logger.Error(c.Request.Context(), message)
}

func getRequestModel(c *gin.Context) (string, error) {
	if c.Request.Method == http.MethodGet && c.Param("video_id") != "" {
		task, err := model.GetVideoTask(c.Param("video_id"), c.GetInt(ctxkey.Id), false)
		if err != nil {
			return "", fmt.Errorf("视频任务不存在或无权访问")
		}
		provider := "openai"
		if strings.HasPrefix(c.Request.URL.Path, "/v1/tasks/") {
			provider = "teleai"
		}
		if task.Provider != provider || task.UpstreamId == "" {
			return "", fmt.Errorf("无效的视频任务")
		}
		c.Set(ctxkey.VideoTask, task)
		c.Set(ctxkey.SpecificChannelId, strconv.Itoa(task.ChannelId))
		return task.Model, nil
	}
	var modelRequest ModelRequest
	err := common.UnmarshalBodyReusable(c, &modelRequest)
	if err != nil {
		return "", fmt.Errorf("common.UnmarshalBodyReusable failed: %w", err)
	}
	// Image edit requests are multipart/form-data. Some clients are not
	// handled consistently by Gin's generic form binder, so read model from
	// the parsed multipart form as a fallback and restore the cached body.
	if modelRequest.Model == "" && strings.HasPrefix(c.GetHeader("Content-Type"), "multipart/form-data") {
		if err := c.Request.ParseMultipartForm(32 << 20); err == nil {
			modelRequest.Model = c.Request.FormValue("model")
		}
		if body, bodyErr := common.GetRequestBody(c); bodyErr == nil {
			c.Request.Body = io.NopCloser(bytes.NewReader(body))
		}
	}
	if strings.HasPrefix(c.Request.URL.Path, "/v1/moderations") {
		if modelRequest.Model == "" {
			modelRequest.Model = "text-moderation-stable"
		}
	}
	if strings.HasSuffix(c.Request.URL.Path, "embeddings") {
		if modelRequest.Model == "" {
			modelRequest.Model = c.Param("model")
		}
	}
	if strings.HasPrefix(c.Request.URL.Path, "/v1/images/generations") {
		if modelRequest.Model == "" {
			modelRequest.Model = "dall-e-2"
		}
	}
	if strings.HasPrefix(c.Request.URL.Path, "/v1/images/edits") {
		if modelRequest.Model == "" {
			modelRequest.Model = "dall-e-2"
		}
	}
	if c.Request.URL.Path == "/v1/videos" && modelRequest.Model == "" {
		modelRequest.Model = "sora-2"
	}
	if strings.HasPrefix(c.Request.URL.Path, "/v1/audio/transcriptions") || strings.HasPrefix(c.Request.URL.Path, "/v1/audio/translations") {
		if modelRequest.Model == "" {
			modelRequest.Model = "whisper-1"
		}
	}
	return modelRequest.Model, nil
}

func isModelInList(modelName string, models string) bool {
	modelList := strings.Split(models, ",")
	for _, model := range modelList {
		if modelName == model {
			return true
		}
	}
	return false
}
