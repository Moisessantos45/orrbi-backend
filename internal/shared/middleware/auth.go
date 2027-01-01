package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"orrbi/internal/shared/templates"
	"orrbi/internal/shared/utils"
	"regexp"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	authRedisTimeout = 300 * time.Millisecond
	maxRequestIDLen  = 64
)

var (
	reqIDPrefix     = initReqIDPrefix()
	reqIDCounter    atomic.Uint64
	requestIDRegexp = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
)

func AuthMiddleware(maker *utils.PasetoMaker, rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) < 7 || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		token := strings.TrimSpace(authHeader[7:])
		if token == "" || len(token) < 20 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		// Verificación criptográfica PASETO primero (~20–80 µs en CPU) para rechazar
		// tokens inválidos/expirados sin consultar Redis ni PostgreSQL.
		payload, err := maker.VerifyToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		if payload.Purpose != utils.TokenPurposeAccess {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "invalid token purpose"})
			return
		}

		if rd != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), authRedisTimeout)
			defer cancel()

			blacklisted, bErr := rd.Exists(ctx, fmt.Sprintf("blacklist:%s", token)).Result()
			if bErr == nil && blacklisted > 0 {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "token revoked"})
				return
			}

			if !validateSessionAccessToken(ctx, rd, payload.UserID, payload.Platform, token) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "session expired or invalid"})
				return
			}
		}

		c.Set("userID", payload.UserID)
		c.Set("payload", payload)
		c.Set("token", token)
		c.Next()
	}
}

func OptionalAuthMiddleware(maker *utils.PasetoMaker, rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) < 7 || !strings.HasPrefix(authHeader, "Bearer ") {
			c.Next()
			return
		}

		token := strings.TrimSpace(authHeader[7:])
		if token == "" || len(token) < 20 {
			c.Next()
			return
		}

		payload, err := maker.VerifyToken(token)
		if err != nil {
			c.Next()
			return
		}

		if payload.Purpose != utils.TokenPurposeAccess {
			c.Next()
			return
		}

		if rd != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), authRedisTimeout)
			defer cancel()

			blacklisted, bErr := rd.Exists(ctx, fmt.Sprintf("blacklist:%s", token)).Result()
			if bErr == nil && blacklisted > 0 {
				c.Next()
				return
			}

			if !validateSessionAccessToken(ctx, rd, payload.UserID, payload.Platform, token) {
				c.Next()
				return
			}
		}

		c.Set("userID", payload.UserID)
		c.Set("payload", payload)
		c.Set("token", token)
		c.Next()
	}
}

func StorageAuthMiddleware(maker *utils.PasetoMaker, rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		token := ""
		fromCookie := false

		if len(authHeader) >= 7 && strings.HasPrefix(authHeader, "Bearer ") {
			token = strings.TrimSpace(authHeader[7:])
		} else if c.Request.Method == http.MethodGet || c.Request.Method == http.MethodHead {
			cookieToken, err := c.Cookie("refresh_token")
			if err == nil && cookieToken != "" {
				token = cookieToken
				fromCookie = true
			}
		}

		if token == "" || len(token) < 20 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		payload, err := maker.VerifyToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		if fromCookie {
			if payload.Purpose != utils.TokenPurposeRefresh {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "invalid token purpose"})
				return
			}
		} else if payload.Purpose != utils.TokenPurposeAccess {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "invalid token purpose"})
			return
		}

		if rd != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), authRedisTimeout)
			defer cancel()

			blacklisted, bErr := rd.Exists(ctx, fmt.Sprintf("blacklist:%s", token)).Result()
			if bErr == nil && blacklisted > 0 {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "token revoked"})
				return
			}

			if !validateStorageSessionToken(ctx, rd, payload.UserID, payload.Platform, token) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "session expired or invalid"})
				return
			}
		}

		c.Set("userID", payload.UserID)
		c.Set("payload", payload)
		c.Set("token", token)
		c.Next()
	}
}

// OneTimeTokenMiddleware valida tokens temporales de un solo uso (confirmación de cuenta o reset de contraseña)
// garantizando que solo puedan usarse en su endpoint específico y nunca para acceder a la API general.
func OneTimeTokenMiddleware(maker *utils.PasetoMaker, rd *redis.Client, expectedPurpose string) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if len(authHeader) < 7 || !strings.HasPrefix(authHeader, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		token := strings.TrimSpace(authHeader[7:])
		if token == "" || len(token) < 20 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		payload, err := maker.VerifyToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		if payload.Purpose != expectedPurpose {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "invalid token purpose"})
			return
		}

		if rd != nil {
			ctx, cancel := context.WithTimeout(c.Request.Context(), authRedisTimeout)
			defer cancel()

			if !validateOneTimeTokenByPurpose(ctx, rd, payload.UserID, expectedPurpose, token) {
				c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "token expired or invalid"})
				return
			}
		}

		c.Set("userID", payload.UserID)
		c.Set("payload", payload)
		c.Set("token", token)
		c.Next()
	}
}

