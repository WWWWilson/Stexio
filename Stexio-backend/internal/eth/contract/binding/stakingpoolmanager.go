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

// StakingpoolmanagerMetaData contains all meta data concerning the Stakingpoolmanager contract.
var StakingpoolmanagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"ERC1967InvalidImplementation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ERC1967NonPayable\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UUPSUnauthorizedCallContext\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"slot\",\"type\":\"bytes32\"}],\"name\":\"UUPSUnsupportedProxiableUUID\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"ManagerPaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"}],\"name\":\"ManagerUnpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"weight\",\"type\":\"uint256\"}],\"name\":\"PoolAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldWeight\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newWeight\",\"type\":\"uint256\"}],\"name\":\"PoolWeightUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"RewardMinted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MINTER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"OPERATOR_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"UPGRADE_INTERFACE_VERSION\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"weight\",\"type\":\"uint256\"}],\"name\":\"addPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"rewardToken_\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isPool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"pools\",\"type\":\"address[]\"}],\"name\":\"massUpdatePools\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"mintReward\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"poolWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"callerConfirmation\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rewardPerBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rewardToken\",\"outputs\":[{\"internalType\":\"contractSXOToken\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"newWeight\",\"type\":\"uint256\"}],\"name\":\"setPoolWeight\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"setRewardPerBlock\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalPoolWeight\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"}]",
}

// StakingpoolmanagerABI is the input ABI used to generate the binding from.
// Deprecated: Use StakingpoolmanagerMetaData.ABI instead.
var StakingpoolmanagerABI = StakingpoolmanagerMetaData.ABI

// Stakingpoolmanager is an auto generated Go binding around an Ethereum contract.
type Stakingpoolmanager struct {
	StakingpoolmanagerCaller     // Read-only binding to the contract
	StakingpoolmanagerTransactor // Write-only binding to the contract
	StakingpoolmanagerFilterer   // Log filterer for contract events
}

// StakingpoolmanagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type StakingpoolmanagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StakingpoolmanagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StakingpoolmanagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StakingpoolmanagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StakingpoolmanagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StakingpoolmanagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StakingpoolmanagerSession struct {
	Contract     *Stakingpoolmanager // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// StakingpoolmanagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StakingpoolmanagerCallerSession struct {
	Contract *StakingpoolmanagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// StakingpoolmanagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StakingpoolmanagerTransactorSession struct {
	Contract     *StakingpoolmanagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// StakingpoolmanagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type StakingpoolmanagerRaw struct {
	Contract *Stakingpoolmanager // Generic contract binding to access the raw methods on
}

// StakingpoolmanagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StakingpoolmanagerCallerRaw struct {
	Contract *StakingpoolmanagerCaller // Generic read-only contract binding to access the raw methods on
}

// StakingpoolmanagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StakingpoolmanagerTransactorRaw struct {
	Contract *StakingpoolmanagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStakingpoolmanager creates a new instance of Stakingpoolmanager, bound to a specific deployed contract.
func NewStakingpoolmanager(address common.Address, backend bind.ContractBackend) (*Stakingpoolmanager, error) {
	contract, err := bindStakingpoolmanager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Stakingpoolmanager{StakingpoolmanagerCaller: StakingpoolmanagerCaller{contract: contract}, StakingpoolmanagerTransactor: StakingpoolmanagerTransactor{contract: contract}, StakingpoolmanagerFilterer: StakingpoolmanagerFilterer{contract: contract}}, nil
}

// NewStakingpoolmanagerCaller creates a new read-only instance of Stakingpoolmanager, bound to a specific deployed contract.
func NewStakingpoolmanagerCaller(address common.Address, caller bind.ContractCaller) (*StakingpoolmanagerCaller, error) {
	contract, err := bindStakingpoolmanager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerCaller{contract: contract}, nil
}

// NewStakingpoolmanagerTransactor creates a new write-only instance of Stakingpoolmanager, bound to a specific deployed contract.
func NewStakingpoolmanagerTransactor(address common.Address, transactor bind.ContractTransactor) (*StakingpoolmanagerTransactor, error) {
	contract, err := bindStakingpoolmanager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerTransactor{contract: contract}, nil
}

