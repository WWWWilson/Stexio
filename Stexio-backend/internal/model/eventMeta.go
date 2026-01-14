package model

import (
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type EventHandler func(
	log types.Log,
	event abi.Event,
	args map[string]interface{},
) error

type EventMeta struct {
	Name    string
	Address common.Address
	ABI     abi.ABI
	Topic   common.Hash
	Handler EventHandler
}