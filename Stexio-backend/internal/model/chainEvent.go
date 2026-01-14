package model

import (
	"time"

	"gorm.io/datatypes"
)

type ChainEvent struct {
	ID              uint64         `gorm:"primaryKey"`
	ChainID         uint64          `gorm:"not null"`
	ContractAddress string         `gorm:"size:42;not null"`
	EventName       string         `gorm:"size:128;not null"`
	TxHash          string         `gorm:"size:66;uniqueIndex:uniq_tx_log;not null"`
	LogIndex        uint           `gorm:"uniqueIndex:uniq_tx_log;not null"`
	BlockNumber     uint64         `gorm:"not null"`
	BlockHash       string         `gorm:"size:66;not null"`
	Payload         datatypes.JSON `gorm:"type:jsonb"` // PostgreSQL 用 jsonb，MySQL 用 JSON
	CreatedAt       time.Time
	UpdatedAt       time.Time
}