// NewStakingpoolmanagerFilterer creates a new log filterer instance of Stakingpoolmanager, bound to a specific deployed contract.
func NewStakingpoolmanagerFilterer(address common.Address, filterer bind.ContractFilterer) (*StakingpoolmanagerFilterer, error) {
	contract, err := bindStakingpoolmanager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerFilterer{contract: contract}, nil
}

// bindStakingpoolmanager binds a generic wrapper to an already deployed contract.
func bindStakingpoolmanager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StakingpoolmanagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Stakingpoolmanager *StakingpoolmanagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Stakingpoolmanager.Contract.StakingpoolmanagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Stakingpoolmanager *StakingpoolmanagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.StakingpoolmanagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Stakingpoolmanager *StakingpoolmanagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.StakingpoolmanagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Stakingpoolmanager *StakingpoolmanagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Stakingpoolmanager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Stakingpoolmanager *StakingpoolmanagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Stakingpoolmanager *StakingpoolmanagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Stakingpoolmanager.Contract.DEFAULTADMINROLE(&_Stakingpoolmanager.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _Stakingpoolmanager.Contract.DEFAULTADMINROLE(&_Stakingpoolmanager.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) MINTERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "MINTER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerSession) MINTERROLE() ([32]byte, error) {
	return _Stakingpoolmanager.Contract.MINTERROLE(&_Stakingpoolmanager.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) MINTERROLE() ([32]byte, error) {
	return _Stakingpoolmanager.Contract.MINTERROLE(&_Stakingpoolmanager.CallOpts)
}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) OPERATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "OPERATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerSession) OPERATORROLE() ([32]byte, error) {
	return _Stakingpoolmanager.Contract.OPERATORROLE(&_Stakingpoolmanager.CallOpts)
}

