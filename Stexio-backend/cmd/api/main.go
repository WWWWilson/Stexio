package main

import (
	"Stexio-backend/internal/api"
	"Stexio-backend/internal/config"
	"Stexio-backend/internal/db"
	"log"

	"github.com/joho/godotenv"
)

func main() {
	// 1. 配置
	err := godotenv.Load()
    if err != nil {
        log.Println("No .env file found, relying on system environment variables")
    }
	config.InitContracts()
	config.Load()

	// 2. DB & Redis
	db.Init(config.Cfg.MySQLDSN)
	db.InitRedis(
		config.Cfg.RedisAddr,
		"",
		config.Cfg.RedisDB,
	)

	// 3. 启动 HTTP 服务
	r := api.SetupRouter()

	log.Println("api server started on", config.Cfg.APIListenAddr)
	if err := r.Run(config.Cfg.APIListenAddr); err != nil {
		log.Fatal(err)
	}
}
