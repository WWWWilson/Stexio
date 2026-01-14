package model

import (
	"time"
)

type StakeRecord struct {
	ID     uint   `gorm:"primaryKey" json:"id"`
	User   string `gorm:"index;not null" json:"user"`   // 用户地址或ID
	Pool   string `gorm:"not null" json:"pool"`         // 池子名称
	Amount string `gorm:"not null" json:"amount"`       // 质押数量
	Block  uint64 `gorm:"not null" json:"block"`        // 区块高度
	TxHash string `gorm:"index;not null" json:"tx_hash"` // 交易哈希
}

type Pool struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	PoolAddress        string    `gorm:"type:varchar(42);uniqueIndex;not null" json:"pool_address"`  // 池子地址
	Weight      string     `gorm:"not null" json:"weight"`            // 质押量
	TotalStaked float64   `gorm:"default:0" json:"total_staked"`     // 总质押量
	CreatedAt   time.Time `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime" json:"updated_at"`
}