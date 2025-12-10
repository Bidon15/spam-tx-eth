# Ethereum Spam Transaction Tool

A high-performance Go tool designed to stress test Ethereum-compatible networks by generating and broadcasting a configurable load of transactions.

## Features

- **Automated Wallet Management**: Generates worker accounts and funds them automatically from a master account.
- **Configurable Load**:
  - **TPS Control**: accurate transactions per second targeting.
  - **Duration**: helper to run tests for a fixed amount of time.
  - **Heavy Transactions**: Optional payload padding to simulate large transaction sizes (e.g., 100KB+).
- **Resilient**: Automatic refill logic for worker accounts if they run out of gas.
- **Reporting**: Detailed summary at the end of the run including actual TPS and error counts.

## Installation

1. **Prerequisites**: Go 1.22+ installed.
2. **Clone the repository**:
   ```bash
   git clone <your-repo-url>
   cd spam-tx-eth
   ```
3. **Build**:
   ```bash
   go build -o spam-tx-eth
   ```

## Usage

1. **Configuration**: 
   Copy the example config (if provided) or create a `config.toml` file in the root directory:

   ```toml
   [network]
   rpc_url = "http://your-eth-node:8545"

   [spam]
   tps = 1000
   duration_seconds = 300
   amount_eth = "0.0001"
   payload_size_kb = 100 # Set to 0 for standard txs

   [accounts]
   count = 10
   master_private_key = "YOUR_MASTER_PRIVATE_KEY_WITH_FUNDS"
   ```

2. **Run**:
   ```bash
   ./spam-tx-eth
   ```

   The tool will:
   - Connect to the node.
   - Generate worker accounts.
   - Fund workers from the master key.
   - Start the spam attack for the specified duration.
   - Print a report upon completion.

## Safety

**⚠️ WARNING**: This tool handles private keys and sends real transactions.
- Never commit your `config.toml` with real private keys to version control.
- Ensure the master account has sufficient funds for the test duration.
