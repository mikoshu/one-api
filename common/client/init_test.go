package client

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"
)

func TestNormalizeProxyURL(t *testing.T) {
	for _, proxyURL := range []string{
		"http://127.0.0.1:7890",
		"https://proxy.example.com:8443",
		"http://user@proxy.example.com:8080",
	} {
		if _, err := NormalizeProxyURL(proxyURL); err != nil {
			t.Fatalf("expected %q to be valid: %v", proxyURL, err)
		}
	}
	for _, proxyURL := range []string{"socks5://127.0.0.1:1080", "127.0.0.1:7890", "http://"} {
		if _, err := NormalizeProxyURL(proxyURL); err == nil {
			t.Fatalf("expected %q to be invalid", proxyURL)
		}
	}
}

func TestGetHTTPClientUsesSelectedProxy(t *testing.T) {
	var proxyHits atomic.Int32
	proxyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer proxyServer.Close()

	httpClient, err := GetHTTPClient(proxyServer.URL)
	if err != nil {
		t.Fatalf("GetHTTPClient failed: %v", err)
	}
	resp, err := httpClient.Get("http://upstream.invalid/v1/models")
	if err != nil {
		t.Fatalf("request through proxy failed: %v", err)
	}
	defer resp.Body.Close()
	if proxyHits.Load() != 1 {
		t.Fatalf("proxy hits = %d, want 1", proxyHits.Load())
	}
}

func TestGetHTTPClientWithTimeout(t *testing.T) {
	httpClient, err := GetHTTPClientWithTimeout("", 300)
	if err != nil {
		t.Fatalf("GetHTTPClientWithTimeout failed: %v", err)
	}
	if httpClient.Timeout != 5*time.Minute {
		t.Fatalf("timeout = %s, want 5m", httpClient.Timeout)
	}
}

func TestGetHTTPClientWithoutProxyIgnoresGlobalProxy(t *testing.T) {
	var proxyHits atomic.Int32
	proxyServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxyHits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer proxyServer.Close()

	var targetHits atomic.Int32
	targetServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		targetHits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	defer targetServer.Close()

	proxyURL, _ := url.Parse(proxyServer.URL)
	oldHTTPClient := HTTPClient
	HTTPClient = &http.Client{Transport: &http.Transport{Proxy: http.ProxyURL(proxyURL)}}
	t.Cleanup(func() {
		HTTPClient = oldHTTPClient
	})

	httpClient, err := GetHTTPClient("")
	if err != nil {
		t.Fatalf("GetHTTPClient failed: %v", err)
	}
	resp, err := httpClient.Get(targetServer.URL)
	if err != nil {
		t.Fatalf("direct request failed: %v", err)
	}
	defer resp.Body.Close()
	if proxyHits.Load() != 0 {
		t.Fatalf("global proxy was used %d times", proxyHits.Load())
	}
	if targetHits.Load() != 1 {
		t.Fatalf("target hits = %d, want 1", targetHits.Load())
	}
}
