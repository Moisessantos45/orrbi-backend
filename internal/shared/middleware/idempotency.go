package middleware

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	idempotencyTTL          = 5 * time.Minute
	idempotencyLockTTL      = 30 * time.Second
	idempotencyRedisTimeout = 300 * time.Millisecond
	idempotencyMinKeyLen    = 8
	idempotencyMaxKeyLen    = 128
	idempotencyMaxHashBytes = 2 << 20
)

var idempotencyKeyPattern = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

type cachedResponse struct {
	StatusCode  int             `json:"status_code"`
	ContentType string          `json:"content_type,omitempty"`
	RequestHash string          `json:"request_hash,omitempty"`
	Body        json.RawMessage `json:"body,omitempty"`
}

type bodyWriter struct {
	gin.ResponseWriter
	body   *bytes.Buffer
	status int
	wrote  bool
}

func (w *bodyWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.wrote = true
		if w.status == 0 {
			w.status = http.StatusOK
		}
	}
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func (w *bodyWriter) WriteHeader(code int) {
	if !w.wrote {
		w.wrote = true
	}
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *bodyWriter) WriteHeaderNow() {
	if !w.wrote {
		w.wrote = true
		w.status = w.ResponseWriter.Status()
	}
	w.ResponseWriter.WriteHeaderNow()
}

func (w *bodyWriter) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func IsValidIdempotencyKey(key string) bool {
	if len(key) < idempotencyMinKeyLen || len(key) > idempotencyMaxKeyLen {
		return false
	}
	return idempotencyKeyPattern.MatchString(key)
}

func hashRequestBody(c *gin.Context) (string, error) {
	if c.Request.Body == nil {
		sum := sha256.Sum256(nil)
		return hex.EncodeToString(sum[:]), nil
	}
	bodyBytes, err := io.ReadAll(io.LimitReader(c.Request.Body, idempotencyMaxHashBytes+1))
	if err != nil {
		return "", err
	}
	if len(bodyBytes) > idempotencyMaxHashBytes {
		c.Request.Body = io.NopCloser(io.MultiReader(bytes.NewReader(bodyBytes), c.Request.Body))
		return "", nil
	}
	c.Request.Body = io.NopCloser(bytes.NewReader(bodyBytes))
	sum := sha256.Sum256(bodyBytes)
	return hex.EncodeToString(sum[:]), nil
}

func idempotencyScopeKey(c *gin.Context, key string) string {
	userID := "anon"
	if v, ok := c.Get("userID"); ok && v != nil {
		if s := strings.TrimSpace(fmt.Sprint(v)); s != "" {
			userID = s
		}
	}
	return fmt.Sprintf("idemp:%s:%s:%s:%s", c.Request.Method, c.Request.URL.Path, userID, key)
}