// OPERATORROLE is a free data retrieval call binding the contract method 0xf5b541a6.
//
// Solidity: function OPERATOR_ROLE() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) OPERATORROLE() ([32]byte, error) {
	return _Stakingpoolmanager.Contract.OPERATORROLE(&_Stakingpoolmanager.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Stakingpoolmanager *StakingpoolmanagerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _Stakingpoolmanager.Contract.UPGRADEINTERFACEVERSION(&_Stakingpoolmanager.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _Stakingpoolmanager.Contract.UPGRADEINTERFACEVERSION(&_Stakingpoolmanager.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Stakingpoolmanager.Contract.GetRoleAdmin(&_Stakingpoolmanager.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _Stakingpoolmanager.Contract.GetRoleAdmin(&_Stakingpoolmanager.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Stakingpoolmanager.Contract.HasRole(&_Stakingpoolmanager.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _Stakingpoolmanager.Contract.HasRole(&_Stakingpoolmanager.CallOpts, role, account)
}

// IsPool is a free data retrieval call binding the contract method 0x5b16ebb7.
//
// Solidity: function isPool(address ) view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) IsPool(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "isPool", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPool is a free data retrieval call binding the contract method 0x5b16ebb7.
//
// Solidity: function isPool(address ) view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerSession) IsPool(arg0 common.Address) (bool, error) {
	return _Stakingpoolmanager.Contract.IsPool(&_Stakingpoolmanager.CallOpts, arg0)
}

// IsPool is a free data retrieval call binding the contract method 0x5b16ebb7.
//
// Solidity: function isPool(address ) view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) IsPool(arg0 common.Address) (bool, error) {
	return _Stakingpoolmanager.Contract.IsPool(&_Stakingpoolmanager.CallOpts, arg0)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerSession) Paused() (bool, error) {
	return _Stakingpoolmanager.Contract.Paused(&_Stakingpoolmanager.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) Paused() (bool, error) {
	return _Stakingpoolmanager.Contract.Paused(&_Stakingpoolmanager.CallOpts)
}

// PoolWeight is a free data retrieval call binding the contract method 0x8b5e608b.
//
// Solidity: function poolWeight(address ) view returns(uint256)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) PoolWeight(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "poolWeight", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolWeight is a free data retrieval call binding the contract method 0x8b5e608b.
//
// Solidity: function poolWeight(address ) view returns(uint256)
func (_Stakingpoolmanager *StakingpoolmanagerSession) PoolWeight(arg0 common.Address) (*big.Int, error) {
	return _Stakingpoolmanager.Contract.PoolWeight(&_Stakingpoolmanager.CallOpts, arg0)
}

// PoolWeight is a free data retrieval call binding the contract method 0x8b5e608b.
//
// Solidity: function poolWeight(address ) view returns(uint256)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) PoolWeight(arg0 common.Address) (*big.Int, error) {
	return _Stakingpoolmanager.Contract.PoolWeight(&_Stakingpoolmanager.CallOpts, arg0)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerSession) ProxiableUUID() ([32]byte, error) {
	return _Stakingpoolmanager.Contract.ProxiableUUID(&_Stakingpoolmanager.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) ProxiableUUID() ([32]byte, error) {
	return _Stakingpoolmanager.Contract.ProxiableUUID(&_Stakingpoolmanager.CallOpts)
}

// RewardPerBlock is a free data retrieval call binding the contract method 0x8ae39cac.
//
// Solidity: function rewardPerBlock() view returns(uint256)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) RewardPerBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "rewardPerBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RewardPerBlock is a free data retrieval call binding the contract method 0x8ae39cac.
//
// Solidity: function rewardPerBlock() view returns(uint256)
func (_Stakingpoolmanager *StakingpoolmanagerSession) RewardPerBlock() (*big.Int, error) {
	return _Stakingpoolmanager.Contract.RewardPerBlock(&_Stakingpoolmanager.CallOpts)
}

// RewardPerBlock is a free data retrieval call binding the contract method 0x8ae39cac.
//
// Solidity: function rewardPerBlock() view returns(uint256)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) RewardPerBlock() (*big.Int, error) {
	return _Stakingpoolmanager.Contract.RewardPerBlock(&_Stakingpoolmanager.CallOpts)
}

// RewardToken is a free data retrieval call binding the contract method 0xf7c618c1.
//
// Solidity: function rewardToken() view returns(address)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) RewardToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "rewardToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RewardToken is a free data retrieval call binding the contract method 0xf7c618c1.
//
// Solidity: function rewardToken() view returns(address)
func (_Stakingpoolmanager *StakingpoolmanagerSession) RewardToken() (common.Address, error) {
	return _Stakingpoolmanager.Contract.RewardToken(&_Stakingpoolmanager.CallOpts)
}

// RewardToken is a free data retrieval call binding the contract method 0xf7c618c1.
//
// Solidity: function rewardToken() view returns(address)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) RewardToken() (common.Address, error) {
	return _Stakingpoolmanager.Contract.RewardToken(&_Stakingpoolmanager.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Stakingpoolmanager.Contract.SupportsInterface(&_Stakingpoolmanager.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _Stakingpoolmanager.Contract.SupportsInterface(&_Stakingpoolmanager.CallOpts, interfaceId)
}

// TotalPoolWeight is a free data retrieval call binding the contract method 0x02559004.
//
// Solidity: function totalPoolWeight() view returns(uint256)
func (_Stakingpoolmanager *StakingpoolmanagerCaller) TotalPoolWeight(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Stakingpoolmanager.contract.Call(opts, &out, "totalPoolWeight")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalPoolWeight is a free data retrieval call binding the contract method 0x02559004.
//
// Solidity: function totalPoolWeight() view returns(uint256)
func (_Stakingpoolmanager *StakingpoolmanagerSession) TotalPoolWeight() (*big.Int, error) {
	return _Stakingpoolmanager.Contract.TotalPoolWeight(&_Stakingpoolmanager.CallOpts)
}

// TotalPoolWeight is a free data retrieval call binding the contract method 0x02559004.
//
// Solidity: function totalPoolWeight() view returns(uint256)
func (_Stakingpoolmanager *StakingpoolmanagerCallerSession) TotalPoolWeight() (*big.Int, error) {
	return _Stakingpoolmanager.Contract.TotalPoolWeight(&_Stakingpoolmanager.CallOpts)
}

// AddPool is a paid mutator transaction binding the contract method 0x32a9caba.
//
// Solidity: function addPool(address pool, uint256 weight) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) AddPool(opts *bind.TransactOpts, pool common.Address, weight *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "addPool", pool, weight)
}

// AddPool is a paid mutator transaction binding the contract method 0x32a9caba.
//
// Solidity: function addPool(address pool, uint256 weight) returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) AddPool(pool common.Address, weight *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.AddPool(&_Stakingpoolmanager.TransactOpts, pool, weight)
}

// AddPool is a paid mutator transaction binding the contract method 0x32a9caba.
//
// Solidity: function addPool(address pool, uint256 weight) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) AddPool(pool common.Address, weight *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.AddPool(&_Stakingpoolmanager.TransactOpts, pool, weight)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.GrantRole(&_Stakingpoolmanager.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.GrantRole(&_Stakingpoolmanager.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address rewardToken_) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) Initialize(opts *bind.TransactOpts, rewardToken_ common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "initialize", rewardToken_)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address rewardToken_) returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) Initialize(rewardToken_ common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.Initialize(&_Stakingpoolmanager.TransactOpts, rewardToken_)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address rewardToken_) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) Initialize(rewardToken_ common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.Initialize(&_Stakingpoolmanager.TransactOpts, rewardToken_)
}

// MassUpdatePools is a paid mutator transaction binding the contract method 0x39eaed29.
//
// Solidity: function massUpdatePools(address[] pools) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) MassUpdatePools(opts *bind.TransactOpts, pools []common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "massUpdatePools", pools)
}

// MassUpdatePools is a paid mutator transaction binding the contract method 0x39eaed29.
//
// Solidity: function massUpdatePools(address[] pools) returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) MassUpdatePools(pools []common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.MassUpdatePools(&_Stakingpoolmanager.TransactOpts, pools)
}

