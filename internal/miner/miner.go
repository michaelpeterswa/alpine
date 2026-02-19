package miner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/michaelpeterswa/alpine/internal/server/blockchain"
)

type MiningJob struct {
	PreviousHash string                     `json:"previous-hash"`
	Transactions []blockchain.Transaction   `json:"transactions"`
	Difficulty   int                        `json:"difficulty"`
	NextIndex    int64                      `json:"next-index"`
	BlockReward  float64                    `json:"block-reward"`
}

// GetMiningJob fetches the current mining job from the server
func GetMiningJob(serverURL string) (*MiningJob, error) {
	resp, err := http.Get(fmt.Sprintf("%s/blockchain/mining-job", serverURL))
	if err != nil {
		return nil, fmt.Errorf("failed to get mining job: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var job MiningJob
	err = json.NewDecoder(resp.Body).Decode(&job)
	if err != nil {
		return nil, fmt.Errorf("failed to decode mining job: %w", err)
	}

	return &job, nil
}

// MineBlock mines a block based on the mining job
func MineBlock(job *MiningJob, minerAddress string) (*blockchain.Block, error) {
	// Create coinbase transaction (mining reward)
	coinbase := blockchain.Transaction{
		Sender:   "coinbase",
		Receiver: minerAddress,
		Amount:   job.BlockReward,
	}

	// Prepend coinbase transaction to the block
	transactions := append([]blockchain.Transaction{coinbase}, job.Transactions...)

	block := &blockchain.Block{
		Index:        job.NextIndex,
		Timestamp:    time.Now(),
		Transactions: transactions,
		Proof:        0,
		PreviousHash: job.PreviousHash,
		MinerAddress: minerAddress,
	}

	fmt.Printf("Mining block %d with %d transactions + coinbase reward %.2f (difficulty: %d)...\n",
		block.Index, len(job.Transactions), job.BlockReward, job.Difficulty)

	startTime := time.Now()
	err := block.Mine(job.Difficulty)
	if err != nil {
		return nil, fmt.Errorf("mining failed: %w", err)
	}

	duration := time.Since(startTime)
	hash, _ := block.Hash()
	fmt.Printf("Block mined! Proof: %d, Hash: %s (took %v)\n",
		block.Proof, hash[:16]+"...", duration)

	return block, nil
}

// SubmitBlock submits the mined block to the server
func SubmitBlock(serverURL string, block *blockchain.Block) error {
	jsonData, err := json.Marshal(block)
	if err != nil {
		return fmt.Errorf("failed to marshal block: %w", err)
	}

	resp, err := http.Post(
		fmt.Sprintf("%s/blockchain/forge", serverURL),
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return fmt.Errorf("failed to submit block: %w", err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("server rejected block (status %d): %s", resp.StatusCode, string(body))
	}

	fmt.Printf("Block accepted by server!\n")
	return nil
}

// Mine is the main mining loop
func Mine(serverURL string, minerAddress string, continuous bool) error {
	fmt.Printf("Mining to address: %s\n", minerAddress)

	for {
		// Get mining job
		job, err := GetMiningJob(serverURL)
		if err != nil {
			return err
		}

		if len(job.Transactions) == 0 {
			fmt.Println("Mining empty block (no pending transactions)...")
		}

		// Mine the block
		block, err := MineBlock(job, minerAddress)
		if err != nil {
			return err
		}

		// Submit the block
		err = SubmitBlock(serverURL, block)
		if err != nil {
			return err
		}

		fmt.Printf("✓ Earned %.2f coins! Block reward added to %s\n", job.BlockReward, minerAddress)

		if !continuous {
			break
		}

		fmt.Println("Waiting for next block...")
		time.Sleep(2 * time.Second)
	}

	return nil
}
