package model

import "time"

type IndexState struct {
	ID        uint `gorm:"primaryKey"`
	LastBlock uint64
	UpdatedAt time.Time
}