package controller

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/songquanpeng/one-api/common"
	"github.com/songquanpeng/one-api/common/client"
	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/common/ctxkey"
	"github.com/songquanpeng/one-api/common/logger"
	"github.com/songquanpeng/one-api/model"
	"github.com/songquanpeng/one-api/relay/adaptor/openai"
	billingratio "github.com/songquanpeng/one-api/relay/billing/ratio"
	"github.com/songquanpeng/one-api/relay/channeltype"
	"github.com/songquanpeng/one-api/relay/meta"
	relaymodel "github.com/songquanpeng/one-api/relay/model"
)

const TeleAIVideoPath = "/v1/services/aigc/video-generation/video-synthesis"

func videoError(err error, code string, status int) *relaymodel.ErrorWithStatusCode {
	return openai.ErrorWrapper(err, code, status)
}

func videoJSONError(data map[string]interface{}) error {
	for _, key := range []string{"code", "respCode"} {
		if code := fmt.Sprint(data[key]); code != "<nil>" && code != "" && code != "0" {
			for _, field := range []string{"message", "msg"} {
				if message, ok := data[field].(string); ok && message != "" {
					return errors.New(message)
				}
			}
			return fmt.Errorf("upstream error: %s", code)
		}
	}
	if value, ok := data["error"]; ok && value != nil {
		return fmt.Errorf("upstream error: %v", value)
	}
	if success, ok := data["success"].(bool); ok && !success {
		return errors.New("upstream rejected video request")
	}
	return nil
}

func videoOutput(data map[string]interface{}, provider string) (map[string]interface{}, string, string) {
	output := data
	idKey, statusKey := "id", "status"
	if provider == "teleai" {
		output, _ = data["output"].(map[string]interface{})
		idKey, statusKey = "task_id", "task_status"
	}
	id, _ := output[idKey].(string)
	status, _ := output[statusKey].(string)
	return output, id, status
}

func normalizeTeleAIVideoURL(output map[string]interface{}, baseURL string) {
	path, _ := output["video_url"].(string)
	if path != "" && !strings.HasPrefix(path, "http://") && !strings.HasPrefix(path, "https://") {
		// Signed query parameters must remain byte-for-byte unchanged.
		base, err := url.Parse(baseURL)
		if err == nil {
			output["video_url"] = base.Scheme + "://" + base.Host + "/aipaas-file/lm/" + strings.TrimLeft(path, "/")
		}
	}
}

