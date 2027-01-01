package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io"
	"os"
	"strings"
)

const twoFactorEncPrefix = "enc:v1:"

func resolveTwoFactorKey() ([]byte, error) {
	raw := strings.TrimSpace(os.Getenv("TWO_FA_ENCRYPTION_KEY"))
	if raw != "" {
		if len(raw) == 32 {
			return []byte(raw), nil
		}
		sum := sha256.Sum256([]byte(raw))
		return sum[:], nil
	}

	fallback := os.Getenv("SECRET_KEY_JWT")
	if fallback == "" {
		return nil, errors.New("llave de cifrado 2FA no configurada")
	}
	sum := sha256.Sum256([]byte("orrbi:2fa:v1:" + fallback))
	return sum[:], nil
}

func EncryptTwoFactorSecret(plain string) (string, error) {
	trimmed := strings.TrimSpace(plain)
	if trimmed == "" {
		return "", nil
	}
	key, err := resolveTwoFactorKey()
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, []byte(trimmed), nil)
	return twoFactorEncPrefix + base64.StdEncoding.EncodeToString(ciphertext), nil
}

func DecryptTwoFactorSecret(stored string) (string, error) {
	trimmed := strings.TrimSpace(stored)
	if trimmed == "" {
		return "", nil
	}
	if !strings.HasPrefix(trimmed, twoFactorEncPrefix) {
		return trimmed, nil
	}

	key, err := resolveTwoFactorKey()
	if err != nil {
		return "", err
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(trimmed, twoFactorEncPrefix))
	if err != nil {
		return "", err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		return "", errors.New("secreto 2FA cifrado inválido")
	}

	plain, err := gcm.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
