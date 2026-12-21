package controller_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/songquanpeng/one-api/common"
	"github.com/songquanpeng/one-api/common/client"
	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/common/ctxkey"
	"github.com/songquanpeng/one-api/controller"
	"github.com/songquanpeng/one-api/model"
	relaycontroller "github.com/songquanpeng/one-api/relay/controller"
	"github.com/songquanpeng/one-api/router"
)

func TestVideoRelay(t *testing.T) {
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(1)
	defer sqlDB.Close()
	if err := db.AutoMigrate(&model.User{}, &model.Token{}, &model.Channel{}, &model.Ability{}, &model.VideoTask{}, &model.Log{}); err != nil {
		t.Fatal(err)
	}
	oldDB, oldLogDB, oldClient, oldMemory, oldLog, oldRedis := model.DB, model.LOG_DB, client.HTTPClient, config.MemoryCacheEnabled, config.LogConsumeEnabled, common.RedisEnabled
	model.DB, model.LOG_DB = db, db
	config.MemoryCacheEnabled, config.LogConsumeEnabled, common.RedisEnabled = true, true, false
	t.Cleanup(func() {
		model.DB, model.LOG_DB, client.HTTPClient, config.MemoryCacheEnabled, config.LogConsumeEnabled, common.RedisEnabled = oldDB, oldLogDB, oldClient, oldMemory, oldLog, oldRedis
	})
	user := model.User{Id: 1, Username: "video-owner", AffCode: "owner", AccessToken: "owner-access", Group: "default", Status: model.UserStatusEnabled, Quota: 10000000}
	other := model.User{Id: 2, Username: "other-owner", AffCode: "other", AccessToken: "other-access", Group: "default", Status: model.UserStatusEnabled, Quota: 10000000}
	for _, u := range []*model.User{&user, &other} {
		if err := db.Create(u).Error; err != nil {
			t.Fatal(err)
		}
	}
	for _, token := range []model.Token{
		{Id: 1, UserId: 1, Key: "ownerkey", RemainQuota: 20000, ExpiredTime: -1},
		{Id: 2, UserId: 2, Key: "otherkey", RemainQuota: 10000000, ExpiredTime: -1},
	} {
		if err := db.Create(&token).Error; err != nil {
			t.Fatal(err)
		}
	}
	var requests []string
	failed, reject, malformed := false, false, false
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.Method+" "+r.URL.Path)
		if r.Header.Get("Authorization") != "Bearer upstream-secret" {
			t.Error("upstream credential missing")
		}
		w.Header().Set("Content-Type", "application/json")
		if reject {
			w.WriteHeader(429)
			io.WriteString(w, `{"message":"too many videos"}`)
			return
		}
		if malformed {
			io.WriteString(w, `{"message":"not a video response"}`)
			return
		}
		switch {
		case r.Method == "POST" && r.URL.Path == "/v1/videos":
			if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
				if err := r.ParseMultipartForm(1 << 20); err != nil {
					t.Error(err)
				}
				if r.FormValue("model") != "sora-2" {
					t.Error("multipart model mapping lost")
				}
				file, _, err := r.FormFile("input_reference")
				if err != nil {
					t.Error(err)
				} else {
					defer file.Close()
					data, _ := io.ReadAll(file)
					if string(data) != "reference-image" {
						t.Error("reference file lost")
					}
				}
			} else {
				var data map[string]interface{}
				_ = json.NewDecoder(r.Body).Decode(&data)
				if data["model"] != "sora-2" || (data["prompt"] == "a running corgi" && data["custom_option"] != "preserved") {
					t.Errorf("JSON mapping or extra field lost: %v", data)
				}
			}
			w.WriteHeader(http.StatusCreated)
			io.WriteString(w, `{"id":"upstream-openai","status":"queued","progress":0}`)
		case r.URL.Path == "/v1/videos/upstream-openai/content":
			if r.Header.Get("Range") != "bytes=0-4" {
				t.Error("Range not forwarded")
			}
			w.Header().Set("Content-Type", "video/mp4")
			w.Header().Set("Content-Range", "bytes 0-4/10")
			w.WriteHeader(http.StatusPartialContent)
			io.WriteString(w, "video")
		case r.URL.Path == "/v1/videos/upstream-openai":
			if failed {
				io.WriteString(w, `{"id":"upstream-openai","status":"failed","error":{"message":"generation rejected"}}`)
			} else {
				io.WriteString(w, `{"id":"upstream-openai","status":"completed","progress":100}`)
			}
		case r.Method == "POST" && r.URL.Path == relaycontroller.TeleAIVideoPath:
			var data struct {
				Model string
				Input struct {
					Prompt string
					Media  []map[string]string
				}
				Parameters map[string]interface{}
			}
			_ = json.NewDecoder(r.Body).Decode(&data)
			if data.Model != "Xing-Video2.1" || len(data.Input.Media) != 2 || data.Parameters["watermark"] != true {
				t.Errorf("TeleAI fields lost: %+v", data)
			}
			io.WriteString(w, `{"output":{"task_id":"upstream-teleai","task_status":"PENDING"}}`)
		case r.URL.Path == "/v1/tasks/upstream-teleai":
			io.WriteString(w, `{"output":{"task_id":"upstream-teleai","task_status":"SUCCEEDED","video_url":"/bucket/video.mp4?X-Amz-Signature=abc%2Bdef&x=1"},"code":""}`)
		default:
			t.Errorf("unexpected upstream request: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(404)
		}
	}))
	defer upstream.Close()
	client.HTTPClient = upstream.Client()
	baseURL := upstream.URL
	mapping := `{"video-alias":"sora-2","xing-alias":"Xing-Video2.1"}`
	channel := model.Channel{Id: 1, Type: 1, Name: "video-channel", Key: "upstream-secret", BaseURL: &baseURL, Models: "video-alias,xing-alias", Group: "default", Status: model.ChannelStatusEnabled, ModelMapping: &mapping, Config: `{"video_price":0.01}`}
	if err := channel.Insert(); err != nil {
		t.Fatal(err)
	}
	model.InitChannelCache()
	engine := gin.New()
	router.SetRelayRouter(engine)
	// Administrator auth is tested elsewhere; these routes exercise its video handlers.
	engine.Use(func(c *gin.Context) { c.Set(ctxkey.Id, 1) })
	engine.POST("/api/channel/test/:id", controller.TestChannelInteractive)
	engine.GET("/api/channel/test/:id/video/:video_id", controller.TestChannelVideo)
	request := func(method, path, key, contentType string, body io.Reader) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, body)
		r.Header.Set("Authorization", "Bearer sk-"+key)
		if contentType != "" {
			r.Header.Set("Content-Type", contentType)
		}
		if strings.HasSuffix(path, "/content") {
			r.Header.Set("Range", "bytes=0-4")
		}
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, r)
		return w
	}
	decode := func(w *httptest.ResponseRecorder) map[string]interface{} {
		t.Helper()
		var data map[string]interface{}
		if err := json.Unmarshal(w.Body.Bytes(), &data); err != nil {
			t.Fatalf("invalid JSON %d: %s", w.Code, w.Body.String())
		}
		return data
	}
	assertQuota := func(want int64) {
		t.Helper()
		var got model.User
		db.First(&got, 1)
		if got.Quota != want {
			t.Fatalf("quota = %d, want %d", got.Quota, want)
		}
	}
	create := request("POST", "/v1/videos", "ownerkey", "application/json", strings.NewReader(`{"model":"video-alias","prompt":"a running corgi","seconds":"4","custom_option":"preserved"}`))
	if create.Code != 201 {
		t.Fatalf("create: %d %s", create.Code, create.Body.String())
	}
	id := decode(create)["id"].(string)
	if id == "upstream-openai" {
		t.Fatal("upstream ID exposed as local task ID")
	}
	assertQuota(9980000)
	// The job used the token's exact balance. It must still be readable.
	query := request("GET", "/v1/videos/"+id, "ownerkey", "", nil)
	if query.Code != 200 || decode(query)["id"] != id {
		t.Fatalf("query exhausted token: %d %s", query.Code, query.Body.String())
	}
	assertQuota(9980000)
	before := len(requests)
	denied := request("GET", "/v1/videos/"+id, "otherkey", "", nil)
	if denied.Code == 200 || len(requests) != before {
		t.Fatal("other user queried video")
	}
	content := request("GET", "/v1/videos/"+id+"/content", "ownerkey", "", nil)
	if content.Code != 206 || content.Body.String() != "video" || content.Header().Get("Content-Range") != "bytes 0-4/10" {
		t.Fatalf("content forwarding: %d %s", content.Code, content.Body.String())
	}
	failed = true
	for i := 0; i < 2; i++ {
		request("GET", "/v1/videos/"+id, "ownerkey", "", nil)
	}
	assertQuota(10000000)
	failed = false
	var token model.Token
	db.First(&token, 1)
	if token.RemainQuota != 20000 || token.UsedQuota != 0 {
		t.Fatalf("refund: %+v", token)
	}
	// A failed submission must restore quota, preserve its error, and never retry.
	for _, mode := range []string{"http_error", "invalid_response"} {
		reject, malformed = mode == "http_error", mode == "invalid_response"
		before = len(requests)
		w := request("POST", "/v1/videos", "ownerkey", "application/json", strings.NewReader(`{"model":"video-alias","prompt":"test"}`))
		if w.Code < 400 || len(requests) != before+1 {
			t.Fatalf("submission %s not rejected once: %d %s", mode, w.Code, w.Body.String())
		}
		assertQuota(10000000)
	}
	reject, malformed = false, false
	// File-bearing multipart requests preserve the file while mapping the model.
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	_ = form.WriteField("model", "video-alias")
	_ = form.WriteField("prompt", "animate reference")
	part, _ := form.CreateFormFile("input_reference", "frame.png")
	_, _ = part.Write([]byte("reference-image"))
	_ = form.Close()
	w := request("POST", "/v1/videos", "ownerkey", form.FormDataContentType(), &body)
	if w.Code != 201 {
		t.Fatalf("multipart: %d %s", w.Code, w.Body.String())
	}
	// Use the other user's funded token for the second native protocol.
	teleai := request("POST", relaycontroller.TeleAIVideoPath, "otherkey", "application/json", strings.NewReader(`{"model":"xing-alias","input":{"prompt":"animate frames","media":[{"type":"first_frame","url":"https://example.com/first.png"},{"type":"last_frame","url":"https://example.com/last.png"}]},"parameters":{"duration":5.5,"watermark":true}}`))
	if teleai.Code != 200 {
		t.Fatalf("TeleAI create: %d %s", teleai.Code, teleai.Body.String())
	}
	teleID := decode(teleai)["output"].(map[string]interface{})["task_id"].(string)
	teleQuery := request("GET", "/v1/tasks/"+teleID, "otherkey", "", nil)
	output := decode(teleQuery)["output"].(map[string]interface{})
	if output["video_url"] != upstream.URL+"/aipaas-file/lm/bucket/video.mp4?X-Amz-Signature=abc%2Bdef&x=1" {
		t.Fatalf("signed URL changed: %v", output)
	}
	// Admin submission uses the same relay without charging user quota.
	admin := request("POST", "/api/channel/test/1", "", "application/json", strings.NewReader(`{"mode":"video_generation","model":"video-alias","videoProvider":"openai","prompt":"test"}`))
	adminData := decode(admin)
	if adminData["success"] != true {
		t.Fatalf("admin test: %s", admin.Body.String())
	}
	adminId := adminData["video"].(map[string]interface{})["id"].(string)
	var adminTask model.VideoTask
	db.First(&adminTask, "id = ?", adminId)
	if !adminTask.IsTest || adminTask.Quota != 0 {
		t.Fatalf("admin task charged: %+v", adminTask)
	}
	if got := request("GET", "/v1/videos/"+adminId, "ownerkey", "", nil); got.Code == 200 {
		t.Fatal("test job accessible through public relay")
	}
	poll := request("GET", fmt.Sprintf("/api/channel/test/1/video/%s", adminId), "", "", nil)
	if decode(poll)["success"] != true {
		t.Fatalf("admin poll: %s", poll.Body.String())
	}
}