// RelayVideoHelper forwards the two native asynchronous video protocols. The
// returned task ID is local so queries remain bound to their owner and channel.
func RelayVideoHelper(c *gin.Context) *relaymodel.ErrorWithStatusCode {
	m := meta.GetByContext(c)
	provider := "openai"
	if c.Request.URL.Path == TeleAIVideoPath || strings.HasPrefix(c.Request.URL.Path, "/v1/tasks/") {
		provider = "teleai"
	}
	isCreate := c.Request.Method == http.MethodPost
	isTest := c.GetBool(ctxkey.VideoTest)
	var task *model.VideoTask
	var body io.Reader
	requestPath := c.Request.URL.Path
	var seconds float64
	if isCreate {
		var fields map[string]interface{}
		var modelName, prompt string
		if strings.HasPrefix(c.GetHeader("Content-Type"), "multipart/form-data") && provider == "openai" {
			var input struct {
				Model   string `form:"model"`
				Prompt  string `form:"prompt"`
				Seconds string `form:"seconds"`
			}
			if err := common.UnmarshalBodyReusable(c, &input); err != nil {
				return videoError(err, "invalid_video_request", http.StatusBadRequest)
			}
			if c.Request.MultipartForm != nil {
				defer c.Request.MultipartForm.RemoveAll()
			}
			modelName, prompt = input.Model, input.Prompt
			seconds = 4
			if input.Seconds != "" {
				seconds, _ = strconv.ParseFloat(input.Seconds, 64)
			}
			if modelName == "" {
				modelName = "sora-2"
			}
			actual, mapped := getMappedModelName(modelName, m.ModelMapping)
			if mapped || input.Model == "" {
				var err error
				body, err = rewriteImageEditModel(c, actual)
				if err != nil {
					return videoError(err, "invalid_video_request", http.StatusBadRequest)
				}
			} else {
				body = c.Request.Body
			}
		} else {
			if !strings.HasPrefix(c.GetHeader("Content-Type"), "application/json") {
				return videoError(errors.New("expected application/json or OpenAI multipart/form-data"), "invalid_video_request", http.StatusBadRequest)
			}
			if err := common.UnmarshalBodyReusable(c, &fields); err != nil || fields == nil {
				return videoError(errors.New("invalid video JSON object"), "invalid_video_request", http.StatusBadRequest)
			}
			modelName, _ = fields["model"].(string)
			if provider == "teleai" {
				input, _ := fields["input"].(map[string]interface{})
				prompt, _ = input["prompt"].(string)
				parameters, _ := fields["parameters"].(map[string]interface{})
				seconds = 5
				if duration, exists := parameters["duration"]; exists {
					seconds, _ = duration.(float64)
				}
			} else {
				prompt, _ = fields["prompt"].(string)
				if modelName == "" {
					modelName = "sora-2"
				}
				seconds = 4
				if duration, exists := fields["seconds"]; exists {
					seconds, _ = strconv.ParseFloat(fmt.Sprint(duration), 64)
				}
			}
			fields["model"], _ = getMappedModelName(modelName, m.ModelMapping)
			payload, err := json.Marshal(fields)
			if err != nil {
				return videoError(err, "invalid_video_request", http.StatusBadRequest)
			}
			body = bytes.NewReader(payload)
		}
		if strings.TrimSpace(prompt) == "" || modelName == "" || math.IsNaN(seconds) || math.IsInf(seconds, 0) ||
			(provider == "teleai" && (seconds < 5 || seconds > 15)) ||
			(provider == "openai" && seconds != 4 && seconds != 8 && seconds != 12) {
			return videoError(errors.New("model、prompt 必填；TeleAI 时长为 5–15 秒，OpenAI 时长为 4、8、12 秒"), "invalid_video_request", http.StatusBadRequest)
		}
		var quota int64
		if !isTest {
			if m.Config.VideoPrice == nil {
				return videoError(errors.New("请先在渠道中配置视频每秒价格（video_price，美元；0 为免费）"), "video_price_missing", http.StatusBadRequest)
			}
			cost := *m.Config.VideoPrice * seconds * billingratio.GetGroupRatio(m.Group) * config.QuotaPerUnit
			if cost < 0 || math.IsNaN(cost) || math.IsInf(cost, 0) || cost >= float64(math.MaxInt64) {
				return videoError(errors.New("invalid video price"), "invalid_video_price", http.StatusBadRequest)
			}
			quota = int64(math.Ceil(cost))
		}
		task = &model.VideoTask{Id: "video_" + uuid.NewString(), UserId: m.UserId, ChannelId: m.ChannelId,
			TokenId: m.TokenId, Model: modelName, Provider: provider, IsTest: isTest, Quota: quota, CreatedAt: time.Now().Unix()}
		if err := model.ReserveVideoTask(task); err != nil {
			return videoError(err, "reserve_video_quota_failed", http.StatusForbidden)
		}
		_ = model.RefreshVideoQuota(c.Request.Context(), task)
	} else {
		value, ok := c.Get(ctxkey.VideoTask)
		if !ok {
			return videoError(errors.New("video task not found"), "video_task_not_found", http.StatusNotFound)
		}
		task = value.(*model.VideoTask)
		if task.ChannelId != m.ChannelId || task.Provider != provider || task.UserId != m.UserId || task.IsTest != isTest {
			return videoError(errors.New("video task access denied"), "video_task_forbidden", http.StatusForbidden)
		}
		requestPath = strings.Replace(requestPath, task.Id, url.PathEscape(task.UpstreamId), 1)
	}
	refund := func() {
		changed, err := model.RefundVideoTask(task)
		if err != nil {
			logger.Error(c.Request.Context(), "refund video quota: "+err.Error())
		}
		if changed && !isTest {
			_ = model.RefreshVideoQuota(c.Request.Context(), task)
			if task.Accepted && task.Quota > 0 {
				model.RecordConsumeLog(c.Request.Context(), &model.Log{UserId: task.UserId, ChannelId: task.ChannelId,
					ModelName: task.Model, TokenName: m.TokenName, Quota: -int(task.Quota), Content: "视频任务失败退款：" + task.Id})
			}
		}
	}
	if isCreate {
		// Only a confirmed, valid accepted response keeps the reservation.
		defer func() {
			if !task.Accepted {
				refund()
			}
		}()
	}
	baseURL := strings.TrimRight(m.BaseURL, "/")
	if provider == "teleai" && c.GetString(ctxkey.BaseURL) == "" {
		baseURL = "https://api-maas.teleai.com.cn"
	}
	if baseURL == "" {
		baseURL = "https://api.openai.com"
		if provider == "teleai" {
			baseURL = "https://api-maas.teleai.com.cn"
		}
	}
	// OpenAI-compatible channels conventionally store a base ending in /v1.
	fullURL := openai.GetFullRequestURL(baseURL, requestPath, m.ChannelType)
	if provider == "teleai" || strings.HasSuffix(baseURL, "/v1") {
		fullURL = strings.TrimSuffix(baseURL, "/v1") + requestPath
	}
	if c.Request.URL.RawQuery != "" {
		fullURL += "?" + c.Request.URL.RawQuery
	}
	req, err := http.NewRequestWithContext(c.Request.Context(), c.Request.Method, fullURL, body)
	if err != nil {
		return videoError(err, "invalid_video_url", http.StatusBadRequest)
	}
	req.Header.Set("Authorization", "Bearer "+m.APIKey)
	req.Header.Set("Content-Type", c.GetHeader("Content-Type"))
	if m.ChannelType == channeltype.Azure {
		return videoError(errors.New("请使用 OpenAI 或自定义渠道配置视频 API 地址"), "unsupported_video_channel", http.StatusBadRequest)
	}
	for _, name := range []string{"Range", "If-Range", "Accept"} {
		if value := c.GetHeader(name); value != "" {
			req.Header.Set(name, value)
		}
	}
	httpClient := m.HTTPClient
	if httpClient == nil {
		httpClient, _ = client.GetHTTPClient("")
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return videoError(err, "video_request_failed", http.StatusBadGateway)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return RelayErrorHandler(resp)
	}
	if strings.HasSuffix(c.Request.URL.Path, "/content") {
		for _, name := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges", "Content-Disposition"} {
			if value := resp.Header.Get(name); value != "" {
				c.Header(name, value)
			}
		}
		c.Status(resp.StatusCode)
		if _, err = io.Copy(c.Writer, resp.Body); err != nil {
			logger.Error(c.Request.Context(), "copy video content: "+err.Error())
		}
		return nil
	}
	var data map[string]interface{}
	if err = json.NewDecoder(resp.Body).Decode(&data); err != nil || data == nil {
		return videoError(errors.New("invalid upstream video response"), "invalid_video_response", http.StatusBadGateway)
	}
	output, upstreamId, status := videoOutput(data, provider)
	if !isCreate && (status == "FAILED" || status == "failed") {
		refund()
		if provider == "teleai" {
			output["task_id"] = task.Id
			normalizeTeleAIVideoURL(output, baseURL)
		} else {
			data["id"] = task.Id
		}
		c.JSON(resp.StatusCode, data)
		return nil
	}
	if err = videoJSONError(data); err != nil {
		return videoError(err, "video_upstream_error", http.StatusBadRequest)
	}
	if upstreamId == "" || status == "" {
		return videoError(errors.New("upstream video response missing task ID or status"), "invalid_video_response", http.StatusBadGateway)
	}
	if isCreate {
		if status == "FAILED" || status == "failed" || status == "UNKNOWN" {
			return videoError(fmt.Errorf("video generation failed: %v", output), "video_generation_failed", http.StatusBadRequest)
		}
		if err = model.AcceptVideoTask(task, upstreamId); err != nil {
			return videoError(err, "save_video_task_failed", http.StatusInternalServerError)
		}
		task.Accepted = true
		if !isTest {
			model.RecordConsumeLog(c.Request.Context(), &model.Log{UserId: task.UserId, ChannelId: task.ChannelId,
				ModelName: task.Model, TokenName: m.TokenName, Quota: int(task.Quota),
				Content: fmt.Sprintf("视频任务 %s，按提交时长 %.2f 秒计费（失败查询时退款）", task.Id, seconds)})
		}
	} else if status == "FAILED" || status == "failed" {
		refund()
	}
	if provider == "teleai" {
		output["task_id"] = task.Id
		normalizeTeleAIVideoURL(output, baseURL)
	} else {
		data["id"] = task.Id
	}
	c.JSON(resp.StatusCode, data)
	return nil
}
