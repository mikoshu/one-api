package meta

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/songquanpeng/one-api/common/config"
)

func TestImageRelayUsesImageTimeout(t *testing.T) {
	oldRelayTimeout := config.RelayTimeout
	oldImageRelayTimeout := config.ImageRelayTimeout
	config.RelayTimeout = 60
	config.ImageRelayTimeout = 300
	t.Cleanup(func() {
		config.RelayTimeout = oldRelayTimeout
		config.ImageRelayTimeout = oldImageRelayTimeout
	})

	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", nil)

	relayMeta := GetByContext(context)
	if relayMeta.HTTPClient.Timeout != 5*time.Minute {
		t.Fatalf("image timeout = %s, want 5m", relayMeta.HTTPClient.Timeout)
	}
}
