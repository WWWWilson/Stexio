package ethutils

import (
	"encoding/json"
	"log"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"
	"gorm.io/datatypes"
)

// DecodeEventName 根据 log 和合约 ABI 返回事件名称
func DecodeEventName(contractAbi *abi.ABI, typeLog types.Log) string {
	if len(typeLog.Topics) == 0 {
		return "Unknown"
	}

	event, err := contractAbi.EventByID(typeLog.Topics[0])
	log.Println("DecodeEventName event ",event.Name)
	if err != nil {
		return "Unknown"
	}

	return event.Name
}

func DecodePayload(log types.Log) datatypes.JSON {
	// 将日志原始数据序列化为 JSON
	data, _ := json.Marshal(log)
	return datatypes.JSON(data)
}

// EventHandler 定义事件处理函数
type EventHandler func(log types.Log, contractAbi *abi.ABI) error


// 通用解析入口
func ParseLogs(logs []types.Log, contractAbi *abi.ABI, handlers map[string]EventHandler) {
    for _, l := range logs {
        if len(l.Topics) == 0 {
            continue
        }

        event, err := contractAbi.EventByID(l.Topics[0])
        if err != nil {
            log.Println("Unknown event:", l.Topics[0].Hex())
            continue
        }

        handler, ok := handlers[event.Name]
        if !ok {
            log.Println("No handler for event:", event.Name)
            continue
        }

        // 调用对应事件处理函数
        if err := handler(l, contractAbi); err != nil {
            log.Println("Failed to handle event", event.Name, "err:", err)
        }
    }
}