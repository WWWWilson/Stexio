package model

import (
	"time"
)

// RewardRecord 记录用户的奖励信息
type RewardRecord struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	User      string    `gorm:"index;not null" json:"user"`   // 用户地址或ID
	Pool      string    `gorm:"not null" json:"pool"`         // 池子名称
	Amount    string    `gorm:"not null" json:"amount"`       // 奖励数量
	Status    string    `gorm:"default:'pending'" json:"status"` // 奖励状态
	CreatedAt time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}
