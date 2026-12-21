package model

import (
	"context"
	"errors"
	"fmt"

	"github.com/songquanpeng/one-api/common"

	"gorm.io/gorm"
)

// VideoTask keeps asynchronous jobs on their original channel across restarts
// and limits access to their owner. Upstream credentials are never stored here.
type VideoTask struct {
	Id         string `gorm:"type:varchar(64);primaryKey"`
	UpstreamId string `gorm:"type:varchar(256)"`
	UserId     int    `gorm:"index"`
	ChannelId  int
	TokenId    int
	Model      string `gorm:"type:varchar(256)"`
	Provider   string `gorm:"type:varchar(16)"`
	IsTest     bool
	Quota      int64
	Accepted   bool
	Refunded   bool
	CreatedAt  int64
}

func GetVideoTask(id string, userId int, isTest bool) (*VideoTask, error) {
	var task VideoTask
	err := DB.Where("id = ? AND user_id = ? AND is_test = ?", id, userId, isTest).First(&task).Error
	return &task, err
}

// ReserveVideoTask atomically reserves both user and token quota before making
// the upstream request. Video requests must not use the deferred batch updater.
func ReserveVideoTask(task *VideoTask) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if !task.IsTest && task.Quota > 0 {
			result := tx.Model(&User{}).Where("id = ? AND quota >= ?", task.UserId, task.Quota).
				Update("quota", gorm.Expr("quota - ?", task.Quota))
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return errors.New("用户额度不足")
			}
			result = tx.Model(&Token{}).Where("id = ? AND user_id = ? AND (unlimited_quota = ? OR remain_quota >= ?)", task.TokenId, task.UserId, true, task.Quota).
				Updates(map[string]interface{}{
					"remain_quota": gorm.Expr("CASE WHEN unlimited_quota THEN remain_quota ELSE remain_quota - ? END", task.Quota),
					"used_quota":   gorm.Expr("used_quota + ?", task.Quota),
				})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected != 1 {
				return errors.New("令牌额度不足")
			}
		}
		return tx.Create(task).Error
	})
}

func AcceptVideoTask(task *VideoTask, upstreamId string) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&VideoTask{}).Where("id = ?", task.Id).Updates(map[string]interface{}{"upstream_id": upstreamId, "accepted": true}).Error; err != nil {
			return err
		}
		if task.IsTest {
			return nil
		}
		if err := tx.Model(&User{}).Where("id = ?", task.UserId).Updates(map[string]interface{}{
			"used_quota": gorm.Expr("used_quota + ?", task.Quota), "request_count": gorm.Expr("request_count + 1"),
		}).Error; err != nil {
			return err
		}
		return tx.Model(&Channel{}).Where("id = ?", task.ChannelId).Update("used_quota", gorm.Expr("used_quota + ?", task.Quota)).Error
	})
}

func RefreshVideoQuota(ctx context.Context, task *VideoTask) error {
	if task.IsTest || !common.RedisEnabled {
		return nil
	}
	if _, err := fetchAndUpdateUserQuota(ctx, task.UserId); err != nil {
		return err
	}
	token, err := GetTokenById(task.TokenId)
	if err != nil {
		return err
	}
	return common.RedisDel(fmt.Sprintf("token:%s", token.Key))
}

// RefundVideoTask is idempotent, including when multiple clients observe a
// failed job concurrently. Failed asynchronous jobs are refunded when queried.
func RefundVideoTask(task *VideoTask) (bool, error) {
	refunded := false
	err := DB.Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&VideoTask{}).Where("id = ? AND refunded = ?", task.Id, false).Update("refunded", true)
		if result.Error != nil || result.RowsAffected == 0 {
			return result.Error
		}
		refunded = true
		if task.IsTest {
			return nil
		}
		updates := map[string]interface{}{"quota": gorm.Expr("quota + ?", task.Quota)}
		if task.Accepted {
			updates["used_quota"] = gorm.Expr("used_quota - ?", task.Quota)
		}
		if err := tx.Model(&User{}).Where("id = ?", task.UserId).Updates(updates).Error; err != nil {
			return err
		}
		if err := tx.Model(&Token{}).Where("id = ?", task.TokenId).Updates(map[string]interface{}{
			"remain_quota": gorm.Expr("CASE WHEN unlimited_quota THEN remain_quota ELSE remain_quota + ? END", task.Quota),
			"used_quota":   gorm.Expr("used_quota - ?", task.Quota),
		}).Error; err != nil {
			return err
		}
		if task.Accepted {
			return tx.Model(&Channel{}).Where("id = ?", task.ChannelId).Update("used_quota", gorm.Expr("used_quota - ?", task.Quota)).Error
		}
		return nil
	})
	return refunded && err == nil, err
}
