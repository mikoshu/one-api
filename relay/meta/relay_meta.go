package meta

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/songquanpeng/one-api/common/client"
	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/common/ctxkey"
	"github.com/songquanpeng/one-api/common/logger"
	"github.com/songquanpeng/one-api/model"
	"github.com/songquanpeng/one-api/relay/channeltype"
	"github.com/songquanpeng/one-api/relay/relaymode"
)

const (
	InternalRelayHeader           = "X-One-API-Internal-Relay"
	InternalModelRatioHeader      = "X-One-API-Internal-Model-Ratio"
	InternalCompletionRatioHeader = "X-One-API-Internal-Completion-Ratio"
	InternalActualModelHeader     = "X-One-API-Internal-Actual-Model"
)

func GetInternalRelayToken() string {
	sum := sha256.Sum256([]byte("one-api-internal-relay:" + config.SessionSecret))
	return hex.EncodeToString(sum[:])
}

type Meta struct {
	Mode              int
	ChannelType       int
	ChannelId         int
	ChannelModelRatio *float64
	TokenId           int
	TokenName         string
	UserId            int
	Group             string
	ModelMapping      map[string]string
	// BaseURL is the proxy url set in the channel config
	BaseURL    string
	ProxyURL   string
	HTTPClient *http.Client
	APIKey     string
	APIType    int
	Config     model.ChannelConfig
	IsStream   bool
	// OriginModelName is the model name from the raw user request
	OriginModelName string
	// ActualModelName is the model name after mapping
	ActualModelName    string
	RequestURLPath     string
	PromptTokens       int // only for DoResponse
	ForcedSystemPrompt string
	StartTime          time.Time
	IsInternalRelay    bool
}

func GetByContext(c *gin.Context) *Meta {
	meta := Meta{
		Mode:               relaymode.GetByPath(c.Request.URL.Path),
		ChannelType:        c.GetInt(ctxkey.Channel),
		ChannelId:          c.GetInt(ctxkey.ChannelId),
		TokenId:            c.GetInt(ctxkey.TokenId),
		TokenName:          c.GetString(ctxkey.TokenName),
		UserId:             c.GetInt(ctxkey.Id),
		Group:              c.GetString(ctxkey.Group),
		ModelMapping:       c.GetStringMapString(ctxkey.ModelMapping),
		OriginModelName:    c.GetString(ctxkey.RequestModel),
		BaseURL:            c.GetString(ctxkey.BaseURL),
		ProxyURL:           c.GetString(ctxkey.ProxyURL),
		APIKey:             strings.TrimPrefix(c.Request.Header.Get("Authorization"), "Bearer "),
		RequestURLPath:     c.Request.URL.String(),
		ForcedSystemPrompt: c.GetString(ctxkey.SystemPrompt),
		StartTime:          time.Now(),
		IsInternalRelay:    c.Request.Header.Get(InternalRelayHeader) == GetInternalRelayToken(),
	}
	if ratioVal, ok := c.Get(ctxkey.ChannelModelRatio); ok {
		if r, ok := ratioVal.(float64); ok && r >= 0 {
			meta.ChannelModelRatio = &r
		}
	}
	cfg, ok := c.Get(ctxkey.Config)
	if ok {
		meta.Config = cfg.(model.ChannelConfig)
	}
	if meta.BaseURL == "" {
		meta.BaseURL = channeltype.ChannelBaseURLs[meta.ChannelType]
	}
	meta.APIType = channeltype.ToAPIType(meta.ChannelType)
	timeoutSecond := config.RelayTimeout
	if meta.Mode == relaymode.ImagesGenerations || meta.Mode == relaymode.ImagesEdits {
		timeoutSecond = config.ImageRelayTimeout
	}
	httpClient, err := client.GetHTTPClientWithTimeout(meta.ProxyURL, timeoutSecond)
	if err != nil {
		logger.SysError("failed to initialize channel proxy: " + err.Error())
		httpClient, _ = client.GetHTTPClientWithTimeout("", timeoutSecond)
	}
	meta.HTTPClient = httpClient
	return &meta
}
