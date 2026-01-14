package main

import (
	"Stexio-backend/internal/api"
	"Stexio-backend/internal/config"
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/eth"
	"Stexio-backend/internal/eth/contract"
	"Stexio-backend/internal/eth/syncer"
	"Stexio-backend/internal/model"
	"fmt"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	// 1. 加载配置
	  err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found, relying on system environment variables")
    }
	config.InitContracts()
	config.Load()
	// 2. 初始化数据库（必须）
	db.Init(config.Cfg.MySQLDSN)
	db.InitRedis(
		config.Cfg.RedisAddr,
		"",
		config.Cfg.RedisDB,
	)
	fmt.Println("MySQL 连接成功！")

	// AutoMigrate 建议只在 dev / migrate 工具中
	if config.Cfg.Env == "local" {
		db.AutoMigrate(
			&model.ChainSyncStatus{},
			&model.ChainEvent{},
			&model.StakeRecord{},
			&model.RewardRecord{},
			&model.Pool{},
		)
	}
		// 3. 初始化 ETH RPC（仅 indexer 需要）
	if err := eth.Init(config.Cfg.RPC); err != nil {
		log.Fatalf("eth init failed: %v", err)
	}

	// 4. 加载 ABI
	contract.Load()

	// 6. 启动索引（阻塞）
	log.Println("indexer started")
	syncer.RunForever()
	r := api.SetupRouter()
	r.Run(":8080")
	log.Println("indexer starte end")
}
