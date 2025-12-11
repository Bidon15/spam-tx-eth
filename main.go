package main

import (
	"context"
	"fmt"
	"math/big"
	"os"
	"time"

	"github.com/Bidon15/spam-tx-eth/manager"
	"github.com/ethereum/go-ethereum/params"
)

func main() {
	fmt.Println("Starting ETH Spam Tool...")

	cfg, err := LoadConfig("config.toml")
	if err != nil {
		fmt.Printf("Error loading config: %v\n", err)
		os.Exit(1)
	}

	// Parse amount
	amount := new(big.Int)
	amountFloat, _, err := new(big.Float).Parse(cfg.Spam.Amount, 10)
	if err == nil {
		// Convert eth to wei
		wei := new(big.Float).Mul(amountFloat, big.NewFloat(params.Ether))
		wei.Int(amount)
	} else {
		fmt.Println("Invalid amount in config, defaulting to 0")
	}

	spamConf := manager.SpamConfig{
		TPS:           cfg.Spam.TPS,
		Duration:      cfg.Spam.Duration,
		Amount:        amount,
		PayloadSizeKB: cfg.Spam.PayloadSizeKB,
		GasMultiplier: cfg.Spam.GasMultiplier,
	}

	mgr, err := manager.NewManager(cfg.Network.RPCURL, cfg.Accounts.MasterKey, cfg.Accounts.Count, spamConf)
	if err != nil {
		fmt.Printf("Error creating manager: %v\n", err)
		os.Exit(1)
	}
	defer mgr.Close()

	ctx := context.Background()

	fmt.Println("Funding worker accounts...")
	if err := mgr.FundAccounts(ctx); err != nil {
		fmt.Printf("Error funding accounts: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Starting spam attack!\nTPS: %d\nDuration: %ds\nAmount: %s ETH\n", cfg.Spam.TPS, cfg.Spam.Duration, cfg.Spam.Amount)

	// Run for duration
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(cfg.Spam.Duration)*time.Second)
	defer cancel()

	report, err := mgr.StartSpam(timeoutCtx)
	if err != nil {
		fmt.Printf("Error during spam: %v\n", err)
	}

	// Print config summary
	fmt.Println("\n--- Spam Report ---")
	fmt.Printf("Duration: %s\n", report.EndTime.Sub(report.StartTime))
	fmt.Printf("Total TXs Sent: %d\n", report.TotalTxsSent)
	fmt.Printf("Total Errors: %d\n", report.TotalErrors)

	actualTPS := float64(report.TotalTxsSent) / report.EndTime.Sub(report.StartTime).Seconds()
	fmt.Printf("Actual TPS: %.2f\n", actualTPS)
}
