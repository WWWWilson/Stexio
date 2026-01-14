package service

import (
	"Stexio-backend/internal/db"
	"encoding/json"
	"fmt"
	"time"
)


type PoolStatsCache struct {
	TVL       string `json:"tvl"`
	Weight    string `json:"weight"`
	UpdatedAt int64  `json:"updated_at"`
}

func SetPoolStats(pool, tvl, weight string) {
	key := fmt.Sprintf("stexio:pool:stats:%s", pool)

	data, _ := json.Marshal(PoolStatsCache{
		TVL:       tvl,
		Weight:    weight,
		UpdatedAt: time.Now().Unix(),
	})

	db.Redis.Set(
		db.Ctx,
		key,
		data,
		10*time.Second,
	)
}