func IdempotencyMiddleware(rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method != http.MethodPost &&
			c.Request.Method != http.MethodPut &&
			c.Request.Method != http.MethodPatch {
			c.Next()
			return
		}

		key := strings.TrimSpace(c.GetHeader("X-Idempotency-Key"))
		if key == "" {
			c.Next()
			return
		}

		if !IsValidIdempotencyKey(key) {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{
				"message": "X-Idempotency-Key inválido (debe tener entre 8 y 128 caracteres alfanuméricos, '.', '_' o '-')",
			})
			return
		}

		if rd == nil {
			c.Next()
			return
		}

		reqHash, err := hashRequestBody(c)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusBadRequest, gin.H{"message": "No se pudo leer el cuerpo de la solicitud"})
			return
		}

		redisKey := idempotencyScopeKey(c, key)
		processingPayload, _ := json.Marshal(cachedResponse{StatusCode: 0, RequestHash: reqHash})

		lockCtx, cancelLock := context.WithTimeout(c.Request.Context(), idempotencyRedisTimeout)
		acquired, err := rd.SetNX(lockCtx, redisKey, processingPayload, idempotencyLockTTL).Result()
		cancelLock()
		if err != nil {
			slog.Warn("idempotency redis SetNX failed, bypassing",
				"request_id", c.GetString("RequestID"),
				"error", err,
			)
			c.Next()
			return
		}

		if !acquired {
			getCtx, cancelGet := context.WithTimeout(c.Request.Context(), idempotencyRedisTimeout)
			val, err := rd.Get(getCtx, redisKey).Result()
			cancelGet()

			if err != nil {
				if errors.Is(err, redis.Nil) {
					retryCtx, cancelRetry := context.WithTimeout(c.Request.Context(), idempotencyRedisTimeout)
					acquired, err = rd.SetNX(retryCtx, redisKey, processingPayload, idempotencyLockTTL).Result()
					cancelRetry()
					if err != nil {
						slog.Warn("idempotency redis retry SetNX failed, bypassing",
							"request_id", c.GetString("RequestID"),
							"error", err,
						)
						c.Next()
						return
					}
					if !acquired {
						c.AbortWithStatusJSON(http.StatusConflict, gin.H{"message": "Request ya en proceso"})
						return
					}
				} else {
					slog.Warn("idempotency redis Get failed, bypassing",
						"request_id", c.GetString("RequestID"),
						"error", err,
					)
					c.Next()
					return
				}
			} else {
				var cached cachedResponse
				if json.Unmarshal([]byte(val), &cached) == nil {
					if cached.RequestHash != "" && reqHash != "" && cached.RequestHash != reqHash {
						c.AbortWithStatusJSON(http.StatusUnprocessableEntity, gin.H{
							"message": "La llave de idempotencia ya fue utilizada con una solicitud diferente",
						})
						return
					}
					if cached.StatusCode > 0 {
						contentType := cached.ContentType
						if contentType == "" {
							contentType = "application/json; charset=utf-8"
						}
						c.Header("Content-Type", contentType)
						c.Header("X-Idempotency-Replayed", "true")
						c.Writer.WriteHeader(cached.StatusCode)
						if len(cached.Body) > 0 {
							_, _ = c.Writer.Write(cached.Body)
						}
						c.Abort()
						return
					}
				}

				c.AbortWithStatusJSON(http.StatusConflict, gin.H{"message": "Request ya en proceso"})
				return
			}
		}

		completed := false
		defer func() {
			if !completed {
				delCtx, cancelDel := context.WithTimeout(context.Background(), idempotencyRedisTimeout)
				_ = rd.Del(delCtx, redisKey).Err()
				cancelDel()
			}
		}()

		bw := &bodyWriter{
			ResponseWriter: c.Writer,
			body:           &bytes.Buffer{},
			status:         0,
		}
		c.Writer = bw

		c.Next()

		completed = true

		finalStatus := bw.status
		if finalStatus == 0 {
			finalStatus = c.Writer.Status()
		}
		if finalStatus == 0 {
			finalStatus = http.StatusOK
		}

		saveCtx, cancelSave := context.WithTimeout(context.Background(), idempotencyRedisTimeout)
		defer cancelSave()

		if finalStatus >= 200 && finalStatus < 400 {
			rawBody := bw.body.Bytes()
			if len(rawBody) == 0 || json.Valid(rawBody) {
				cached := cachedResponse{
					StatusCode:  finalStatus,
					ContentType: c.Writer.Header().Get("Content-Type"),
					RequestHash: reqHash,
				}
				if len(rawBody) > 0 {
					cached.Body = json.RawMessage(rawBody)
				}
				if data, marshalErr := json.Marshal(cached); marshalErr == nil {
					if setErr := rd.Set(saveCtx, redisKey, data, idempotencyTTL).Err(); setErr != nil {
						slog.Warn("idempotency redis Set failed",
							"request_id", c.GetString("RequestID"),
							"error", setErr,
						)
					}
					return
				}
			}
		}

		if delErr := rd.Del(saveCtx, redisKey).Err(); delErr != nil {
			slog.Warn("idempotency redis Del failed",
				"request_id", c.GetString("RequestID"),
				"error", delErr,
			)
		}
	}
}
