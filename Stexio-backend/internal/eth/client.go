package eth

import (
	"log"

	"github.com/ethereum/go-ethereum/ethclient"
)

var Client *ethclient.Client

func Init(rpc string) (error){
	c, err := ethclient.Dial(rpc)
	if err != nil {
		log.Fatal(err)
		return err
	}
	Client = c
	return nil
}