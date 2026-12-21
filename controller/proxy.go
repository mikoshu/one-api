package controller

import (
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/songquanpeng/one-api/common/client"
	"github.com/songquanpeng/one-api/model"
)

func validateProxy(proxy *model.Proxy) string {
	proxy.Name = strings.TrimSpace(proxy.Name)
	if proxy.Name == "" {
		return "代理名称不能为空"
	}
	if utf8.RuneCountInString(proxy.Name) > 64 {
		return "代理名称不能超过 64 个字符"
	}
	proxyURL, err := client.NormalizeProxyURL(proxy.URL)
	if err != nil {
		return err.Error()
	}
	proxy.URL = proxyURL
	return ""
}

func httpClientForProxyId(proxyId int) (*http.Client, error) {
	proxyURL := ""
	if proxyId > 0 {
		proxy, err := model.GetProxyById(proxyId)
		if err != nil {
			return nil, err
		}
		proxyURL = proxy.URL
	}
	return client.GetHTTPClient(proxyURL)
}

func GetAllProxies(c *gin.Context) {
	proxies, err := model.GetAllProxies()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "", "data": proxies})
}

func AddProxy(c *gin.Context) {
	proxy := model.Proxy{}
	if err := c.ShouldBindJSON(&proxy); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	if message := validateProxy(&proxy); message != "" {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": message})
		return
	}
	proxy.Id = 0
	if err := proxy.Insert(); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "", "data": proxy})
}

func UpdateProxy(c *gin.Context) {
	input := model.Proxy{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	if input.Id <= 0 {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "无效的代理 ID"})
		return
	}
	proxy, err := model.GetProxyById(input.Id)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	proxy.Name = input.Name
	proxy.URL = input.URL
	if message := validateProxy(proxy); message != "" {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": message})
		return
	}
	if err := proxy.Update(); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "", "data": proxy})
}

func DeleteProxy(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": "无效的代理 ID"})
		return
	}
	proxy := model.Proxy{Id: id}
	if err := proxy.Delete(); err != nil {
		c.JSON(http.StatusOK, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": ""})
}
