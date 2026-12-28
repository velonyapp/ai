package port

import (
	"context"

	"github.com/velonyapp/ai/internal/domain/vo"
)

type APIKeyCipher interface {
	Encrypt(ctx context.Context, apiKey vo.APIKey) (vo.EncryptedAPIKey, error)
	Decrypt(ctx context.Context, encrypted vo.EncryptedAPIKey) (vo.APIKey, error)
}
