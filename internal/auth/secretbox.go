package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"
	"strconv"
)

const encryptionKeySize = 32

// secretBox encrypts TOTP secrets with AES-256-GCM. Each one is bound to its
// user, so a secret copied onto another account cannot be decrypted.
type secretBox struct {
	aead cipher.AEAD
}

func newSecretBox(key []byte) (secretBox, error) {
	if len(key) != encryptionKeySize {
		return secretBox{}, fmt.Errorf("key must be %d bytes, got %d", encryptionKeySize, len(key))
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return secretBox{}, err
	}

	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return secretBox{}, err
	}

	return secretBox{aead: aead}, nil
}

func (b secretBox) seal(userID int64, secret []byte) []byte {
	return b.aead.Seal(nil, nil, secret, associatedData(userID))
}

func (b secretBox) open(userID int64, sealed []byte) ([]byte, error) {
	secret, err := b.aead.Open(nil, nil, sealed, associatedData(userID))
	if err != nil {
		return nil, errors.New("decrypt totp secret: wrong encryption key or damaged data")
	}

	return secret, nil
}

func associatedData(userID int64) []byte {
	return strconv.AppendInt([]byte("totp:"), userID, 10)
}
