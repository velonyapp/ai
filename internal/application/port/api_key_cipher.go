package port

import (
	"context"

	"github.com/velonyapp/ai/internal/domain/vo"
)

type APIKeyCipher interface {
	Encrypt(ctx context.Context, apiKey vo.ModelAPIKey) (vo.EncryptedModelAPIKey, error)
	Decrypt(ctx context.Context, encrypted vo.EncryptedModelAPIKey) (vo.ModelAPIKey, error)
}
