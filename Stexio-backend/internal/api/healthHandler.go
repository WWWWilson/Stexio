package api

import (
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/model"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

//服务活着
//数据库可用
//链同步没有卡死
func Health(c *gin.Context) {
	status := "ok"

	if err := dbHealth(); err != nil {
		status = "degraded"
	}

	lastBlock := getLastSyncedBlock()
	if lastBlock == 0 {
		status = "degraded"
	}

	c.JSON(200, gin.H{
		"status":          status,
		"db":              "ok",
		"lastSyncedBlock": lastBlock,
		"now":             time.Now().Unix(),
	})
}

func dbHealth() error {
	sqlDB, err := db.DB.DB()
	if err != nil {
		return err
	}
	return sqlDB.Ping()
}

func getLastSyncedBlock() uint64 {
	var s model.ChainSyncStatus
	err := db.DB.Order("last_synced_block desc").First(&s).Error
	fmt.Println("getLastSyncedBlock: ",s.LastSyncedBlock)
	if err != nil {
		return 0
	}
	return s.LastSyncedBlock
}