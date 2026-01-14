package syncer

import (
	"Stexio-backend/internal/config"
	"Stexio-backend/internal/db"
	"Stexio-backend/internal/eth"
	"Stexio-backend/internal/eth/contract"
	"context"
	"errors"
	"log"
	"time"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

const (
    Confirmations uint64 = 12
    BatchSize     uint64 = 1000
)

func RunForever() {
	log.Println("[Indexer] started")

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			err := SyncOnce()
			if err != nil {
				log.Println("[Indexer] sync error:", err)
			}
		}
	}
}


func SyncOnce() error {
	if !db.AcquireIndexerLock() {
		return nil
	}
	defer db.ReleaseIndexerLock()
	latest, err := eth.Client.BlockNumber(context.Background())
	log.Println("latest BlockNumber",latest)
	if err != nil {
		return err
	}
	if latest <= Confirmations {
		return errors.New("chain not ready")
	}

	safeBlock := latest - Confirmations

	// 4️⃣ 遍历所有合约
	for _, c := range config.Cfg.Contracts {
		addr := common.HexToAddress(c.Address)

		 var contractABI abi.ABI

    switch c.Name {
    case "StakingPool":
        contractABI = contract.StakingPoolABI
    case "StakingPoolManager":
        contractABI = contract.StakingPoolManagerABI
    default:
        continue
	}

		// 4.1 读取同步进度
		last := GetLastSynced(
			config.Cfg.ChainID,
			c.Address,
			c.Name,
		)
		log.Println("GetLastSynced: ",last)
		if last >= safeBlock {
			continue
		}

		from := last + 1
		to := min(from+BatchSize-1, safeBlock)

		// 1️⃣ Reorg 检测
		if DetectReorg(from) {
			RollbackFrom(from)
			return nil
		}

		// 2️⃣ 拉取 logs
		logs, err := FetchLogs(addr, from, to)
		if err != nil {
			return err
		}
		log.Println("FetchLogs ",logs)

		// 3️⃣ 解码 + 落库
		SaveLogs(
			config.Cfg.ChainID,
			c.Address,
			logs,
			&contractABI,
		)
		log.Println("解码 + 落库 ")

		// 4️⃣ 更新进度
		UpdateLastSynced(
			config.Cfg.ChainID,
			c.Address,
			to,
		)
		log.Println("更新进度UpdateLastSynced:")
	}

	return nil
}