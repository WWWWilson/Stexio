package api

import (
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/model"
	"fmt"

	"github.com/gin-gonic/gin"
)

func GetUserStake(c *gin.Context) {
	user := c.Param("user")
	pool := c.Param("pool")

	key := fmt.Sprintf(
		"stexio:user:stake:%s:%s",
		user, pool,
	)

	val, err := db.Redis.Get(db.Ctx, key).Result()
	if err == nil {
		c.Data(200, "application/json", []byte(val))
		return
	}

	// fallback → MySQL
	data,_ := loadUserStakeFromDB(user, pool)
	c.JSON(200, data)
}

func loadUserStakeFromDB(user string, pool string) (*model.StakeRecord, error) {
	var stake model.StakeRecord
	err := db.DB.Where("user = ? AND pool = ?", user, pool).First(&stake).Error
	if err != nil {
		return nil, err
	}
	return &stake, nil
}