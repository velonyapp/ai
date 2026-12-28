package crypto

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"io"
	"log/slog"

	"github.com/velonyapp/ai/internal/application/port"
	"github.com/velonyapp/ai/internal/conf"
	"github.com/velonyapp/ai/internal/domain/vo"
)

var (
	ErrInvalidCiphertext = errors.New("invalid ciphertext")
)

var _ port.APIKeyCipher = (*apiKeyCipher)(nil)

type apiKeyCipher struct {
	aead cipher.AEAD
	log  *slog.Logger
}

func NewAPIKeyCipher(
	c *conf.Crypto,
	log *slog.Logger,
) (port.APIKeyCipher, error) {
	key := sha256.Sum256([]byte(c.Secret))

	block, err := aes.NewCipher(key[:])
	if err != nil {
		return nil, err
	}

	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return &apiKeyCipher{
		aead: aead,
		log:  log,
	}, nil
}

func (c *apiKeyCipher) Encrypt(ctx context.Context, apiKey vo.ModelAPIKey) (vo.EncryptedModelAPIKey, error) {
	nonce := make([]byte, c.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		c.log.ErrorContext(ctx,
			"failed to generate nonce for model API key",
			slog.Any("error", err),
		)
		return vo.EncryptedModelAPIKey{}, err
	}

	ciphertext := c.aead.Seal(nonce, nonce, []byte(apiKey.String()), nil)

	encrypted, err := vo.NewEncryptedModelAPIKey(ciphertext)
	if err != nil {
		c.log.ErrorContext(ctx,
			"failed to create encrypted model API key value object",
			slog.Any("error", err),
		)
		return vo.EncryptedModelAPIKey{}, err
	}

	return encrypted, nil
}

func (c *apiKeyCipher) Decrypt(ctx context.Context, encrypted vo.EncryptedModelAPIKey) (vo.ModelAPIKey, error) {
	raw := encrypted.Bytes()
	nonceSize := c.aead.NonceSize()
	if len(raw) < nonceSize {
		return vo.ModelAPIKey{}, ErrInvalidCiphertext
	}

	nonce, ciphertext := raw[:nonceSize], raw[nonceSize:]
	plaintext, err := c.aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		c.log.ErrorContext(ctx,
			"failed to decrypt model API key",
			slog.Any("error", err),
		)
		return vo.ModelAPIKey{}, err
	}

	return vo.NewModelAPIKey(string(plaintext))
}
