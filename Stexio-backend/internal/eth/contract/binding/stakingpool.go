// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package binding

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// StakingpoolMetaData contains all meta data concerning the Stakingpool contract.
var StakingpoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_stakeToken\",\"type\":\"address\"},{\"internalType\":\"contractStakingPoolManager\",\"name\":\"_manager\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_poolWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minDepositAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_unstakeLockedBlocks\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"ClaimReward\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lastRewardBlock\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"accRewardPerShare\",\"type\":\"uint256\"}],\"name\":\"PoolUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"RequestUnstake\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"accRewardPerShare\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimReward\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastRewardBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"manager\",\"outputs\":[{\"internalType\":\"contractStakingPoolManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minDepositAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"requestUnstake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeToken\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalStaked\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unstakeLockedBlocks\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"updatePool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"userInfo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rewardDebt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"pendingUnstake\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"unstakeBlock\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// StakingpoolABI is the input ABI used to generate the binding from.
// Deprecated: Use StakingpoolMetaData.ABI instead.
var StakingpoolABI = StakingpoolMetaData.ABI

// Stakingpool is an auto generated Go binding around an Ethereum contract.
type Stakingpool struct {
	StakingpoolCaller     // Read-only binding to the contract
	StakingpoolTransactor // Write-only binding to the contract
	StakingpoolFilterer   // Log filterer for contract events
}

// StakingpoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type StakingpoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StakingpoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StakingpoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StakingpoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StakingpoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StakingpoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StakingpoolSession struct {
	Contract     *Stakingpool      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// StakingpoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StakingpoolCallerSession struct {
	Contract *StakingpoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// StakingpoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StakingpoolTransactorSession struct {
	Contract     *StakingpoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// StakingpoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type StakingpoolRaw struct {
	Contract *Stakingpool // Generic contract binding to access the raw methods on
}

// StakingpoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StakingpoolCallerRaw struct {
	Contract *StakingpoolCaller // Generic read-only contract binding to access the raw methods on
}

// StakingpoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StakingpoolTransactorRaw struct {
	Contract *StakingpoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStakingpool creates a new instance of Stakingpool, bound to a specific deployed contract.
func NewStakingpool(address common.Address, backend bind.ContractBackend) (*Stakingpool, error) {
	contract, err := bindStakingpool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Stakingpool{StakingpoolCaller: StakingpoolCaller{contract: contract}, StakingpoolTransactor: StakingpoolTransactor{contract: contract}, StakingpoolFilterer: StakingpoolFilterer{contract: contract}}, nil
}

// NewStakingpoolCaller creates a new read-only instance of Stakingpool, bound to a specific deployed contract.
func NewStakingpoolCaller(address common.Address, caller bind.ContractCaller) (*StakingpoolCaller, error) {
	contract, err := bindStakingpool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StakingpoolCaller{contract: contract}, nil
}

// NewStakingpoolTransactor creates a new write-only instance of Stakingpool, bound to a specific deployed contract.
func NewStakingpoolTransactor(address common.Address, transactor bind.ContractTransactor) (*StakingpoolTransactor, error) {
	contract, err := bindStakingpool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StakingpoolTransactor{contract: contract}, nil
}

// NewStakingpoolFilterer creates a new log filterer instance of Stakingpool, bound to a specific deployed contract.
func NewStakingpoolFilterer(address common.Address, filterer bind.ContractFilterer) (*StakingpoolFilterer, error) {
	contract, err := bindStakingpool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StakingpoolFilterer{contract: contract}, nil
}

// bindStakingpool binds a generic wrapper to an already deployed contract.
func bindStakingpool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StakingpoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Stakingpool *StakingpoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Stakingpool.Contract.StakingpoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Stakingpool *StakingpoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stakingpool.Contract.StakingpoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Stakingpool *StakingpoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Stakingpool.Contract.StakingpoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Stakingpool *StakingpoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Stakingpool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Stakingpool *StakingpoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stakingpool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Stakingpool *StakingpoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Stakingpool.Contract.contract.Transact(opts, method, params...)
}

