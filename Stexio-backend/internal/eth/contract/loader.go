package contract

import (
	"bytes"
	"log"
	"os"

	gethAbi "github.com/ethereum/go-ethereum/accounts/abi"
)

func mustLoadABI(path string) gethAbi.ABI {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("failed to read abi file %s: %v", path, err)
	}

	parsed, err := gethAbi.JSON(bytes.NewReader(data))
	if err != nil {
		log.Fatalf("failed to parse abi %s: %v", path, err)
	}

	return parsed
}