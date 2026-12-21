package model

import "testing"

func TestDeleteProxyResetsChannel(t *testing.T) {
	setupChannelOrderTestDB(t)
	if err := DB.AutoMigrate(&Proxy{}); err != nil {
		t.Fatalf("failed to migrate proxy table: %v", err)
	}

	proxy := Proxy{Name: "test", URL: "http://127.0.0.1:7890"}
	if err := proxy.Insert(); err != nil {
		t.Fatalf("failed to insert proxy: %v", err)
	}
	proxyId := proxy.Id
	channel := Channel{Name: "proxy-channel", Key: "key", Models: "gpt-4", Group: "default", ProxyId: &proxyId}
	if err := channel.Insert(); err != nil {
		t.Fatalf("failed to insert channel: %v", err)
	}

	if err := proxy.Delete(); err != nil {
		t.Fatalf("failed to delete proxy: %v", err)
	}
	updated, err := GetChannelById(channel.Id, true)
	if err != nil {
		t.Fatalf("failed to reload channel: %v", err)
	}
	if updated.GetProxyId() != 0 {
		t.Fatalf("channel proxy id = %d, want 0", updated.GetProxyId())
	}
}

func TestChannelUpdateCanClearProxy(t *testing.T) {
	setupChannelOrderTestDB(t)
	if err := DB.AutoMigrate(&Proxy{}); err != nil {
		t.Fatalf("failed to migrate proxy table: %v", err)
	}

	proxyId := 12
	channel := Channel{Name: "proxy-channel", Key: "key", Models: "gpt-4", Group: "default", ProxyId: &proxyId}
	if err := channel.Insert(); err != nil {
		t.Fatalf("failed to insert channel: %v", err)
	}
	zero := 0
	channel.ProxyId = &zero
	if err := channel.Update(); err != nil {
		t.Fatalf("failed to update channel: %v", err)
	}
	updated, err := GetChannelById(channel.Id, true)
	if err != nil {
		t.Fatalf("failed to reload channel: %v", err)
	}
	if updated.GetProxyId() != 0 {
		t.Fatalf("channel proxy id = %d, want 0", updated.GetProxyId())
	}
}
