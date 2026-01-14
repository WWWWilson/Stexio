package config

import (
	"log"
	"os"
	"strconv"

	"github.com/ethereum/go-ethereum/common"
)

type ContractConfig struct {
	Address string
	Name    string
}


type Config struct {
	Env string // 环境: "dev", "prod", "test"

	// ===== Chain =====
	RPC          string
	ChainID      uint64
	StartBlock   int
	ManagerAddr  common.Address
	StakingPoolAddr common.Address
	Contracts []ContractConfig

	// ===== Database =====
	MySQLDSN string

	// ===== Redis =====
	RedisAddr     string
	RedisDB       int

	// ===== API =====
	APIListenAddr string
}

var Cfg Config

func Load() {
	Cfg = Config{
		Env:      mustGetEnv("APP_ENV"),
		RPC:        mustGetEnv("SEPOLIA_ETH_RPC"),
		MySQLDSN:  mustGetEnv("MYSQL_DSN"),
		ChainID:   11155111,
		StartBlock:  mustGetUint64("INDEXER_START_BLOCK"),
		ManagerAddr: mustGetAddress("STAKING_POOL_MANAGER_ADDR"),
		Contracts: cc,
		RedisAddr:     mustGetEnv("REDIS_ADDR"), 
		RedisDB:        mustGetUint64("REDIS_DB"),
		APIListenAddr:mustGetEnv("API_LISTEN_ADDR"),
	}

	if Cfg.RPC == "" || Cfg.MySQLDSN == "" {
		log.Fatal("missing config")
	}
}

var cc []ContractConfig

func InitContracts() {
    cc = []ContractConfig{
       {
		Name:    "StakingPool",
		Address: os.Getenv("STAKING_POOL_ADDR"),
	},
	{
		Name:    "StakingPoolManager",
		Address: os.Getenv("STAKING_POOL_MANAGER_ADDR"),
	},
    }
}


func mustGetEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Fatalf("missing required env: %s", key)
	}
	return val
}

func mustGetUint64(key string) int {
	val := mustGetEnv(key)
	v, err := strconv.ParseInt(val, 10,0)
	if err != nil {
		log.Fatalf("invalid uint64 %s=%s", key, val)
	}
	return int(v)
}

func mustGetAddress(key string) common.Address {
	val := mustGetEnv(key)
	if !common.IsHexAddress(val) {
		log.Fatalf("invalid ethereum address %s=%s", key, val)
	}
	return common.HexToAddress(val)
}


