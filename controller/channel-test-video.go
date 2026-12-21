package controller

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/songquanpeng/one-api/common/ctxkey"
	"github.com/songquanpeng/one-api/middleware"
	"github.com/songquanpeng/one-api/model"
	relaycontroller "github.com/songquanpeng/one-api/relay/controller"
)

func testVideoChannel(c *gin.Context, channel *model.Channel, input *InteractiveChannelTestRequest) {
	if input.VideoProvider != "openai" && input.VideoProvider != "teleai" {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "请选择 OpenAI 或 TeleAI 视频接口"})
		return
	}
	path := "/v1/videos"
	var payload interface{}
	if input.VideoProvider == "teleai" {
		path = relaycontroller.TeleAIVideoPath
		if input.Seconds == 0 {
			input.Seconds = 5
		}
		if input.Resolution == "" {
			input.Resolution = "720P"
		}
		if input.Ratio == "" {
			input.Ratio = "16:9"
		}
		media := make([]gin.H, 0, 2)
		for _, frame := range []struct{ kind, url string }{{"first_frame", input.FirstFrame}, {"last_frame", input.LastFrame}} {
			if frame.url != "" {
				media = append(media, gin.H{"type": frame.kind, "url": frame.url})
			}
		}
		payload = gin.H{"model": input.Model, "input": gin.H{"prompt": input.Prompt, "media": media},
			"parameters": gin.H{"duration": input.Seconds, "resolution": input.Resolution, "ratio": input.Ratio}}
	} else {
		if input.Seconds == 0 {
			input.Seconds = 4
		}
		if input.Size == "" {
			input.Size = "1280x720"
		}
		payload = gin.H{"model": input.Model, "prompt": input.Prompt, "seconds": strconv.FormatFloat(input.Seconds, 'f', -1, 64), "size": input.Size}
		if input.FirstFrame != "" {
			payload.(gin.H)["input_reference"] = gin.H{"image_url": input.FirstFrame}
		}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	runVideoChannelTest(c, channel, http.MethodPost, path, body, nil)
}

// TestChannelVideo queries only administrator test jobs owned by this admin.
func TestChannelVideo(c *gin.Context) {
	task, err := model.GetVideoTask(c.Param("video_id"), c.GetInt(ctxkey.Id), true)
	if err != nil || strconv.Itoa(task.ChannelId) != c.Param("id") {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "视频测试任务不存在或无权访问"})
		return
	}
	channel, err := model.GetChannelById(task.ChannelId, true)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "渠道不存在"})
		return
	}
	path := "/v1/videos/" + task.Id
	if task.Provider == "teleai" {
		path = "/v1/tasks/" + task.Id
	} else if c.Query("content") == "1" {
		path += "/content"
	}
	runVideoChannelTest(c, channel, http.MethodGet, path, nil, task)
}

func runVideoChannelTest(c *gin.Context, channel *model.Channel, method, path string, body []byte, task *model.VideoTask) {
	start := time.Now()
	w := httptest.NewRecorder()
	testCtx, _ := gin.CreateTestContext(w)
	testCtx.Request = httptest.NewRequest(method, path, bytes.NewReader(body)).WithContext(c.Request.Context())
	testCtx.Request.Header.Set("Content-Type", "application/json")
	testCtx.Set(ctxkey.Id, c.GetInt(ctxkey.Id))
	testCtx.Set(ctxkey.VideoTest, true)
	if task != nil {
		testCtx.Set(ctxkey.VideoTask, task)
	}
	middleware.SetupContextForSelectedChannel(testCtx, channel, "")
	// Stream content directly; a recorder would buffer the entire video in RAM.
	if strings.HasSuffix(path, "/content") {
		testCtx.Writer = c.Writer
		for _, header := range []string{"Range", "If-Range"} {
			testCtx.Request.Header.Set(header, c.GetHeader(header))
		}
	}
	bizErr := relaycontroller.RelayVideoHelper(testCtx)
	if bizErr != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": bizErr.Error.Message, "rawResponse": w.Body.String()})
		return
	}
	if strings.HasSuffix(path, "/content") {
		return
	}
	var data map[string]interface{}
	_ = json.Unmarshal(w.Body.Bytes(), &data)
	provider := "openai"
	if path == relaycontroller.TeleAIVideoPath || strings.HasPrefix(path, "/v1/tasks/") {
		provider = "teleai"
	}
	var id, status, videoURL string
	progress := data["progress"]
	if provider == "teleai" {
		output, _ := data["output"].(map[string]interface{})
		id, _ = output["task_id"].(string)
		status, _ = output["task_status"].(string)
		videoURL, _ = output["video_url"].(string)
	} else {
		id, _ = data["id"].(string)
		status, _ = data["status"].(string)
		if status == "completed" {
			videoURL = fmt.Sprintf("/api/channel/test/%d/video/%s?content=1", channel.Id, id)
		}
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "time": time.Since(start).Seconds(), "message": "",
		"mode": "video_generation", "response": w.Body.String(), "rawResponse": w.Body.String(),
		"video": gin.H{"id": id, "status": status, "progress": progress, "url": videoURL, "provider": provider}})
}