// AccRewardPerShare is a free data retrieval call binding the contract method 0x939d6237.
//
// Solidity: function accRewardPerShare() view returns(uint256)
func (_Stakingpool *StakingpoolCaller) AccRewardPerShare(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "accRewardPerShare")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccRewardPerShare is a free data retrieval call binding the contract method 0x939d6237.
//
// Solidity: function accRewardPerShare() view returns(uint256)
func (_Stakingpool *StakingpoolSession) AccRewardPerShare() (*big.Int, error) {
	return _Stakingpool.Contract.AccRewardPerShare(&_Stakingpool.CallOpts)
}

// AccRewardPerShare is a free data retrieval call binding the contract method 0x939d6237.
//
// Solidity: function accRewardPerShare() view returns(uint256)
func (_Stakingpool *StakingpoolCallerSession) AccRewardPerShare() (*big.Int, error) {
	return _Stakingpool.Contract.AccRewardPerShare(&_Stakingpool.CallOpts)
}

// LastRewardBlock is a free data retrieval call binding the contract method 0xa9f8d181.
//
// Solidity: function lastRewardBlock() view returns(uint256)
func (_Stakingpool *StakingpoolCaller) LastRewardBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "lastRewardBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastRewardBlock is a free data retrieval call binding the contract method 0xa9f8d181.
//
// Solidity: function lastRewardBlock() view returns(uint256)
func (_Stakingpool *StakingpoolSession) LastRewardBlock() (*big.Int, error) {
	return _Stakingpool.Contract.LastRewardBlock(&_Stakingpool.CallOpts)
}

// LastRewardBlock is a free data retrieval call binding the contract method 0xa9f8d181.
//
// Solidity: function lastRewardBlock() view returns(uint256)
func (_Stakingpool *StakingpoolCallerSession) LastRewardBlock() (*big.Int, error) {
	return _Stakingpool.Contract.LastRewardBlock(&_Stakingpool.CallOpts)
}

// Manager is a free data retrieval call binding the contract method 0x481c6a75.
//
// Solidity: function manager() view returns(address)
func (_Stakingpool *StakingpoolCaller) Manager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "manager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Manager is a free data retrieval call binding the contract method 0x481c6a75.
//
// Solidity: function manager() view returns(address)
func (_Stakingpool *StakingpoolSession) Manager() (common.Address, error) {
	return _Stakingpool.Contract.Manager(&_Stakingpool.CallOpts)
}

// Manager is a free data retrieval call binding the contract method 0x481c6a75.
//
// Solidity: function manager() view returns(address)
func (_Stakingpool *StakingpoolCallerSession) Manager() (common.Address, error) {
	return _Stakingpool.Contract.Manager(&_Stakingpool.CallOpts)
}

// MinDepositAmount is a free data retrieval call binding the contract method 0x645006ca.
//
// Solidity: function minDepositAmount() view returns(uint256)
func (_Stakingpool *StakingpoolCaller) MinDepositAmount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "minDepositAmount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinDepositAmount is a free data retrieval call binding the contract method 0x645006ca.
//
// Solidity: function minDepositAmount() view returns(uint256)
func (_Stakingpool *StakingpoolSession) MinDepositAmount() (*big.Int, error) {
	return _Stakingpool.Contract.MinDepositAmount(&_Stakingpool.CallOpts)
}

