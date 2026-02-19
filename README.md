# Alpine

A demonstration blockchain implementation in Go featuring proof-of-work mining, cryptographic transaction signing, and a complete economic model.

## Features

- **Proof-of-Work Mining**: Configurable difficulty mining with SHA-512 hashing
- **Cryptographic Signatures**: ED25519 signature verification for all transactions
- **Mining Rewards**: Coinbase transactions with configurable block rewards
- **Economic Model**: Maximum supply cap with real-time circulation tracking
- **Balance Validation**: Prevents overspending with UTXO-style balance calculation
- **Transaction Pool**: FIFO mempool for pending transactions
- **Client-Server Architecture**: Separate mining client and validation server
- **REST API**: HTTP endpoints for blockchain interaction
- **Wallet TUI**: Terminal user interface for wallet management and transactions
- **CLI Tools**: Cobra-based commands for server, mining, and wallet operations

## Architecture

Alpine implements a traditional blockchain architecture with client-side mining and server-side validation:

- **Server**: Maintains the blockchain state, validates blocks and transactions, manages the transaction pool
- **Miner**: Fetches mining jobs, performs proof-of-work, submits completed blocks for validation
- **Wallet**: Manages keypairs, signs transactions, interacts with the blockchain server

### Technical Details

- **Hashing**: SHA-512 for block hashing and proof-of-work
- **Signatures**: ED25519 for transaction authentication
- **Consensus**: Proof-of-Work with configurable leading zero difficulty
- **Block Structure**: Index, timestamp, transactions, proof nonce, previous hash, miner address
- **Transaction Types**: Regular (peer-to-peer) and coinbase (mining rewards)

## Getting Started

### Prerequisites

- Go 1.16 or higher
- Git

### Installation

```bash
git clone https://github.com/michaelpeterswa/alpine.git
cd alpine
go build -o alpine cmd/alpine/main.go
```

## Usage

### Starting the Blockchain Server

Start the server with default settings:

```bash
./alpine server
```

Or customize the parameters:

```bash
./alpine server \
  --tpb 2 \
  --circulation 0 \
  --difficulty 3 \
  --block-reward 50.0 \
  --max-supply 21000000
```

**Server Flags:**
- `-b, --tpb`: Transactions per block (default: 2)
- `-c, --circulation`: Initial coins in circulation (default: 0)
- `-d, --difficulty`: Mining difficulty (number of leading zeros) (default: 3)
- `-r, --block-reward`: Block reward for miners (default: 50.0)
- `-m, --max-supply`: Maximum coin supply (default: 21000000)

### Mining Blocks

Mine a single block:

```bash
./alpine mine --miner-address 0x123abc...
```

Mine continuously:

```bash
./alpine mine --miner-address 0x123abc... --continuous
```

**Mine Flags:**
- `-a, --miner-address`: Address to receive mining rewards (required)
- `-s, --server`: Alpine blockchain server URL (default: http://localhost:8080)
- `-c, --continuous`: Continuously mine blocks

### Using the Wallet

Launch the wallet TUI:

```bash
./alpine wallet --server http://localhost:8080
```

The wallet interface allows you to:
- Generate new keypairs
- Load existing wallets
- Create and sign transactions
- Check account balances
- View mining instructions

**Wallet Flags:**
- `-s, --server`: Alpine blockchain server URL (default: http://localhost:8080)

## API Endpoints

The blockchain server exposes the following HTTP endpoints:

- `GET /blockchain` - Retrieve the entire blockchain
- `GET /blockchain/mining-job` - Get current mining job
- `POST /blockchain/forge` - Submit a mined block for validation
- `POST /transaction` - Submit a signed transaction to the pool
- `GET /balance/{address}` - Check account balance

## Example Workflow

1. **Start the server:**
   ```bash
   ./alpine server --difficulty 2 --block-reward 50.0
   ```

2. **Create a wallet and get your address:**
   ```bash
   ./alpine wallet
   # Generate a new keypair and note your address
   ```

3. **Mine some blocks to earn coins:**
   ```bash
   ./alpine mine -a 0x2743b245d4c7b6394d16c149c8b2adf28c46ae7f77c34729af3c43f495460424 -c
   ```

4. **Check your balance:**
   ```bash
   curl http://localhost:8080/balance/0x2743b245d4c7b6394d16c149c8b2adf28c46ae7f77c34729af3c43f495460424
   ```

5. **Send a transaction:**
   Use the wallet TUI to create and sign a transaction to another address.

## Economic Model

Alpine implements a Bitcoin-inspired economic model:

- **Block Rewards**: Miners receive a fixed reward for each mined block (configurable, default 50.0)
- **Coinbase Transactions**: Each block's first transaction is a coinbase that creates new coins for the miner
- **Maximum Supply**: Hard cap on total coins (default 21,000,000)
- **Circulation Tracking**: Server tracks total coins in circulation and prevents exceeding max supply
- **Balance Validation**: All transactions are validated against sender's balance before inclusion in blocks

## Security Features

- **Signature Verification**: All transactions must be signed with ED25519 private keys
- **Proof-of-Work Validation**: Server validates that submitted blocks meet difficulty requirements
- **Balance Checks**: Prevents double-spending by validating sender balances
- **Coinbase Validation**: Ensures mining rewards match expected amounts and don't exceed max supply
- **Chain Integrity**: Previous hash linkage ensures blockchain immutability

## Project Structure

```
alpine/
├── cmd/alpine/           # Main application entry point
├── internal/
│   ├── aerror/          # Custom error types
│   ├── commands/        # Cobra CLI commands (server, mine, wallet)
│   ├── miner/           # Mining client implementation
│   ├── server/
│   │   └── blockchain/  # Core blockchain logic, handlers, validation
│   └── wallet/          # Wallet management and TUI
└── main.alp.json        # Configuration file
```

## Development Status

This is a demonstration project for educational purposes. Current features include:

- ✅ Proof-of-work mining
- ✅ Transaction signing and verification
- ✅ Mining rewards and economic model
- ✅ Balance tracking and validation
- ✅ Client-server architecture
- ✅ REST API
- ✅ Wallet with TUI
- ❌ Network synchronization (future)
- ❌ Peer-to-peer networking (future)
- ❌ Smart contracts (future)

## License

Copyright © 2021 michaelpeterswa

## Contributing

This is a personal demonstration project. Feel free to fork and experiment!
