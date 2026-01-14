package api

import (
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/model"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func GetUserOverview(c *gin.Context) {
	user := c.Param("address")

	key := fmt.Sprintf("stexio:user:overview:%s", user)
	val, err := db.Redis.Get(db.Ctx, key).Result()
	if err == nil {
		c.Data(200, "application/json", []byte(val))
		return
	}

	overview,_ := buildUserOverview(user)
	db.Redis.Set(db.Ctx, key, overview, 15*time.Second)

	c.JSON(200, overview)
}

func GetUserStakes(c *gin.Context) {
	user := c.Param("address")

	var records []model.StakeRecord
	db.DB.Where("user = ?", user).
		Order("created_at desc").
		Find(&records)

	c.JSON(200, records)
}

func GetUserRewards(c *gin.Context) {
	user := c.Param("address")

	var records []model.RewardRecord
	db.DB.Where("user = ?", user).
		Order("created_at desc").
		Find(&records)

	c.JSON(200, records)
}

// BuildUserOverview 根据用户地址构建概览信息
func buildUserOverview(user string) (*model.UserOverview, error) {
	// 查询用户所有质押记录
	var stakes []model.StakeRecord
	if err := db.DB.Where("user = ?", user).Find(&stakes).Error; err != nil {
		return nil, err
	}

	// 查询用户所有奖励记录
	var rewards []model.RewardRecord
	if err := db.DB.Where("user = ?", user).Find(&rewards).Error; err != nil {
		return nil, err
	}

	totalStake := 0.0
	poolsMap := make(map[string]struct{})

	for _, s := range stakes {
		// Amount 是字符串，需要转换为 float64
		a, err := strconv.ParseFloat(s.Amount, 64)
		if err != nil {
			continue
		}
		totalStake += a
		poolsMap[s.Pool] = struct{}{}
	}

	totalReward := 0.0
	for _, r := range rewards {
		a, err := strconv.ParseFloat(r.Amount, 64)
		if err != nil {
			continue
		}
		totalReward += a
	}

	// 构建池子列表
	pools := make([]string, 0, len(poolsMap))
	for p := range poolsMap {
		pools = append(pools, p)
	}

	return &model.UserOverview{
		User:        user,
		TotalStake:  totalStake,
		TotalReward: totalReward,
		Pools:       pools,
	}, nil
}