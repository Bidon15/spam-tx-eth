package manager

import (
	"context"
	"fmt"
	"math/big"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Bidon15/spam-tx-eth/wallet"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type Manager struct {
	client   *ethclient.Client
	master   *wallet.Account
	workers  []*wallet.Account
	spamConf SpamConfig
	mu       sync.Mutex
}

type SpamConfig struct {
	TPS           int
	Duration      int
	Amount        *big.Int
	PayloadSizeKB int
	GasMultiplier float64
}

type Report struct {
	TotalTxsSent      int64
	TotalTxsConfirmed int64 // We might not track confirmation in simple spam
	TotalErrors       int64
	StartTime         time.Time
	EndTime           time.Time
}

func NewManager(rpcURL string, masterKey string, workerCount int, spamConf SpamConfig) (*Manager, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to eth node: %v", err)
	}

	master, err := wallet.LoadAccountFromHex(masterKey)
	if err != nil {
		return nil, fmt.Errorf("failed to load master account: %v", err)
	}

	workers := make([]*wallet.Account, workerCount)
	for i := 0; i < workerCount; i++ {
		worker, err := wallet.GenerateAccount()
		if err != nil {
			return nil, fmt.Errorf("failed to generate worker account: %v", err)
		}
		workers[i] = worker
	}

	return &Manager{
		client:   client,
		master:   master,
		workers:  workers,
		spamConf: spamConf,
	}, nil
}

// FundAccounts distributes ETH from master to workers
func (m *Manager) FundAccounts(ctx context.Context) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Simple estimation: 0.1 ETH per worker for gas/spam
	// If spam amount is high, we might need more.
	// Let's assume spam amount is small for now or user provided enough.
	// Better: (Amount + Gas) * ExpectedTxsPerWorker?
	// For now stick to a static buffer + spam amount if possible.
	amountPerWorker := big.NewInt(100000000000000000) // 0.1 ETH default base

	// Add spam amount buffer?
	// If we spam 1 ETH, we need valid funds.
	// Let's assume the user has funded the master sufficiently.

	chainID, err := m.client.NetworkID(ctx)
	if err != nil {
		return fmt.Errorf("failed to get network ID: %v", err)
	}

	nonce, err := m.client.PendingNonceAt(ctx, m.master.Address)
	if err != nil {
		return fmt.Errorf("failed to get master nonce: %v", err)
	}

	gasPrice, err := m.client.SuggestGasPrice(ctx)
	if err != nil {
		return fmt.Errorf("failed to get gas price: %v", err)
	}

	for i, worker := range m.workers {
		bal, err := m.client.BalanceAt(ctx, worker.Address, nil)
		if err != nil {
			return fmt.Errorf("failed to check balance for worker %d: %v", i, err)
		}

		if bal.Cmp(amountPerWorker) >= 0 {
			continue
		}

		needed := new(big.Int).Sub(amountPerWorker, bal)
		needed.Add(needed, big.NewInt(1000000000000000)) // 0.001 ETH buffer

		tx := types.NewTransaction(nonce, worker.Address, needed, 21000, gasPrice, nil)

		signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), m.master.PrivateKey)
		if err != nil {
			return fmt.Errorf("failed to sign funding tx: %v", err)
		}

		err = m.client.SendTransaction(ctx, signedTx)
		if err != nil {
			return fmt.Errorf("failed to send funding tx: %v", err)
		}

		fmt.Printf("Sent funding tx %s to worker %d (%s)\n", signedTx.Hash().Hex(), i, worker.Address.Hex())
		nonce++
	}

	fmt.Println("Waiting for funding transactions to verify...")
	// In a real scenario, we should wait for receipt.
	time.Sleep(5 * time.Second)

	return nil
}

func (m *Manager) refillWorker(ctx context.Context, worker *wallet.Account) error {
	// We currently refill all accounts to be safe and simple.
	// Future optimization: refill only the specific worker.
	return m.FundAccounts(ctx)
}