// MinDepositAmount is a free data retrieval call binding the contract method 0x645006ca.
//
// Solidity: function minDepositAmount() view returns(uint256)
func (_Stakingpool *StakingpoolCallerSession) MinDepositAmount() (*big.Int, error) {
	return _Stakingpool.Contract.MinDepositAmount(&_Stakingpool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Stakingpool *StakingpoolCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Stakingpool *StakingpoolSession) Paused() (bool, error) {
	return _Stakingpool.Contract.Paused(&_Stakingpool.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Stakingpool *StakingpoolCallerSession) Paused() (bool, error) {
	return _Stakingpool.Contract.Paused(&_Stakingpool.CallOpts)
}

// PoolWeight is a free data retrieval call binding the contract method 0x971fe56b.
//
// Solidity: function poolWeight() view returns(uint256)
func (_Stakingpool *StakingpoolCaller) PoolWeight(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "poolWeight")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolWeight is a free data retrieval call binding the contract method 0x971fe56b.
//
// Solidity: function poolWeight() view returns(uint256)
func (_Stakingpool *StakingpoolSession) PoolWeight() (*big.Int, error) {
	return _Stakingpool.Contract.PoolWeight(&_Stakingpool.CallOpts)
}

// PoolWeight is a free data retrieval call binding the contract method 0x971fe56b.
//
// Solidity: function poolWeight() view returns(uint256)
func (_Stakingpool *StakingpoolCallerSession) PoolWeight() (*big.Int, error) {
	return _Stakingpool.Contract.PoolWeight(&_Stakingpool.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_Stakingpool *StakingpoolCaller) StakeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "stakeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_Stakingpool *StakingpoolSession) StakeToken() (common.Address, error) {
	return _Stakingpool.Contract.StakeToken(&_Stakingpool.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_Stakingpool *StakingpoolCallerSession) StakeToken() (common.Address, error) {
	return _Stakingpool.Contract.StakeToken(&_Stakingpool.CallOpts)
}

// TotalStaked is a free data retrieval call binding the contract method 0x817b1cd2.
//
// Solidity: function totalStaked() view returns(uint256)
func (_Stakingpool *StakingpoolCaller) TotalStaked(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "totalStaked")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalStaked is a free data retrieval call binding the contract method 0x817b1cd2.
//
// Solidity: function totalStaked() view returns(uint256)
func (_Stakingpool *StakingpoolSession) TotalStaked() (*big.Int, error) {
	return _Stakingpool.Contract.TotalStaked(&_Stakingpool.CallOpts)
}

// TotalStaked is a free data retrieval call binding the contract method 0x817b1cd2.
//
// Solidity: function totalStaked() view returns(uint256)
func (_Stakingpool *StakingpoolCallerSession) TotalStaked() (*big.Int, error) {
	return _Stakingpool.Contract.TotalStaked(&_Stakingpool.CallOpts)
}

// UnstakeLockedBlocks is a free data retrieval call binding the contract method 0x886f792c.
//
// Solidity: function unstakeLockedBlocks() view returns(uint256)
func (_Stakingpool *StakingpoolCaller) UnstakeLockedBlocks(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "unstakeLockedBlocks")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UnstakeLockedBlocks is a free data retrieval call binding the contract method 0x886f792c.
//
// Solidity: function unstakeLockedBlocks() view returns(uint256)
func (_Stakingpool *StakingpoolSession) UnstakeLockedBlocks() (*big.Int, error) {
	return _Stakingpool.Contract.UnstakeLockedBlocks(&_Stakingpool.CallOpts)
}

// UnstakeLockedBlocks is a free data retrieval call binding the contract method 0x886f792c.
//
// Solidity: function unstakeLockedBlocks() view returns(uint256)
func (_Stakingpool *StakingpoolCallerSession) UnstakeLockedBlocks() (*big.Int, error) {
	return _Stakingpool.Contract.UnstakeLockedBlocks(&_Stakingpool.CallOpts)
}

// UserInfo is a free data retrieval call binding the contract method 0x1959a002.
//
// Solidity: function userInfo(address ) view returns(uint256 amount, uint256 rewardDebt, uint256 pendingUnstake, uint256 unstakeBlock)
func (_Stakingpool *StakingpoolCaller) UserInfo(opts *bind.CallOpts, arg0 common.Address) (struct {
	Amount         *big.Int
	RewardDebt     *big.Int
	PendingUnstake *big.Int
	UnstakeBlock   *big.Int
}, error) {
	var out []interface{}
	err := _Stakingpool.contract.Call(opts, &out, "userInfo", arg0)

	outstruct := new(struct {
		Amount         *big.Int
		RewardDebt     *big.Int
		PendingUnstake *big.Int
		UnstakeBlock   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Amount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.RewardDebt = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.PendingUnstake = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.UnstakeBlock = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// UserInfo is a free data retrieval call binding the contract method 0x1959a002.
//
// Solidity: function userInfo(address ) view returns(uint256 amount, uint256 rewardDebt, uint256 pendingUnstake, uint256 unstakeBlock)
func (_Stakingpool *StakingpoolSession) UserInfo(arg0 common.Address) (struct {
	Amount         *big.Int
	RewardDebt     *big.Int
	PendingUnstake *big.Int
	UnstakeBlock   *big.Int
}, error) {
	return _Stakingpool.Contract.UserInfo(&_Stakingpool.CallOpts, arg0)
}

// UserInfo is a free data retrieval call binding the contract method 0x1959a002.
//
// Solidity: function userInfo(address ) view returns(uint256 amount, uint256 rewardDebt, uint256 pendingUnstake, uint256 unstakeBlock)
func (_Stakingpool *StakingpoolCallerSession) UserInfo(arg0 common.Address) (struct {
	Amount         *big.Int
	RewardDebt     *big.Int
	PendingUnstake *big.Int
	UnstakeBlock   *big.Int
}, error) {
	return _Stakingpool.Contract.UserInfo(&_Stakingpool.CallOpts, arg0)
}

// ClaimReward is a paid mutator transaction binding the contract method 0xb88a802f.
//
// Solidity: function claimReward() returns()
func (_Stakingpool *StakingpoolTransactor) ClaimReward(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stakingpool.contract.Transact(opts, "claimReward")
}

// ClaimReward is a paid mutator transaction binding the contract method 0xb88a802f.
//
// Solidity: function claimReward() returns()
func (_Stakingpool *StakingpoolSession) ClaimReward() (*types.Transaction, error) {
	return _Stakingpool.Contract.ClaimReward(&_Stakingpool.TransactOpts)
}

// ClaimReward is a paid mutator transaction binding the contract method 0xb88a802f.
//
// Solidity: function claimReward() returns()
func (_Stakingpool *StakingpoolTransactorSession) ClaimReward() (*types.Transaction, error) {
	return _Stakingpool.Contract.ClaimReward(&_Stakingpool.TransactOpts)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_Stakingpool *StakingpoolTransactor) Deposit(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Stakingpool.contract.Transact(opts, "deposit", amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_Stakingpool *StakingpoolSession) Deposit(amount *big.Int) (*types.Transaction, error) {
	return _Stakingpool.Contract.Deposit(&_Stakingpool.TransactOpts, amount)
}

// Deposit is a paid mutator transaction binding the contract method 0xb6b55f25.
//
// Solidity: function deposit(uint256 amount) returns()
func (_Stakingpool *StakingpoolTransactorSession) Deposit(amount *big.Int) (*types.Transaction, error) {
	return _Stakingpool.Contract.Deposit(&_Stakingpool.TransactOpts, amount)
}

// RequestUnstake is a paid mutator transaction binding the contract method 0x23095721.
//
// Solidity: function requestUnstake(uint256 amount) returns()
func (_Stakingpool *StakingpoolTransactor) RequestUnstake(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Stakingpool.contract.Transact(opts, "requestUnstake", amount)
}

// RequestUnstake is a paid mutator transaction binding the contract method 0x23095721.
//
// Solidity: function requestUnstake(uint256 amount) returns()
func (_Stakingpool *StakingpoolSession) RequestUnstake(amount *big.Int) (*types.Transaction, error) {
	return _Stakingpool.Contract.RequestUnstake(&_Stakingpool.TransactOpts, amount)
}

// RequestUnstake is a paid mutator transaction binding the contract method 0x23095721.
//
// Solidity: function requestUnstake(uint256 amount) returns()
func (_Stakingpool *StakingpoolTransactorSession) RequestUnstake(amount *big.Int) (*types.Transaction, error) {
	return _Stakingpool.Contract.RequestUnstake(&_Stakingpool.TransactOpts, amount)
}

// UpdatePool is a paid mutator transaction binding the contract method 0xe3161ddd.
//
// Solidity: function updatePool() returns()
func (_Stakingpool *StakingpoolTransactor) UpdatePool(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stakingpool.contract.Transact(opts, "updatePool")
}

// UpdatePool is a paid mutator transaction binding the contract method 0xe3161ddd.
//
// Solidity: function updatePool() returns()
func (_Stakingpool *StakingpoolSession) UpdatePool() (*types.Transaction, error) {
	return _Stakingpool.Contract.UpdatePool(&_Stakingpool.TransactOpts)
}

// UpdatePool is a paid mutator transaction binding the contract method 0xe3161ddd.
//
// Solidity: function updatePool() returns()
func (_Stakingpool *StakingpoolTransactorSession) UpdatePool() (*types.Transaction, error) {
	return _Stakingpool.Contract.UpdatePool(&_Stakingpool.TransactOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_Stakingpool *StakingpoolTransactor) Withdraw(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stakingpool.contract.Transact(opts, "withdraw")
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_Stakingpool *StakingpoolSession) Withdraw() (*types.Transaction, error) {
	return _Stakingpool.Contract.Withdraw(&_Stakingpool.TransactOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_Stakingpool *StakingpoolTransactorSession) Withdraw() (*types.Transaction, error) {
	return _Stakingpool.Contract.Withdraw(&_Stakingpool.TransactOpts)
}

// StakingpoolClaimRewardIterator is returned from FilterClaimReward and is used to iterate over the raw logs and unpacked data for ClaimReward events raised by the Stakingpool contract.
type StakingpoolClaimRewardIterator struct {
	Event *StakingpoolClaimReward // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *StakingpoolClaimRewardIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolClaimReward)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(StakingpoolClaimReward)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *StakingpoolClaimRewardIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolClaimRewardIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolClaimReward represents a ClaimReward event raised by the Stakingpool contract.
type StakingpoolClaimReward struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterClaimReward is a free log retrieval operation binding the contract event 0xba8de60c3403ec381d1d484652ea1980e3c3e56359195c92525bff4ce47ad98e.
//
// Solidity: event ClaimReward(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) FilterClaimReward(opts *bind.FilterOpts, user []common.Address) (*StakingpoolClaimRewardIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Stakingpool.contract.FilterLogs(opts, "ClaimReward", userRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolClaimRewardIterator{contract: _Stakingpool.contract, event: "ClaimReward", logs: logs, sub: sub}, nil
}

// WatchClaimReward is a free log subscription operation binding the contract event 0xba8de60c3403ec381d1d484652ea1980e3c3e56359195c92525bff4ce47ad98e.
//
// Solidity: event ClaimReward(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) WatchClaimReward(opts *bind.WatchOpts, sink chan<- *StakingpoolClaimReward, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Stakingpool.contract.WatchLogs(opts, "ClaimReward", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolClaimReward)
				if err := _Stakingpool.contract.UnpackLog(event, "ClaimReward", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseClaimReward is a log parse operation binding the contract event 0xba8de60c3403ec381d1d484652ea1980e3c3e56359195c92525bff4ce47ad98e.
//
// Solidity: event ClaimReward(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) ParseClaimReward(log types.Log) (*StakingpoolClaimReward, error) {
	event := new(StakingpoolClaimReward)
	if err := _Stakingpool.contract.UnpackLog(event, "ClaimReward", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the Stakingpool contract.
type StakingpoolDepositIterator struct {
	Event *StakingpoolDeposit // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *StakingpoolDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolDeposit)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(StakingpoolDeposit)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *StakingpoolDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolDeposit represents a Deposit event raised by the Stakingpool contract.
type StakingpoolDeposit struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0xe1fffcc4923d04b559f4d29a8bfc6cda04eb5b0d3c460751c2402c5c5cc9109c.
//
// Solidity: event Deposit(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) FilterDeposit(opts *bind.FilterOpts, user []common.Address) (*StakingpoolDepositIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Stakingpool.contract.FilterLogs(opts, "Deposit", userRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolDepositIterator{contract: _Stakingpool.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0xe1fffcc4923d04b559f4d29a8bfc6cda04eb5b0d3c460751c2402c5c5cc9109c.
//
// Solidity: event Deposit(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *StakingpoolDeposit, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Stakingpool.contract.WatchLogs(opts, "Deposit", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolDeposit)
				if err := _Stakingpool.contract.UnpackLog(event, "Deposit", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDeposit is a log parse operation binding the contract event 0xe1fffcc4923d04b559f4d29a8bfc6cda04eb5b0d3c460751c2402c5c5cc9109c.
//
// Solidity: event Deposit(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) ParseDeposit(log types.Log) (*StakingpoolDeposit, error) {
	event := new(StakingpoolDeposit)
	if err := _Stakingpool.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Stakingpool contract.
type StakingpoolPausedIterator struct {
	Event *StakingpoolPaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *StakingpoolPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolPaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(StakingpoolPaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *StakingpoolPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolPaused represents a Paused event raised by the Stakingpool contract.
type StakingpoolPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Stakingpool *StakingpoolFilterer) FilterPaused(opts *bind.FilterOpts) (*StakingpoolPausedIterator, error) {

	logs, sub, err := _Stakingpool.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &StakingpoolPausedIterator{contract: _Stakingpool.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Stakingpool *StakingpoolFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *StakingpoolPaused) (event.Subscription, error) {

	logs, sub, err := _Stakingpool.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolPaused)
				if err := _Stakingpool.contract.UnpackLog(event, "Paused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Stakingpool *StakingpoolFilterer) ParsePaused(log types.Log) (*StakingpoolPaused, error) {
	event := new(StakingpoolPaused)
	if err := _Stakingpool.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolPoolUpdatedIterator is returned from FilterPoolUpdated and is used to iterate over the raw logs and unpacked data for PoolUpdated events raised by the Stakingpool contract.
type StakingpoolPoolUpdatedIterator struct {
	Event *StakingpoolPoolUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *StakingpoolPoolUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolPoolUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(StakingpoolPoolUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *StakingpoolPoolUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolPoolUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolPoolUpdated represents a PoolUpdated event raised by the Stakingpool contract.
type StakingpoolPoolUpdated struct {
	LastRewardBlock   *big.Int
	AccRewardPerShare *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterPoolUpdated is a free log retrieval operation binding the contract event 0x7fa9647ec1cc14e3822b46d05a2b9d4e019bde8875c0088c46b6503d71bf1722.
//
// Solidity: event PoolUpdated(uint256 lastRewardBlock, uint256 accRewardPerShare)
func (_Stakingpool *StakingpoolFilterer) FilterPoolUpdated(opts *bind.FilterOpts) (*StakingpoolPoolUpdatedIterator, error) {

	logs, sub, err := _Stakingpool.contract.FilterLogs(opts, "PoolUpdated")
	if err != nil {
		return nil, err
	}
	return &StakingpoolPoolUpdatedIterator{contract: _Stakingpool.contract, event: "PoolUpdated", logs: logs, sub: sub}, nil
}

// WatchPoolUpdated is a free log subscription operation binding the contract event 0x7fa9647ec1cc14e3822b46d05a2b9d4e019bde8875c0088c46b6503d71bf1722.
//
// Solidity: event PoolUpdated(uint256 lastRewardBlock, uint256 accRewardPerShare)
func (_Stakingpool *StakingpoolFilterer) WatchPoolUpdated(opts *bind.WatchOpts, sink chan<- *StakingpoolPoolUpdated) (event.Subscription, error) {

	logs, sub, err := _Stakingpool.contract.WatchLogs(opts, "PoolUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolPoolUpdated)
				if err := _Stakingpool.contract.UnpackLog(event, "PoolUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePoolUpdated is a log parse operation binding the contract event 0x7fa9647ec1cc14e3822b46d05a2b9d4e019bde8875c0088c46b6503d71bf1722.
//
// Solidity: event PoolUpdated(uint256 lastRewardBlock, uint256 accRewardPerShare)
func (_Stakingpool *StakingpoolFilterer) ParsePoolUpdated(log types.Log) (*StakingpoolPoolUpdated, error) {
	event := new(StakingpoolPoolUpdated)
	if err := _Stakingpool.contract.UnpackLog(event, "PoolUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolRequestUnstakeIterator is returned from FilterRequestUnstake and is used to iterate over the raw logs and unpacked data for RequestUnstake events raised by the Stakingpool contract.
type StakingpoolRequestUnstakeIterator struct {
	Event *StakingpoolRequestUnstake // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *StakingpoolRequestUnstakeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolRequestUnstake)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(StakingpoolRequestUnstake)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *StakingpoolRequestUnstakeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolRequestUnstakeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolRequestUnstake represents a RequestUnstake event raised by the Stakingpool contract.
type StakingpoolRequestUnstake struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRequestUnstake is a free log retrieval operation binding the contract event 0x4dc53348f72f413fae8abef5bcca774d65cfb89737cabe42ec856c2412e281d6.
//
// Solidity: event RequestUnstake(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) FilterRequestUnstake(opts *bind.FilterOpts, user []common.Address) (*StakingpoolRequestUnstakeIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Stakingpool.contract.FilterLogs(opts, "RequestUnstake", userRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolRequestUnstakeIterator{contract: _Stakingpool.contract, event: "RequestUnstake", logs: logs, sub: sub}, nil
}

// WatchRequestUnstake is a free log subscription operation binding the contract event 0x4dc53348f72f413fae8abef5bcca774d65cfb89737cabe42ec856c2412e281d6.
//
// Solidity: event RequestUnstake(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) WatchRequestUnstake(opts *bind.WatchOpts, sink chan<- *StakingpoolRequestUnstake, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Stakingpool.contract.WatchLogs(opts, "RequestUnstake", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolRequestUnstake)
				if err := _Stakingpool.contract.UnpackLog(event, "RequestUnstake", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRequestUnstake is a log parse operation binding the contract event 0x4dc53348f72f413fae8abef5bcca774d65cfb89737cabe42ec856c2412e281d6.
//
// Solidity: event RequestUnstake(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) ParseRequestUnstake(log types.Log) (*StakingpoolRequestUnstake, error) {
	event := new(StakingpoolRequestUnstake)
	if err := _Stakingpool.contract.UnpackLog(event, "RequestUnstake", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Stakingpool contract.
type StakingpoolUnpausedIterator struct {
	Event *StakingpoolUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *StakingpoolUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(StakingpoolUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *StakingpoolUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolUnpaused represents a Unpaused event raised by the Stakingpool contract.
type StakingpoolUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Stakingpool *StakingpoolFilterer) FilterUnpaused(opts *bind.FilterOpts) (*StakingpoolUnpausedIterator, error) {

	logs, sub, err := _Stakingpool.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &StakingpoolUnpausedIterator{contract: _Stakingpool.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Stakingpool *StakingpoolFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *StakingpoolUnpaused) (event.Subscription, error) {

	logs, sub, err := _Stakingpool.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolUnpaused)
				if err := _Stakingpool.contract.UnpackLog(event, "Unpaused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Stakingpool *StakingpoolFilterer) ParseUnpaused(log types.Log) (*StakingpoolUnpaused, error) {
	event := new(StakingpoolUnpaused)
	if err := _Stakingpool.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the Stakingpool contract.
type StakingpoolWithdrawIterator struct {
	Event *StakingpoolWithdraw // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *StakingpoolWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolWithdraw)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(StakingpoolWithdraw)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *StakingpoolWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolWithdraw represents a Withdraw event raised by the Stakingpool contract.
type StakingpoolWithdraw struct {
	User   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0x884edad9ce6fa2440d8a54cc123490eb96d2768479d49ff9c7366125a9424364.
//
// Solidity: event Withdraw(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) FilterWithdraw(opts *bind.FilterOpts, user []common.Address) (*StakingpoolWithdrawIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Stakingpool.contract.FilterLogs(opts, "Withdraw", userRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolWithdrawIterator{contract: _Stakingpool.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0x884edad9ce6fa2440d8a54cc123490eb96d2768479d49ff9c7366125a9424364.
//
// Solidity: event Withdraw(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *StakingpoolWithdraw, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _Stakingpool.contract.WatchLogs(opts, "Withdraw", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolWithdraw)
				if err := _Stakingpool.contract.UnpackLog(event, "Withdraw", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdraw is a log parse operation binding the contract event 0x884edad9ce6fa2440d8a54cc123490eb96d2768479d49ff9c7366125a9424364.
//
// Solidity: event Withdraw(address indexed user, uint256 amount)
func (_Stakingpool *StakingpoolFilterer) ParseWithdraw(log types.Log) (*StakingpoolWithdraw, error) {
	event := new(StakingpoolWithdraw)
	if err := _Stakingpool.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