// MassUpdatePools is a paid mutator transaction binding the contract method 0x39eaed29.
//
// Solidity: function massUpdatePools(address[] pools) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) MassUpdatePools(pools []common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.MassUpdatePools(&_Stakingpoolmanager.TransactOpts, pools)
}

// MintReward is a paid mutator transaction binding the contract method 0x9a49090e.
//
// Solidity: function mintReward(address to, uint256 amount) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) MintReward(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "mintReward", to, amount)
}

// MintReward is a paid mutator transaction binding the contract method 0x9a49090e.
//
// Solidity: function mintReward(address to, uint256 amount) returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) MintReward(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.MintReward(&_Stakingpoolmanager.TransactOpts, to, amount)
}

// MintReward is a paid mutator transaction binding the contract method 0x9a49090e.
//
// Solidity: function mintReward(address to, uint256 amount) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) MintReward(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.MintReward(&_Stakingpoolmanager.TransactOpts, to, amount)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) Pause() (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.Pause(&_Stakingpoolmanager.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) Pause() (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.Pause(&_Stakingpoolmanager.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.RenounceRole(&_Stakingpoolmanager.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.RenounceRole(&_Stakingpoolmanager.TransactOpts, role, callerConfirmation)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.RevokeRole(&_Stakingpoolmanager.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.RevokeRole(&_Stakingpoolmanager.TransactOpts, role, account)
}

// SetPoolWeight is a paid mutator transaction binding the contract method 0x07ec6c81.
//
// Solidity: function setPoolWeight(address pool, uint256 newWeight) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) SetPoolWeight(opts *bind.TransactOpts, pool common.Address, newWeight *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "setPoolWeight", pool, newWeight)
}

// SetPoolWeight is a paid mutator transaction binding the contract method 0x07ec6c81.
//
// Solidity: function setPoolWeight(address pool, uint256 newWeight) returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) SetPoolWeight(pool common.Address, newWeight *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.SetPoolWeight(&_Stakingpoolmanager.TransactOpts, pool, newWeight)
}

// SetPoolWeight is a paid mutator transaction binding the contract method 0x07ec6c81.
//
// Solidity: function setPoolWeight(address pool, uint256 newWeight) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) SetPoolWeight(pool common.Address, newWeight *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.SetPoolWeight(&_Stakingpoolmanager.TransactOpts, pool, newWeight)
}

