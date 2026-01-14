package service

import (
	"Stexio-backend/internal/db"
	"encoding/json"
	"fmt"
	"time"
)

type UserStakeCache struct {
	Staked        string `json:"staked"`
	PendingReward string `json:"pending_reward"`
	UpdatedAt     int64  `json:"updated_at"`
}

func SetUserStakeCache(user, pool, staked, pending string) {
	key := fmt.Sprintf(
		"stexio:user:stake:%s:%s",
		user, pool,
	)

	data, _ := json.Marshal(UserStakeCache{
		Staked:        staked,
		PendingReward: pending,
		UpdatedAt:     time.Now().Unix(),
	})

	db.Redis.Set(
		db.Ctx,
		key,
		data,
		20*time.Second,
	)
}