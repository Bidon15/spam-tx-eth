package wallet

import (
	"crypto/ecdsa"
	"fmt"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

type Account struct {
	PrivateKey *ecdsa.PrivateKey
	Address    common.Address
}

// GenerateAccount creates a new random Ethereum account
func GenerateAccount() (*Account, error) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return nil, err
	}

	address := crypto.PubkeyToAddress(privateKey.PublicKey)

	return &Account{
		PrivateKey: privateKey,
		Address:    address,
	}, nil
}

// LoadAccountFromHex loads an account from a hex private key string
func LoadAccountFromHex(hexKey string) (*Account, error) {
	// Strip 0x prefix if present
	if len(hexKey) > 2 && hexKey[:2] == "0x" {
		hexKey = hexKey[2:]
	}

	privateKey, err := crypto.HexToECDSA(hexKey)
	if err != nil {
		return nil, fmt.Errorf("invalid private key: %v", err)
	}

	address := crypto.PubkeyToAddress(privateKey.PublicKey)

	return &Account{
		PrivateKey: privateKey,
		Address:    address,
	}, nil
}
