package syncer

import (
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/eth/ethutils"
	"Stexio-backend/internal/model"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"gorm.io/gorm/clause"
)

func SaveLogs(chainID uint64, contract string, logs []types.Log, contractAbi *abi.ABI) {
	for _, l := range logs {
		eventName := ethutils.DecodeEventName(contractAbi,l)
		log.Println("SaveLogs: ",eventName)
		if eventName == "Unknown" {
			continue
		}else if eventName == "Deposit"{
			//model.StakeRecord 保存这个表，逻辑同"PoolAdded"

		}else if eventName == "PoolAdded"{
			HandlePoolAdded(l,contractAbi)
		}else if eventName == "ClaimReward"{
			//model.RewardRecord 保存这个表，逻辑同"PoolAdded"
		}
		
		db.DB.Clauses(clause.OnConflict{
			DoNothing: true,
		}).Create(&model.ChainEvent{
			ChainID:         chainID,
			ContractAddress: contract,
			EventName:       eventName,
			TxHash:          l.TxHash.Hex(),
			LogIndex:        l.Index,
			BlockNumber:     l.BlockNumber,
			BlockHash:       l.BlockHash.Hex(),
			Payload:         ethutils.DecodePayload(l),
		})
	}
}

func HandlePoolAdded(l types.Log, contractAbi *abi.ABI) error {
    type PoolAdded struct {
        Weight *big.Int
    }
    var e PoolAdded

    // 解码非 indexed 参数
    if err := contractAbi.UnpackIntoInterface(&e, "PoolAdded", l.Data); err != nil {
        return err
    }
	log.Println("-----UnpackIntoInterface: ",e)

    // Indexed 参数
    if len(l.Topics) < 2 {
        return fmt.Errorf("missing topic1 for pool address")
    }
    poolAddress := common.HexToAddress(l.Topics[1].Hex())

    // 保存数据库
    p := model.Pool{
        PoolAddress: poolAddress.Hex(),
        Weight:      e.Weight.String(),
    }

    return db.DB.Clauses(clause.OnConflict{
        Columns:   []clause.Column{{Name: "pool_address"}},
        DoUpdates: clause.AssignmentColumns([]string{"weight", "updated_at"}),
    }).Create(&p).Error
}





