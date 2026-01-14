package model

type UserOverview struct {
	User        string   `json:"user"`
	TotalStake  float64  `json:"total_stake"`
	TotalReward float64  `json:"total_reward"`
	Pools       []string `json:"pools"`
}