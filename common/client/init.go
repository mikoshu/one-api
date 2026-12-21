package client

import (
	"fmt"
	"github.com/songquanpeng/one-api/common/config"
	"github.com/songquanpeng/one-api/common/logger"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var HTTPClient *http.Client
var ImpatientHTTPClient *http.Client
var UserContentRequestHTTPClient *http.Client

type httpClientKey struct {
	proxyURL      string
	timeoutSecond int
}

var relayClients = make(map[httpClientKey]*http.Client)
var relayClientsMutex sync.RWMutex

func NormalizeProxyURL(rawURL string) (string, error) {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return "", nil
	}
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return "", fmt.Errorf("代理地址仅支持 http:// 或 https://")
	}
	if parsedURL.Host == "" {
		return "", fmt.Errorf("代理地址缺少主机名")
	}
	return rawURL, nil
}

func newHTTPClient(proxyURL *url.URL, timeoutSecond int) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if proxyURL == nil {
		transport.Proxy = nil
	} else {
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	httpClient := &http.Client{Transport: transport}
	if timeoutSecond > 0 {
		httpClient.Timeout = time.Duration(timeoutSecond) * time.Second
	}
	return httpClient
}

func GetHTTPClient(proxyURL string) (*http.Client, error) {
	return GetHTTPClientWithTimeout(proxyURL, config.RelayTimeout)
}

func GetHTTPClientWithTimeout(proxyURL string, timeoutSecond int) (*http.Client, error) {
	normalizedURL, err := NormalizeProxyURL(proxyURL)
	if err != nil {
		return nil, err
	}
	key := httpClientKey{proxyURL: normalizedURL, timeoutSecond: timeoutSecond}
	relayClientsMutex.RLock()
	httpClient := relayClients[key]
	relayClientsMutex.RUnlock()
	if httpClient == nil {
		var parsedURL *url.URL
		if normalizedURL != "" {
			parsedURL, err = url.Parse(normalizedURL)
			if err != nil {
				return nil, err
			}
		}
		relayClientsMutex.Lock()
		httpClient = relayClients[key]
		if httpClient == nil {
			httpClient = newHTTPClient(parsedURL, timeoutSecond)
			relayClients[key] = httpClient
		}
		relayClientsMutex.Unlock()
	}
	return httpClient, nil
}

func Init() {
	if config.UserContentRequestProxy != "" {
		logger.SysLog(fmt.Sprintf("using %s as proxy to fetch user content", config.UserContentRequestProxy))
		proxyURL, err := url.Parse(config.UserContentRequestProxy)
		if err != nil {
			logger.FatalLog(fmt.Sprintf("USER_CONTENT_REQUEST_PROXY set but invalid: %s", config.UserContentRequestProxy))
		}
		transport := &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}
		UserContentRequestHTTPClient = &http.Client{
			Transport: transport,
			Timeout:   time.Second * time.Duration(config.UserContentRequestTimeout),
		}
	} else {
		UserContentRequestHTTPClient = &http.Client{}
	}
	var transport http.RoundTripper
	if config.RelayProxy != "" {
		logger.SysLog(fmt.Sprintf("using %s as api relay proxy", config.RelayProxy))
		proxyURL, err := url.Parse(config.RelayProxy)
		if err != nil {
			logger.FatalLog(fmt.Sprintf("USER_CONTENT_REQUEST_PROXY set but invalid: %s", config.UserContentRequestProxy))
		}
		transport = &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}
	}

	if config.RelayTimeout == 0 {
		HTTPClient = &http.Client{
			Transport: transport,
		}
	} else {
		HTTPClient = &http.Client{
			Timeout:   time.Duration(config.RelayTimeout) * time.Second,
			Transport: transport,
		}
	}

	ImpatientHTTPClient = &http.Client{
		Timeout:   5 * time.Second,
		Transport: transport,
	}
}
