package model

import (
	"github.com/songquanpeng/one-api/common/helper"
	"gorm.io/gorm"
)

type Proxy struct {
	Id          int    `json:"id"`
	Name        string `json:"name" gorm:"type:varchar(64);uniqueIndex;not null"`
	URL         string `json:"url" gorm:"type:varchar(1024);not null"`
	CreatedTime int64  `json:"created_time" gorm:"bigint"`
	UpdatedTime int64  `json:"updated_time" gorm:"bigint"`
}

func GetAllProxies() ([]*Proxy, error) {
	var proxies []*Proxy
	err := DB.Order("id desc").Find(&proxies).Error
	return proxies, err
}

func GetProxyById(id int) (*Proxy, error) {
	proxy := Proxy{Id: id}
	err := DB.First(&proxy, "id = ?", id).Error
	return &proxy, err
}

func (proxy *Proxy) Insert() error {
	now := helper.GetTimestamp()
	proxy.CreatedTime = now
	proxy.UpdatedTime = now
	return DB.Create(proxy).Error
}

func (proxy *Proxy) Update() error {
	proxy.UpdatedTime = helper.GetTimestamp()
	return DB.Save(proxy).Error
}

func (proxy *Proxy) Delete() error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&Channel{}).Where("proxy_id = ?", proxy.Id).Update("proxy_id", 0).Error; err != nil {
			return err
		}
		return tx.Delete(proxy).Error
	})
}
