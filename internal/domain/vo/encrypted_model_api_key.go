package vo

import (
	"bytes"
	"errors"
)

var (
	ErrEncryptedModelAPIKeyInvalid = errors.New("invalid encrypted model API key")
)

type EncryptedModelAPIKey struct {
	value []byte
}

func NewEncryptedModelAPIKey(value []byte) (EncryptedModelAPIKey, error) {
	if len(value) == 0 || len(value) > 1024 {
		return EncryptedModelAPIKey{}, ErrEncryptedModelAPIKeyInvalid
	}

	copied := make([]byte, len(value))
	copy(copied, value)

	return EncryptedModelAPIKey{value: copied}, nil
}

func (k EncryptedModelAPIKey) Bytes() []byte {
	copied := make([]byte, len(k.value))
	copy(copied, k.value)
	return copied
}

func (k EncryptedModelAPIKey) Equal(other EncryptedModelAPIKey) bool {
	return bytes.Equal(k.value, other.value)
}
