package model

type ChainSyncStatus struct {
	ID              uint64 `json:"id gorm:"primaryKey"`
	ChainID         uint64  `json:"chain_id gorm:"uniqueIndex:uniq_sync"`
	ContractAddress string `json:"contract_address gorm:"size:42;uniqueIndex:uniq_sync"`
	LastSyncedBlock uint64
}