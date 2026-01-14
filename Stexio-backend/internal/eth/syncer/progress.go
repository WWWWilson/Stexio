package syncer

import (
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/model"
	"errors"
	"log"

	"gorm.io/gorm"
)

func GetLastSynced(chainID uint64, contract string,name string) uint64 {
	var s model.ChainSyncStatus
	err := db.DB.Where(
		"chain_id = ? AND contract_address = ?",
		chainID, contract,
	).First(&s).Error
	
	if err == nil {
		return s.LastSyncedBlock
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		log.Println("-----gorm.ErrRecordNotFound: ",gorm.ErrRecordNotFound)
		// 表中没有记录 → 返回 env 中的部署区块
		switch name {
		case "StakingPool":
			return 10026685
		case "StakingPoolManager":
			return 10026660
		default:
			// 没有匹配的合约，默认返回 0
			return 0
		}
	}

	// 其他数据库错误直接 panic 或日志报错
	log.Fatalf("GetLastSynced DB error: %v", err)
	return 0
}

func UpdateLastSynced(chainID uint64, contract string, block uint64) error{
	var s model.ChainSyncStatus
	err := db.DB.
		Where("chain_id = ? AND contract_address = ?", chainID, contract).
		First(&s).Error


		if err == nil {
		// 已存在 → 更新
		return db.DB.Model(&s).
			Update("last_synced_block", block).
			Error
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// 不存在 → 创建
		return db.DB.Create(&model.ChainSyncStatus{
			ChainID:         chainID,
			ContractAddress: contract,
			LastSyncedBlock: block,
		}).Error
	}
		return err


}