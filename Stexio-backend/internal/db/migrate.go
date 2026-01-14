package db

import "log"

// AutoMigrate 只用于 local / dev 环境
func AutoMigrate(models ...interface{}) {
	if DB == nil {
		log.Fatal("db not initialized")
	}

	if err := DB.AutoMigrate(models...); err != nil {
		log.Fatalf("auto migrate failed: %v", err)
	}
}
