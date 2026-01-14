package syncer

import (
	"Stexio-backend/internal/eth"
	"context"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func FetchLogs(
	contract common.Address,
	from, to uint64,
) ([]types.Log, error) {

	query := ethereum.FilterQuery{
		FromBlock: big.NewInt(int64(10026000)),
		ToBlock:   big.NewInt(int64(to)),
		Addresses: []common.Address{contract},
	}
log.Println("FetchLogs",query)
	return eth.Client.FilterLogs(context.Background(), query)
}