package wallet

import (
	"bytes"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/michaelpeterswa/alpine/internal/server/blockchain"
)

type Wallet struct {
	Name       string              `json:"name"`
	PublicHex  string              `json:"public-hex"`
	PublicKey  *ed25519.PublicKey  `json:"public-key"`
	PrivateKey *ed25519.PrivateKey `json:"private-key"`
}

func GenerateEd25519KeyPair() (*ed25519.PublicKey, *ed25519.PrivateKey) {
	pubKey, privKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		log.Fatal("keygen failed")
	}
	return &pubKey, &privKey
}

func CreateNewWallet(s string) *Wallet {
	pubKey, privKey := GenerateEd25519KeyPair()

	hex := hex.EncodeToString(*pubKey)
	hexRepr := fmt.Sprintf("0x%s", hex)

	return &Wallet{
		Name:       s,
		PublicHex:  hexRepr,
		PublicKey:  pubKey,
		PrivateKey: privKey,
	}
}

func SaveWallet(w Wallet) error {
	name := fmt.Sprintf("%s.alp.json", strings.ReplaceAll(currentWallet.Name, " ", ""))
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	defer f.Close()

	enc := json.NewEncoder(f)
	enc.SetIndent("", "\t")

	err = enc.Encode(w)
	if err != nil {
		return err
	}
	return nil
}

func LoadWallet(s string) {
	w := &Wallet{}

	f, err := os.Open(s)
	if err != nil {
		log.Fatal("couldn't open wallet file")
	}

	err = json.NewDecoder(f).Decode(w)
	if err != nil {
		log.Fatal("couldn't decode wallet file: ", err)
	}

	currentWallet = w
}

// SignTransaction signs a transaction with the wallet's private key
func (w *Wallet) SignTransaction(tx blockchain.Transaction) (*blockchain.SignedTransaction, error) {
	// Serialize the transaction for signing
	txBytes, err := json.Marshal(tx)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal transaction: %w", err)
	}

	// Sign the transaction
	signature := ed25519.Sign(*w.PrivateKey, txBytes)

	return &blockchain.SignedTransaction{
		PublicKey: w.PublicKey,
		Signature: signature,
		Tx:        tx,
	}, nil
}

// SubmitTransaction submits a signed transaction to the Alpine server
func (w *Wallet) SubmitTransaction(serverURL string, signedTx *blockchain.SignedTransaction) error {
	jsonData, err := json.Marshal(signedTx)
	if err != nil {
		return fmt.Errorf("failed to marshal signed transaction: %w", err)
	}

	resp, err := http.Post(
		fmt.Sprintf("%s/transaction/new", serverURL),
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return fmt.Errorf("failed to submit transaction: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("server rejected transaction (status %d)", resp.StatusCode)
	}

	return nil
}

// GetBalance retrieves the balance for this wallet from the server
func (w *Wallet) GetBalance(serverURL string) (float64, error) {
	resp, err := http.Get(fmt.Sprintf("%s/balance/%s", serverURL, w.PublicHex))
	if err != nil {
		return 0, fmt.Errorf("failed to get balance: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("server returned status %d", resp.StatusCode)
	}

	var result struct {
		Balance float64 `json:"balance"`
	}
	err = json.NewDecoder(resp.Body).Decode(&result)
	if err != nil {
		return 0, fmt.Errorf("failed to decode balance: %w", err)
	}

	return result.Balance, nil
}