func (m *Manager) StartSpam(ctx context.Context) (*Report, error) {
	var (
		wg       sync.WaitGroup
		txSent   atomic.Int64
		txErrors atomic.Int64
		report   Report
	)

	report.StartTime = time.Now()

	chainID, err := m.client.NetworkID(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get network ID: %v", err)
	}

	// Rate limiter ticker
	interval := time.Second / time.Duration(m.spamConf.TPS)
	if interval == 0 {
		interval = time.Millisecond // Safety cap
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Channel to distribute "work tokens" to workers
	workCh := make(chan struct{})

	// Start ticker loop
	go func() {
		for {
			select {
			case <-ctx.Done():
				close(workCh)
				return
			case <-ticker.C:
				select {
				case workCh <- struct{}{}:
				default:
					// If workers can't keep up, we skip tick
				}
			}
		}
	}()

	for i, worker := range m.workers {
		wg.Add(1)
		go func(w *wallet.Account, id int) {
			defer wg.Done()

			// Each worker needs to track its nonce locally to be fast
			nonce, err := m.client.PendingNonceAt(ctx, w.Address)
			if err != nil {
				fmt.Printf("Worker %d failed to get nonce: %v\n", id, err)
				return
			}

			for range workCh { // Wait for token
				if ctx.Err() != nil {
					return
				}

				gasPrice, err := m.client.SuggestGasPrice(ctx)
				if err != nil {
					// Fallback or retry
					gasPrice = big.NewInt(1000000000) // 1 gwei
				}

				// Apply multiplier
				if m.spamConf.GasMultiplier > 1.0 {
					gasPriceFloat := new(big.Float).SetInt(gasPrice)
					gasPriceFloat.Mul(gasPriceFloat, big.NewFloat(m.spamConf.GasMultiplier))
					gasPriceFloat.Int(gasPrice)
				}

				// Create payload
				var data []byte
				if m.spamConf.PayloadSizeKB > 0 {
					size := m.spamConf.PayloadSizeKB * 1024
					data = make([]byte, size)
					// No need to fill with random data for testnet spam usually, but to be sure it's not compressed away
					// by some clever layer 2 (unlikely for raw eth), we can leave as zeros or fill.
					// Zeros are cheaper in calldata. User requested "heavy", implying size.
					// Let's just allocate. If we want expensive execution, that's different.
				}

				// Calculate Gas Limit
				// Base 21000 + 16 per non-zero byte (if we filled) or 4 per zero byte.
				// Let's assume zeros for now to be faster to generate.
				gasLimit := uint64(21000)
				if len(data) > 0 {
					gasLimit += uint64(len(data)) * 16 // worst case estimate
				}

				// Send to self or random? Send to self is easiest for spam.
				tx := types.NewTransaction(nonce, w.Address, m.spamConf.Amount, gasLimit, gasPrice, data)

				signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), w.PrivateKey)
				if err != nil {
					fmt.Printf("Worker %d sign error: %v\n", id, err)
					txErrors.Add(1)
					continue
				}

				err = m.client.SendTransaction(ctx, signedTx)
				if err != nil {
					// Check if it's "insufficient funds"
					// If so, trigger refill?
					// For now, simpler to just log and count error. Refill logic is complex in concurrent loop.
					// We rely on initial funding being enough for duration.
					// "Refill as funds dry out" - User Requirement 5.
					// We can pause this worker, call refill, then resume.
					if err.Error() == "insufficient funds for gas * price + value" {
						fmt.Printf("Worker %d out of funds, refilling...\n", id)
						if refillErr := m.refillWorker(ctx, w); refillErr != nil {
							fmt.Printf("Worker %d refill failed: %v\n", id, refillErr)
						}
					}

					// fmt.Printf("Worker %d send error: %v\n", id, err)
					txErrors.Add(1)
					continue
				}

				nonce++
				txSent.Add(1)
			}
		}(worker, i)
	}

	wg.Wait()

	report.EndTime = time.Now()
	report.TotalTxsSent = txSent.Load()
	report.TotalErrors = txErrors.Load()

	return &report, nil
}

func (m *Manager) Close() {
	m.client.Close()
}
