package blockchain

import (
	"crypto/ed25519"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/michaelpeterswa/alpine/internal/aerror"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "alpine")
}

func (ab *AlpineBlockchain) NewTransactionHandler(w http.ResponseWriter, r *http.Request) {
	var tx SignedTransaction
	err := json.NewDecoder(r.Body).Decode(&tx)
	h.Err("failed to JSON decode request", err)

	if len(*tx.PublicKey) != ed25519.PublicKeySize {
		aerror.NewErrorResponse(w, aerror.PublicKeyBadLength)
		return
	}
	if len(tx.Signature) != ed25519.SignatureSize {
		aerror.NewErrorResponse(w, aerror.SignatureBadLength)
		return
	}

	verified, err := VerifyTransaction(tx)
	h.Err("failed to verify transaction", err)

	if !verified {
		w.WriteHeader(http.StatusUnauthorized)
		aerror.NewErrorResponse(w, aerror.FailedVerification)
		return
	}

	// Validate sender has sufficient balance
	if !ab.ValidateTransaction(tx.Tx) {
		w.WriteHeader(http.StatusBadRequest)
		aerror.NewErrorResponse(w, aerror.InsufficientBalance)
		return
	}

	ab.TxPool.Push(tx.Tx)
	w.WriteHeader(http.StatusCreated)
}

func (txp *TransactionPool) TransactionPoolHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(txp.List())
	h.Err("failed to JSON encode PendingTransactions", err)
}

func (ab *AlpineBlockchain) BlockchainHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	err := json.NewEncoder(w).Encode(ab)
	h.Err("failed to JSON encode AlpineBlockchain", err)
}

type MiningJob struct {
	PreviousHash string        `json:"previous-hash"`
	Transactions []Transaction `json:"transactions"`
	Difficulty   int           `json:"difficulty"`
	NextIndex    int64         `json:"next-index"`
	BlockReward  float64       `json:"block-reward"`
}

func (ab *AlpineBlockchain) MiningJobHandler(w http.ResponseWriter, r *http.Request) {
	lastBlock := ab.GetLastBlock()
	prevHash, err := lastBlock.Hash()
	if err != nil {
		aerror.NewErrorResponse(w, aerror.HashError)
		return
	}

	// Get pending transactions (up to TPB limit)
	transactions := []Transaction{}
	pendingTxs := ab.TxPool.List().Ptx
	maxTxs := int(rs.TPB)
	if len(pendingTxs) < maxTxs {
		maxTxs = len(pendingTxs)
	}
	transactions = pendingTxs[:maxTxs]

	job := MiningJob{
		PreviousHash: prevHash,
		Transactions: transactions,
		Difficulty:   rs.Difficulty,
		NextIndex:    int64(len(ab.Chain)),
		BlockReward:  rs.BlockReward,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(job)
}

func (ab *AlpineBlockchain) ForgeHandler(w http.ResponseWriter, r *http.Request) {
	var submittedBlock Block
	err := json.NewDecoder(r.Body).Decode(&submittedBlock)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		aerror.NewErrorResponse(w, aerror.JSONDecodeError)
		return
	}

	// Validate the proof-of-work
	valid, err := submittedBlock.ValidateProof(rs.Difficulty)
	if err != nil {
		aerror.NewErrorResponse(w, aerror.HashError)
		return
	}

	if !valid {
		w.WriteHeader(http.StatusBadRequest)
		aerror.NewErrorResponse(w, aerror.InvalidProof)
		return
	}

	// Verify the previous hash matches
	lastBlock := ab.GetLastBlock()
	expectedHash, err := lastBlock.Hash()
	if err != nil {
		aerror.NewErrorResponse(w, aerror.HashError)
		return
	}

	if submittedBlock.PreviousHash != expectedHash {
		w.WriteHeader(http.StatusBadRequest)
		aerror.NewErrorResponse(w, aerror.InvalidPreviousHash)
		return
	}

	// Validate coinbase transaction (first transaction must be mining reward)
	if len(submittedBlock.Transactions) > 0 {
		coinbase := submittedBlock.Transactions[0]

		// Validate coinbase sender
		if coinbase.Sender != "coinbase" {
			w.WriteHeader(http.StatusBadRequest)
			aerror.NewErrorResponse(w, aerror.InvalidCoinbase)
			return
		}

		// Validate coinbase receiver matches miner
		if coinbase.Receiver != submittedBlock.MinerAddress {
			w.WriteHeader(http.StatusBadRequest)
			aerror.NewErrorResponse(w, aerror.InvalidCoinbase)
			return
		}

		// Validate coinbase amount
		if coinbase.Amount != rs.BlockReward {
			w.WriteHeader(http.StatusBadRequest)
			aerror.NewErrorResponse(w, aerror.InvalidCoinbase)
			return
		}

		// Check max supply not exceeded
		if ab.Circulation+int64(rs.BlockReward) > rs.MaxSupply {
			w.WriteHeader(http.StatusBadRequest)
			aerror.NewErrorResponse(w, aerror.MaxSupplyExceeded)
			return
		}
	}

	// Validate all non-coinbase transactions in the block
	for i, tx := range submittedBlock.Transactions {
		if i == 0 {
			continue // Skip coinbase transaction
		}
		if !ab.ValidateTransaction(tx) {
			w.WriteHeader(http.StatusBadRequest)
			aerror.NewErrorResponse(w, aerror.InvalidTransaction)
			return
		}
	}

	// Remove mined transactions from the pool (skip coinbase)
	for i, tx := range submittedBlock.Transactions {
		if i == 0 {
			continue // Skip coinbase
		}
		ab.TxPool.Remove(tx)
	}

	// Update circulation with block reward
	ab.Circulation += int64(rs.BlockReward)

	// Add the validated block to the chain
	err = ab.AddBlock(&submittedBlock)
	if err != nil {
		aerror.NewErrorResponse(w, aerror.HashError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(submittedBlock)
}

type BalanceResponse struct {
	Account string  `json:"account"`
	Balance float64 `json:"balance"`
}

func (ab *AlpineBlockchain) BalanceHandler(w http.ResponseWriter, r *http.Request) {
	// Extract account from URL path
	account := r.URL.Path[len("/balance/"):]
	if account == "" {
		w.WriteHeader(http.StatusBadRequest)
		aerror.NewErrorResponse(w, aerror.JSONDecodeError)
		return
	}

	balance := ab.GetBalance(account)

	resp := BalanceResponse{
		Account: account,
		Balance: balance,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}
