package syncer

import (
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/eth"
	"Stexio-backend/internal/model"
	"context"
	"log"
	"math/big"

	"gorm.io/gorm"
)

func DetectReorg(block uint64) bool {
	var e model.ChainEvent
	err := db.DB.Where("block_number = ?", block).
		Order("id desc").
		First(&e).Error

	if err != nil {
        if err == gorm.ErrRecordNotFound {
            // 数据库还没有同步到这个区块，属于正常情况
            log.Printf("DetectReorg: no record for block %d yet", block)
        } else {
            log.Printf("DetectReorg: db error querying block %d: %v", block, err)
        }
        return false
    }

	 // 获取链上区块信息
	b, err := eth.Client.BlockByNumber(
		context.Background(),
		big.NewInt(int64(block)),
	)
	if err != nil {
        log.Printf("DetectReorg: failed to fetch block %d from RPC: %v", block, err)
        return false
    }

	// 检测数据库记录与链上 hash 是否一致
    if e.BlockHash != b.Hash().Hex() {
        log.Printf("DetectReorg: block %d mismatch, db hash=%s chain hash=%s", block, e.BlockHash, b.Hash().Hex())
        return true
    }


	return false
}

func RollbackFrom(block uint64) {
	db.DB.Where("block_number >= ?", block).
		Delete(&model.ChainEvent{})

	db.DB.Where("last_synced_block >= ?", block).
		Update("last_synced_block", block-1)
}