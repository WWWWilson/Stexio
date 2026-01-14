package api

import (
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/model"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

func GetPools(c *gin.Context) {
	var result []model.Pool
		// 1. 先从数据库拿所有池子地址（事实源）
	var pools []model.Pool
	if err := db.DB.Find(&pools).Error; err != nil {
		c.JSON(500, gin.H{"error": "failed to query pools"})
		return
	}

	for _, pool := range pools {
		key := fmt.Sprintf("stexio:pool:%s", pool.PoolAddress)

		// 2. 先查 Redis
		val, err := db.Redis.Get(db.Ctx, key).Result()
		if err == nil {
			var cached model.Pool
			if err := json.Unmarshal([]byte(val), &cached); err == nil {
				result = append(result, cached)
				continue
			}
		}

		// 3. Redis 没有 → 用 DB 的 pool
		result = append(result, pool)

		// 4. 写回 Redis
		bytes, _ := json.Marshal(pool)
		db.Redis.Set(db.Ctx, key, bytes, 5*time.Minute)
	}

	c.JSON(200, result)
}

func GetPool(c *gin.Context) {
	pool := c.Param("pool")
	fmt.Println("GetPool: ",pool)
	key := fmt.Sprintf("stexio:pool:stats:%s", pool)
	val, err := db.Redis.Get(db.Ctx, key).Result()
	fmt.Println("GetPool Redis: ",val)
	if err == nil {
		c.Data(200, "application/json", []byte(val))
		return
	}

	// fallback
	data,_ := loadPoolFromDB(pool)
	bytes, _ := json.Marshal(data)
	db.Redis.Set(db.Ctx, key, bytes, 5*time.Minute)
	c.JSON(200, data)
}

func loadPoolFromDB(poolAddress string) (*model.Pool, error) {
	var pool model.Pool
	err := db.DB.Where("pool_address = ?", poolAddress).First(&pool).Error
	if err != nil {
		return nil, err
	}
	fmt.Println("loadPoolFromDB: ",&pool)
	return &pool, nil
}