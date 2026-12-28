package vo

import (
	"bytes"
	"errors"
)

var (
	ErrEncryptedAPIKeyInvalid = errors.New("invalid encrypted API key")
)

type EncryptedAPIKey struct {
	value []byte
}

func NewEncryptedAPIKey(value []byte) (EncryptedAPIKey, error) {
	if len(value) == 0 || len(value) > 1024 {
		return EncryptedAPIKey{}, ErrEncryptedAPIKeyInvalid
	}

	copied := make([]byte, len(value))
	copy(copied, value)

	return EncryptedAPIKey{value: copied}, nil
}

func (k EncryptedAPIKey) Bytes() []byte {
	copied := make([]byte, len(k.value))
	copy(copied, k.value)
	return copied
}

func (k EncryptedAPIKey) Equal(other EncryptedAPIKey) bool {
	return bytes.Equal(k.value, other.value)
}
