package contract

import "github.com/ethereum/go-ethereum/accounts/abi"

// 全局只读（线程安全）
var StakingPoolManagerABI abi.ABI
var StakingPoolABI abi.ABI

func Load() {
	StakingPoolManagerABI = mustLoadABI(
		"internal/eth/contract/abi/contracts_manager_StakingPoolManager_sol_StakingPoolManager.abi",
	)
	StakingPoolABI = mustLoadABI(
		"internal/eth/contract/abi/contracts_pool_StakingPool_sol_StakingPool.abi",
	)
}