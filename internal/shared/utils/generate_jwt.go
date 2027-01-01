package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/o1egl/paseto"
)

const (
	TokenPurposeAccess         = "access"
	TokenPurposeRefresh        = "refresh"
	TokenPurposeConfirmAccount = "confirm_account"
	TokenPurposeResetPassword  = "reset_password"
	TokenPurposeInvite         = "invite"
	PasetoKeySize              = 32
)

type Payload struct {
	ID       string    `json:"id"`
	UserID   string    `json:"sub"`
	Platform string    `json:"platform,omitempty"`
	Purpose  string    `json:"purpose,omitempty"`
	Exp      time.Time `json:"exp"`
}

type PasetoMaker struct {
	v2        *paseto.V2
	secretKey []byte
}

func ValidatePasetoKey() error {
	key := os.Getenv("SECRET_KEY_JWT")
	if len(key) != PasetoKeySize {
		return fmt.Errorf("SECRET_KEY_JWT inválida: se requieren exactamente %d bytes (actual: %d)", PasetoKeySize, len(key))
	}
	return nil
}

func NewPasetoMakerWithKey(secret string) (*PasetoMaker, error) {
	if len(secret) != PasetoKeySize {
		return nil, fmt.Errorf("SECRET_KEY_JWT inválida: se requieren exactamente %d bytes (actual: %d)", PasetoKeySize, len(secret))
	}
	keyCopy := make([]byte, PasetoKeySize)
	copy(keyCopy, secret)
	return &PasetoMaker{
		v2:        paseto.NewV2(),
		secretKey: keyCopy,
	}, nil
}

func NewPasetoMaker() *PasetoMaker {
	key := []byte(os.Getenv("SECRET_KEY_JWT"))
	return &PasetoMaker{
		v2:        paseto.NewV2(),
		secretKey: key,
	}
}

func (maker *PasetoMaker) resolveSecretKey() ([]byte, error) {
	key := maker.secretKey
	if len(key) != PasetoKeySize {
		key = []byte(os.Getenv("SECRET_KEY_JWT"))
	}
	if len(key) != PasetoKeySize {
		return nil, fmt.Errorf("SECRET_KEY_JWT inválida: se requieren exactamente %d bytes", PasetoKeySize)
	}
	return key, nil
}

func (maker *PasetoMaker) NewToken(userID string, duration time.Duration) (string, error) {
	return maker.NewTokenWithPurpose(userID, "", TokenPurposeAccess, duration)
}

func (maker *PasetoMaker) NewTokenWithPlatform(userID string, platform string, duration time.Duration) (string, error) {
	return maker.NewTokenWithPurpose(userID, platform, TokenPurposeAccess, duration)
}

func (maker *PasetoMaker) NewTokenWithPurpose(userID string, platform string, purpose string, duration time.Duration) (string, error) {
	secretKey, err := maker.resolveSecretKey()
	if err != nil {
		return "", err
	}

	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", err
	}

	payload := Payload{
		ID:       hex.EncodeToString(jti),
		UserID:   userID,
		Platform: platform,
		Purpose:  purpose,
		Exp:      time.Now().Add(duration),
	}

	token, err := maker.v2.Encrypt(secretKey, payload, nil)
	return token, err
}

func (maker *PasetoMaker) NewInviteToken(userID string, duration time.Duration, role string, appIDs string) (string, *Payload, error) {
	secretKey, err := maker.resolveSecretKey()
	if err != nil {
		return "", nil, err
	}

	jti := make([]byte, 16)
	if _, err := rand.Read(jti); err != nil {
		return "", nil, err
	}

	payload := &Payload{
		ID:      hex.EncodeToString(jti),
		UserID:  userID,
		Purpose: TokenPurposeInvite,
		Exp:     time.Now().Add(duration),
	}

	token, err := maker.v2.Encrypt(secretKey, payload, nil)
	if err != nil {
		return "", nil, err
	}

	return token, payload, nil
}

func (maker *PasetoMaker) VerifyToken(token string) (*Payload, error) {
	secretKey, err := maker.resolveSecretKey()
	if err != nil {
		return nil, err
	}

	var payload Payload
	err = maker.v2.Decrypt(token, secretKey, &payload, nil)
	if err != nil {
		return nil, err
	}

	if time.Now().After(payload.Exp) {
		return nil, errors.New("token expirado")
	}

	return &payload, nil
}
