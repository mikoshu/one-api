package controller

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/songquanpeng/one-api/relay/apitype"
	"github.com/songquanpeng/one-api/relay/channeltype"
	relaymeta "github.com/songquanpeng/one-api/relay/meta"
	relaymodel "github.com/songquanpeng/one-api/relay/model"
	"github.com/songquanpeng/one-api/relay/relaymode"
)

func TestCalculateTextQuota(t *testing.T) {
	tests := []struct {
		name             string
		promptTokens     int
		cachedTokens     int
		completionTokens int
		ratio            float64
		completionRatio  float64
		want             int64
	}{
		{
			name:             "no cache",
			promptTokens:     12580,
			cachedTokens:     0,
			completionTokens: 104,
			ratio:            1.0,
			completionRatio:  1.0,
			want:             12684,
		},
		{
			name:             "with cache 10 percent",
			promptTokens:     12765,
			cachedTokens:     6016,
			completionTokens: 55,
			ratio:            1.0,
			completionRatio:  1.0,
			// (12765 - 6016) + 6016*0.1 + 55 = 6749 + 601.6 + 55 = 7405.6 -> 7406
			want: 7406,
		},
		{
			name:             "with cache and custom ratios",
			promptTokens:     1000,
			cachedTokens:     500,
			completionTokens: 200,
			ratio:            2.0,
			completionRatio:  3.0,
			// ((500 + 50) + 200*3) * 2 = (550 + 600) * 2 = 2300
			want: 2300,
		},
		{
			name:             "cached exceeds prompt clamped",
			promptTokens:     100,
			cachedTokens:     200,
			completionTokens: 50,
			ratio:            1.0,
			completionRatio:  1.0,
			// (0 + 100*0.1 + 50) * 1 = 60
			want: 60,
		},
		{
			name:             "zero ratio is free",
			promptTokens:     1000,
			cachedTokens:     200,
			completionTokens: 100,
			ratio:            0,
			completionRatio:  2.0,
			want:             0,
		},
		{
			name:             "zero total tokens",
			promptTokens:     0,
			cachedTokens:     0,
			completionTokens: 0,
			ratio:            1.0,
			completionRatio:  1.0,
			want:             0,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := CalculateTextQuota(tc.promptTokens, tc.cachedTokens, tc.completionTokens, tc.ratio, tc.completionRatio)
			if got != tc.want {
				t.Fatalf("CalculateTextQuota() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestGetEffectiveModelRatio(t *testing.T) {
	custom := 2.5
	m := &relaymeta.Meta{ChannelModelRatio: &custom}
	if got := getEffectiveModelRatio(m, "gpt-4"); got != 2.5 {
		t.Fatalf("expected custom channel ratio 2.5, got %v", got)
	}

	zero := 0.0
	mZero := &relaymeta.Meta{ChannelModelRatio: &zero}
	if got := getEffectiveModelRatio(mZero, "gpt-4"); got != 0 {
		t.Fatalf("expected custom channel ratio 0, got %v", got)
	}
}

func TestGetRequestBodyPreservesCacheFieldsOnModelMapping(t *testing.T) {
	gin.SetMode(gin.TestMode)
	raw := `{"model":"primary","stream":true,"prompt_cache_key":"sess-123","prompt_cache_retention":"24h","messages":[{"role":"system","content":"hello","cache_control":{"type":"ephemeral"}}]}`
	req := httptest.NewRequest(http.MethodPost, "/v1/chat/completions", bytes.NewBufferString(raw))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = req

	m := &relaymeta.Meta{
		Mode:            relaymode.ChatCompletions,
		APIType:         apitype.OpenAI,
		ChannelType:     channeltype.OpenAI,
		OriginModelName: "primary",
		ActualModelName: "gpt-6-luna",
	}
	textReq := &relaymodel.GeneralOpenAIRequest{
		Model:  "gpt-6-luna",
		Stream: true,
	}

	bodyReader, err := getRequestBody(c, m, textReq, nil)
	if err != nil {
		t.Fatalf("getRequestBody failed: %v", err)
	}
	outBytes, err := io.ReadAll(bodyReader)
	if err != nil {
		t.Fatalf("read body failed: %v", err)
	}

	var parsed map[string]any
	if err := json.Unmarshal(outBytes, &parsed); err != nil {
		t.Fatalf("unmarshal output failed: %v", err)
	}
	if parsed["model"] != "gpt-6-luna" {
		t.Fatalf("expected mapped model gpt-6-luna, got %v", parsed["model"])
	}
	if parsed["prompt_cache_key"] != "sess-123" {
		t.Fatalf("expected prompt_cache_key sess-123 to be preserved, got %v", parsed["prompt_cache_key"])
	}
	if parsed["prompt_cache_retention"] != "24h" {
		t.Fatalf("expected prompt_cache_retention 24h to be preserved, got %v", parsed["prompt_cache_retention"])
	}
	streamOpts, ok := parsed["stream_options"].(map[string]any)
	if !ok || streamOpts["include_usage"] != true {
		t.Fatalf("expected stream_options.include_usage=true, got %v", parsed["stream_options"])
	}
}
