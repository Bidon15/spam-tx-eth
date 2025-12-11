package main

import (
	"github.com/BurntSushi/toml"
)

type Config struct {
	Network  NetworkConfig
	Spam     SpamConfig
	Accounts AccountConfig
}

type NetworkConfig struct {
	RPCURL string `toml:"rpc_url"`
}

type SpamConfig struct {
	TPS           int     `toml:"tps"`
	Duration      int     `toml:"duration_seconds"`     // in seconds
	Amount        string  `toml:"amount_eth"`           // Amount to spam per tx
	PayloadSizeKB int     `toml:"payload_size_kb"`      // Size of data payload in KB
	GasMultiplier float64 `toml:"gas_price_multiplier"` // Multiplier for gas price (e.g. 1.5 for 50% more)
}

type AccountConfig struct {
	Count     int    `toml:"count"`
	MasterKey string `toml:"master_private_key"`
}

func LoadConfig(path string) (*Config, error) {
	var cfg Config
	_, err := toml.DecodeFile(path, &cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}