// SetRewardPerBlock is a paid mutator transaction binding the contract method 0xbb872b4a.
//
// Solidity: function setRewardPerBlock(uint256 value) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) SetRewardPerBlock(opts *bind.TransactOpts, value *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "setRewardPerBlock", value)
}

// SetRewardPerBlock is a paid mutator transaction binding the contract method 0xbb872b4a.
//
// Solidity: function setRewardPerBlock(uint256 value) returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) SetRewardPerBlock(value *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.SetRewardPerBlock(&_Stakingpoolmanager.TransactOpts, value)
}

// SetRewardPerBlock is a paid mutator transaction binding the contract method 0xbb872b4a.
//
// Solidity: function setRewardPerBlock(uint256 value) returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) SetRewardPerBlock(value *big.Int) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.SetRewardPerBlock(&_Stakingpoolmanager.TransactOpts, value)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) Unpause() (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.Unpause(&_Stakingpoolmanager.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) Unpause() (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.Unpause(&_Stakingpoolmanager.TransactOpts)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Stakingpoolmanager.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Stakingpoolmanager *StakingpoolmanagerSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.UpgradeToAndCall(&_Stakingpoolmanager.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_Stakingpoolmanager *StakingpoolmanagerTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _Stakingpoolmanager.Contract.UpgradeToAndCall(&_Stakingpoolmanager.TransactOpts, newImplementation, data)
}

// StakingpoolmanagerInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerInitializedIterator struct {
	Event *StakingpoolmanagerInitialized // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerInitialized)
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
		it.Event = new(StakingpoolmanagerInitialized)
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
func (it *StakingpoolmanagerInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerInitialized represents a Initialized event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterInitialized(opts *bind.FilterOpts) (*StakingpoolmanagerInitializedIterator, error) {

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerInitializedIterator{contract: _Stakingpoolmanager.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerInitialized) (event.Subscription, error) {

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerInitialized)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParseInitialized(log types.Log) (*StakingpoolmanagerInitialized, error) {
	event := new(StakingpoolmanagerInitialized)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerManagerPausedIterator is returned from FilterManagerPaused and is used to iterate over the raw logs and unpacked data for ManagerPaused events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerManagerPausedIterator struct {
	Event *StakingpoolmanagerManagerPaused // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerManagerPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerManagerPaused)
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
		it.Event = new(StakingpoolmanagerManagerPaused)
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
func (it *StakingpoolmanagerManagerPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerManagerPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerManagerPaused represents a ManagerPaused event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerManagerPaused struct {
	Operator common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterManagerPaused is a free log retrieval operation binding the contract event 0xa54b32e4b3de2f803fba1991059ecf689cf96de6830c5ceabf31f816f7856977.
//
// Solidity: event ManagerPaused(address indexed operator)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterManagerPaused(opts *bind.FilterOpts, operator []common.Address) (*StakingpoolmanagerManagerPausedIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "ManagerPaused", operatorRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerManagerPausedIterator{contract: _Stakingpoolmanager.contract, event: "ManagerPaused", logs: logs, sub: sub}, nil
}

// WatchManagerPaused is a free log subscription operation binding the contract event 0xa54b32e4b3de2f803fba1991059ecf689cf96de6830c5ceabf31f816f7856977.
//
// Solidity: event ManagerPaused(address indexed operator)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchManagerPaused(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerManagerPaused, operator []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "ManagerPaused", operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerManagerPaused)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "ManagerPaused", log); err != nil {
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

// ParseManagerPaused is a log parse operation binding the contract event 0xa54b32e4b3de2f803fba1991059ecf689cf96de6830c5ceabf31f816f7856977.
//
// Solidity: event ManagerPaused(address indexed operator)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParseManagerPaused(log types.Log) (*StakingpoolmanagerManagerPaused, error) {
	event := new(StakingpoolmanagerManagerPaused)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "ManagerPaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerManagerUnpausedIterator is returned from FilterManagerUnpaused and is used to iterate over the raw logs and unpacked data for ManagerUnpaused events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerManagerUnpausedIterator struct {
	Event *StakingpoolmanagerManagerUnpaused // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerManagerUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerManagerUnpaused)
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
		it.Event = new(StakingpoolmanagerManagerUnpaused)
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
func (it *StakingpoolmanagerManagerUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerManagerUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerManagerUnpaused represents a ManagerUnpaused event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerManagerUnpaused struct {
	Operator common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterManagerUnpaused is a free log retrieval operation binding the contract event 0xed8a049c29fdf57f7bbb667b5f7a19b39bccf5280789664cef3a3ecaa8129a48.
//
// Solidity: event ManagerUnpaused(address indexed operator)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterManagerUnpaused(opts *bind.FilterOpts, operator []common.Address) (*StakingpoolmanagerManagerUnpausedIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "ManagerUnpaused", operatorRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerManagerUnpausedIterator{contract: _Stakingpoolmanager.contract, event: "ManagerUnpaused", logs: logs, sub: sub}, nil
}

// WatchManagerUnpaused is a free log subscription operation binding the contract event 0xed8a049c29fdf57f7bbb667b5f7a19b39bccf5280789664cef3a3ecaa8129a48.
//
// Solidity: event ManagerUnpaused(address indexed operator)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchManagerUnpaused(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerManagerUnpaused, operator []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "ManagerUnpaused", operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerManagerUnpaused)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "ManagerUnpaused", log); err != nil {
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

// ParseManagerUnpaused is a log parse operation binding the contract event 0xed8a049c29fdf57f7bbb667b5f7a19b39bccf5280789664cef3a3ecaa8129a48.
//
// Solidity: event ManagerUnpaused(address indexed operator)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParseManagerUnpaused(log types.Log) (*StakingpoolmanagerManagerUnpaused, error) {
	event := new(StakingpoolmanagerManagerUnpaused)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "ManagerUnpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerPausedIterator struct {
	Event *StakingpoolmanagerPaused // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerPaused)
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
		it.Event = new(StakingpoolmanagerPaused)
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
func (it *StakingpoolmanagerPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerPaused represents a Paused event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterPaused(opts *bind.FilterOpts) (*StakingpoolmanagerPausedIterator, error) {

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerPausedIterator{contract: _Stakingpoolmanager.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerPaused) (event.Subscription, error) {

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerPaused)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParsePaused(log types.Log) (*StakingpoolmanagerPaused, error) {
	event := new(StakingpoolmanagerPaused)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerPoolAddedIterator is returned from FilterPoolAdded and is used to iterate over the raw logs and unpacked data for PoolAdded events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerPoolAddedIterator struct {
	Event *StakingpoolmanagerPoolAdded // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerPoolAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerPoolAdded)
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
		it.Event = new(StakingpoolmanagerPoolAdded)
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
func (it *StakingpoolmanagerPoolAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerPoolAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerPoolAdded represents a PoolAdded event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerPoolAdded struct {
	Pool   common.Address
	Weight *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPoolAdded is a free log retrieval operation binding the contract event 0x0c98febfffcec480c66a977e13f14bafdb5199ea9603591a0715b0cabe0c3ae2.
//
// Solidity: event PoolAdded(address indexed pool, uint256 weight)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterPoolAdded(opts *bind.FilterOpts, pool []common.Address) (*StakingpoolmanagerPoolAddedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "PoolAdded", poolRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerPoolAddedIterator{contract: _Stakingpoolmanager.contract, event: "PoolAdded", logs: logs, sub: sub}, nil
}

// WatchPoolAdded is a free log subscription operation binding the contract event 0x0c98febfffcec480c66a977e13f14bafdb5199ea9603591a0715b0cabe0c3ae2.
//
// Solidity: event PoolAdded(address indexed pool, uint256 weight)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchPoolAdded(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerPoolAdded, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "PoolAdded", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerPoolAdded)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "PoolAdded", log); err != nil {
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

// ParsePoolAdded is a log parse operation binding the contract event 0x0c98febfffcec480c66a977e13f14bafdb5199ea9603591a0715b0cabe0c3ae2.
//
// Solidity: event PoolAdded(address indexed pool, uint256 weight)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParsePoolAdded(log types.Log) (*StakingpoolmanagerPoolAdded, error) {
	event := new(StakingpoolmanagerPoolAdded)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "PoolAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerPoolWeightUpdatedIterator is returned from FilterPoolWeightUpdated and is used to iterate over the raw logs and unpacked data for PoolWeightUpdated events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerPoolWeightUpdatedIterator struct {
	Event *StakingpoolmanagerPoolWeightUpdated // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerPoolWeightUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerPoolWeightUpdated)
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
		it.Event = new(StakingpoolmanagerPoolWeightUpdated)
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
func (it *StakingpoolmanagerPoolWeightUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerPoolWeightUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerPoolWeightUpdated represents a PoolWeightUpdated event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerPoolWeightUpdated struct {
	Pool      common.Address
	OldWeight *big.Int
	NewWeight *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPoolWeightUpdated is a free log retrieval operation binding the contract event 0x7867be7f6c0c1c08feaab2b5b255e3a0a97fa6e94e3ba436ed2517b93ae3222e.
//
// Solidity: event PoolWeightUpdated(address indexed pool, uint256 oldWeight, uint256 newWeight)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterPoolWeightUpdated(opts *bind.FilterOpts, pool []common.Address) (*StakingpoolmanagerPoolWeightUpdatedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "PoolWeightUpdated", poolRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerPoolWeightUpdatedIterator{contract: _Stakingpoolmanager.contract, event: "PoolWeightUpdated", logs: logs, sub: sub}, nil
}

// WatchPoolWeightUpdated is a free log subscription operation binding the contract event 0x7867be7f6c0c1c08feaab2b5b255e3a0a97fa6e94e3ba436ed2517b93ae3222e.
//
// Solidity: event PoolWeightUpdated(address indexed pool, uint256 oldWeight, uint256 newWeight)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchPoolWeightUpdated(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerPoolWeightUpdated, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "PoolWeightUpdated", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerPoolWeightUpdated)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "PoolWeightUpdated", log); err != nil {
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

// ParsePoolWeightUpdated is a log parse operation binding the contract event 0x7867be7f6c0c1c08feaab2b5b255e3a0a97fa6e94e3ba436ed2517b93ae3222e.
//
// Solidity: event PoolWeightUpdated(address indexed pool, uint256 oldWeight, uint256 newWeight)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParsePoolWeightUpdated(log types.Log) (*StakingpoolmanagerPoolWeightUpdated, error) {
	event := new(StakingpoolmanagerPoolWeightUpdated)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "PoolWeightUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerRewardMintedIterator is returned from FilterRewardMinted and is used to iterate over the raw logs and unpacked data for RewardMinted events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerRewardMintedIterator struct {
	Event *StakingpoolmanagerRewardMinted // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerRewardMintedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerRewardMinted)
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
		it.Event = new(StakingpoolmanagerRewardMinted)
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
func (it *StakingpoolmanagerRewardMintedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerRewardMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerRewardMinted represents a RewardMinted event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerRewardMinted struct {
	Pool   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRewardMinted is a free log retrieval operation binding the contract event 0xd547e92a29a1ec35058d0ed0f7248d023db327a01edd8d50110f78d3d79ab7d8.
//
// Solidity: event RewardMinted(address indexed pool, address indexed to, uint256 amount)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterRewardMinted(opts *bind.FilterOpts, pool []common.Address, to []common.Address) (*StakingpoolmanagerRewardMintedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "RewardMinted", poolRule, toRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerRewardMintedIterator{contract: _Stakingpoolmanager.contract, event: "RewardMinted", logs: logs, sub: sub}, nil
}

// WatchRewardMinted is a free log subscription operation binding the contract event 0xd547e92a29a1ec35058d0ed0f7248d023db327a01edd8d50110f78d3d79ab7d8.
//
// Solidity: event RewardMinted(address indexed pool, address indexed to, uint256 amount)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchRewardMinted(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerRewardMinted, pool []common.Address, to []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "RewardMinted", poolRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerRewardMinted)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "RewardMinted", log); err != nil {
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

// ParseRewardMinted is a log parse operation binding the contract event 0xd547e92a29a1ec35058d0ed0f7248d023db327a01edd8d50110f78d3d79ab7d8.
//
// Solidity: event RewardMinted(address indexed pool, address indexed to, uint256 amount)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParseRewardMinted(log types.Log) (*StakingpoolmanagerRewardMinted, error) {
	event := new(StakingpoolmanagerRewardMinted)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "RewardMinted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerRoleAdminChangedIterator struct {
	Event *StakingpoolmanagerRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerRoleAdminChanged)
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
		it.Event = new(StakingpoolmanagerRoleAdminChanged)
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
func (it *StakingpoolmanagerRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerRoleAdminChanged represents a RoleAdminChanged event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*StakingpoolmanagerRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerRoleAdminChangedIterator{contract: _Stakingpoolmanager.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerRoleAdminChanged)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParseRoleAdminChanged(log types.Log) (*StakingpoolmanagerRoleAdminChanged, error) {
	event := new(StakingpoolmanagerRoleAdminChanged)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerRoleGrantedIterator struct {
	Event *StakingpoolmanagerRoleGranted // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerRoleGranted)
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
		it.Event = new(StakingpoolmanagerRoleGranted)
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
func (it *StakingpoolmanagerRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerRoleGranted represents a RoleGranted event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*StakingpoolmanagerRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerRoleGrantedIterator{contract: _Stakingpoolmanager.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerRoleGranted)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParseRoleGranted(log types.Log) (*StakingpoolmanagerRoleGranted, error) {
	event := new(StakingpoolmanagerRoleGranted)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerRoleRevokedIterator struct {
	Event *StakingpoolmanagerRoleRevoked // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerRoleRevoked)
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
		it.Event = new(StakingpoolmanagerRoleRevoked)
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
func (it *StakingpoolmanagerRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerRoleRevoked represents a RoleRevoked event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*StakingpoolmanagerRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerRoleRevokedIterator{contract: _Stakingpoolmanager.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerRoleRevoked)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParseRoleRevoked(log types.Log) (*StakingpoolmanagerRoleRevoked, error) {
	event := new(StakingpoolmanagerRoleRevoked)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerUnpausedIterator struct {
	Event *StakingpoolmanagerUnpaused // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerUnpaused)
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
		it.Event = new(StakingpoolmanagerUnpaused)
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
func (it *StakingpoolmanagerUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerUnpaused represents a Unpaused event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterUnpaused(opts *bind.FilterOpts) (*StakingpoolmanagerUnpausedIterator, error) {

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerUnpausedIterator{contract: _Stakingpoolmanager.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerUnpaused) (event.Subscription, error) {

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerUnpaused)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParseUnpaused(log types.Log) (*StakingpoolmanagerUnpaused, error) {
	event := new(StakingpoolmanagerUnpaused)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StakingpoolmanagerUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the Stakingpoolmanager contract.
type StakingpoolmanagerUpgradedIterator struct {
	Event *StakingpoolmanagerUpgraded // Event containing the contract specifics and raw log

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
func (it *StakingpoolmanagerUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StakingpoolmanagerUpgraded)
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
		it.Event = new(StakingpoolmanagerUpgraded)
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
func (it *StakingpoolmanagerUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StakingpoolmanagerUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StakingpoolmanagerUpgraded represents a Upgraded event raised by the Stakingpoolmanager contract.
type StakingpoolmanagerUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*StakingpoolmanagerUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &StakingpoolmanagerUpgradedIterator{contract: _Stakingpoolmanager.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *StakingpoolmanagerUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _Stakingpoolmanager.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StakingpoolmanagerUpgraded)
				if err := _Stakingpoolmanager.contract.UnpackLog(event, "Upgraded", log); err != nil {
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

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_Stakingpoolmanager *StakingpoolmanagerFilterer) ParseUpgraded(log types.Log) (*StakingpoolmanagerUpgraded, error) {
	event := new(StakingpoolmanagerUpgraded)
	if err := _Stakingpoolmanager.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
