package identity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"
)

const secretVersionPrefix = "v1:"

type SecretCodec interface {
	Encode(plain string) (string, error)
	Decode(secret string) (string, error)
}

type AESGCMSecretCodec struct {
	key [32]byte
}

func NewAESGCMSecretCodec(secret string) AESGCMSecretCodec {
	if secret == "" {
		secret = "workstation-cfn-identity-dev-secret"
	}
	return AESGCMSecretCodec{key: sha256.Sum256([]byte(secret))}
}

func (c AESGCMSecretCodec) Encode(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	aead, err := c.aead()
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", fmt.Errorf("generate identity secret nonce: %w", err)
	}
	payload := append([]byte{}, nonce...)
	payload = aead.Seal(payload, nonce, []byte(plain), nil)
	return secretVersionPrefix + base64.StdEncoding.EncodeToString(payload), nil
}

func (c AESGCMSecretCodec) Decode(secret string) (string, error) {
	if secret == "" {
		return "", nil
	}
	if !strings.HasPrefix(secret, secretVersionPrefix) {
		return "", errors.New("unsupported identity secret format")
	}
	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(secret, secretVersionPrefix))
	if err != nil {
		return "", fmt.Errorf("decode identity secret payload: %w", err)
	}
	aead, err := c.aead()
	if err != nil {
		return "", err
	}
	if len(raw) <= aead.NonceSize() {
		return "", errors.New("identity secret payload is too short")
	}
	nonce := raw[:aead.NonceSize()]
	ciphertext := raw[aead.NonceSize():]
	plain, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", fmt.Errorf("decrypt identity secret: %w", err)
	}
	return string(plain), nil
}

func (c AESGCMSecretCodec) aead() (cipher.AEAD, error) {
	block, err := aes.NewCipher(c.key[:])
	if err != nil {
		return nil, fmt.Errorf("create identity secret cipher: %w", err)
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("create identity secret gcm: %w", err)
	}
	return aead, nil
}