func validateOneTimeTokenByPurpose(ctx context.Context, rd *redis.Client, userID, purpose, token string) bool {
	var key string
	switch purpose {
	case utils.TokenPurposeConfirmAccount:
		key = fmt.Sprintf("%s:%s", templates.CONFIRM_ACCOUNT_PATH, userID)
	case utils.TokenPurposeResetPassword:
		key = fmt.Sprintf("reset:%s", userID)
	default:
		return false
	}

	storedToken, err := rd.Get(ctx, key).Result()
	return err == nil && storedToken != "" && storedToken == token
}

// validateSessionAccessToken valida que para peticiones normales el token enviado sea estrictamente el token de corta duración (access_token)
func validateSessionAccessToken(ctx context.Context, rd *redis.Client, userID, platform, token string) bool {
	if rd == nil {
		return true
	}

	var sessionID string
	var err error

	if platform != "" {
		userSessionKey := fmt.Sprintf("user_session:%s:%s", platform, userID)
		sessionID, err = rd.Get(ctx, userSessionKey).Result()
	}

	if sessionID == "" {
		candidateKeys := []string{
			fmt.Sprintf("user_session:mobile:%s", userID),
			fmt.Sprintf("user_session:web:%s", userID),
			fmt.Sprintf("user_session:%s", userID),
		}
		for _, k := range candidateKeys {
			sessionID, err = rd.Get(ctx, k).Result()
			if err == nil && sessionID != "" {
				break
			}
		}
	}

	if sessionID != "" {
		sessionKey := fmt.Sprintf("session:%s", sessionID)
		accToken, hErr := rd.HGet(ctx, sessionKey, "access_token").Result()
		if hErr == nil && accToken != "" && token == accToken {
			return true
		}
	}

	return false
}

// validateStorageSessionToken valida el token para almacenamiento estático, permitiendo access_token o refresh_token (cookie de navegador)
func validateStorageSessionToken(ctx context.Context, rd *redis.Client, userID, platform, token string) bool {
	if rd == nil {
		return true
	}

	var sessionID string
	var err error

	if platform != "" {
		userSessionKey := fmt.Sprintf("user_session:%s:%s", platform, userID)
		sessionID, err = rd.Get(ctx, userSessionKey).Result()
	}

	if sessionID == "" {
		candidateKeys := []string{
			fmt.Sprintf("user_session:web:%s", userID),
			fmt.Sprintf("user_session:mobile:%s", userID),
			fmt.Sprintf("user_session:%s", userID),
		}
		for _, k := range candidateKeys {
			sessionID, err = rd.Get(ctx, k).Result()
			if err == nil && sessionID != "" {
				break
			}
		}
	}

	if sessionID == "" {
		return false
	}

	sessionKey := fmt.Sprintf("session:%s", sessionID)
	storedTokens, err := rd.HMGet(ctx, sessionKey, "access_token", "refresh_token").Result()
	if err != nil || len(storedTokens) < 2 {
		return false
	}

	accToken, _ := storedTokens[0].(string)
	refToken, _ := storedTokens[1].(string)

	return token == accToken || token == refToken
}

func PreAuthMiddleware(rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		if rd == nil {
			c.AbortWithStatusJSON(http.StatusServiceUnavailable, gin.H{"msg": "servicio de autenticación no disponible"})
			return
		}

		sessionID, err := c.Cookie("pre_auth_session")
		if err != nil || sessionID == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "sesión de pre-autenticación requerida"})
			return
		}

		ctx, cancel := context.WithTimeout(c.Request.Context(), authRedisTimeout)
		defer cancel()

		key := fmt.Sprintf("preauth:%s", sessionID)
		vals, err := rd.HGetAll(ctx, key).Result()
		if err != nil || len(vals) == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "sesión de pre-autenticación expirada o inválida"})
			return
		}

		authStage, ok := vals["auth_stage"]
		if !ok || authStage != "pending_2fa" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "estado de autenticación inválido"})
			return
		}

		c.Set("pre_auth_session_id", sessionID)
		c.Next()
	}
}

func initReqIDPrefix() string {
	var b [6]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:]) + "-"
}

func NextRequestID() string {
	n := reqIDCounter.Add(1)
	var buf [32]byte
	out := append(buf[:0], reqIDPrefix...)
	out = strconv.AppendUint(out, n, 36)
	return string(out)
}

func IsValidRequestID(raw string) bool {
	if len(raw) == 0 || len(raw) > maxRequestIDLen {
		return false
	}
	return requestIDRegexp.MatchString(raw)
}

func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		reqID := strings.TrimSpace(c.GetHeader("X-Request-ID"))
		if !IsValidRequestID(reqID) {
			reqID = NextRequestID()
		}
		c.Set("RequestID", reqID)
		c.Writer.Header().Set("X-Request-ID", reqID)
		c.Next()
	}
}
