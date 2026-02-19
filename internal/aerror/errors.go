package aerror

import (
	"encoding/json"
	"net/http"
)

type AlpineError int

type ErrorResponse struct {
	ErrorName string `json:"error"`
}

const (
	// An Unknown Error Occurred
	Unknown AlpineError = iota
	// Verification of Transaction (ED25519) Failed
	FailedVerification
	// Incorrect PublicKey Size (32 Bytes)
	PublicKeyBadLength
	// Incorrect Signature Length (64 Bytes)
	SignatureBadLength
	// Hashing Error
	HashError
	// Insufficient Balance for Transaction
	InsufficientBalance
	// Invalid Proof of Work
	InvalidProof
	// Invalid Previous Hash
	InvalidPreviousHash
	// Invalid Transaction
	InvalidTransaction
	// JSON Decode Error
	JSONDecodeError
	// Invalid Coinbase Transaction
	InvalidCoinbase
	// Maximum Supply Exceeded
	MaxSupplyExceeded
)

func AerrorToName(ae AlpineError) string {
	switch ae {
	case Unknown:
		return "Unknown"
	case FailedVerification:
		return "FailedVerification"
	case PublicKeyBadLength:
		return "PublicKeyBadLength"
	case SignatureBadLength:
		return "SignatureBadLength"
	case HashError:
		return "HashError"
	case InsufficientBalance:
		return "InsufficientBalance"
	case InvalidProof:
		return "InvalidProof"
	case InvalidPreviousHash:
		return "InvalidPreviousHash"
	case InvalidTransaction:
		return "InvalidTransaction"
	case JSONDecodeError:
		return "JSONDecodeError"
	case InvalidCoinbase:
		return "InvalidCoinbase"
	case MaxSupplyExceeded:
		return "MaxSupplyExceeded"
	default:
		return "NotImplemented"
	}
}

func NewErrorResponse(w http.ResponseWriter, ae AlpineError) {
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(ErrorResponse{ErrorName: AerrorToName(ae)})
}
