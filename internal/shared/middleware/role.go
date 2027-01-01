package middleware

import (
	"context"
	"fmt"
	"net/http"
	"orrbi/internal/models"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const roleCacheTTL = 10 * time.Minute

func RequireRoles(db *gorm.DB, rd *redis.Client, allowedRoles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedRoles))
	for _, role := range allowedRoles {
		normalized := strings.ToLower(strings.TrimSpace(role))
		if normalized != "" {
			allowed[normalized] = struct{}{}
		}
	}

	return func(c *gin.Context) {
		rawUserID, exists := c.Get("userID")
		if !exists {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		userIDStr, ok := rawUserID.(string)
		if !ok || strings.TrimSpace(userIDStr) == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		userID, err := strconv.ParseUint(userIDStr, 10, 64)
		if err != nil || userID == 0 {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"msg": "unauthorized"})
			return
		}

		roleName, err := resolveUserRole(c.Request.Context(), db, rd, userID)
		if err != nil || roleName == "" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "forbidden"})
			return
		}

		if _, permitted := allowed[roleName]; !permitted {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"msg": "forbidden"})
			return
		}

		c.Set("userRole", roleName)
		c.Next()
	}
}

func OptionalResolveRole(db *gorm.DB, rd *redis.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawUserID, exists := c.Get("userID")
		if !exists {
			c.Next()
			return
		}
		userIDStr, ok := rawUserID.(string)
		if !ok || strings.TrimSpace(userIDStr) == "" {
			c.Next()
			return
		}
		userID, err := strconv.ParseUint(userIDStr, 10, 64)
		if err != nil || userID == 0 {
			c.Next()
			return
		}
		if roleName, err := resolveUserRole(c.Request.Context(), db, rd, userID); err == nil && roleName != "" {
			c.Set("userRole", roleName)
		}
		c.Next()
	}
}

func resolveUserRole(ctx context.Context, db *gorm.DB, rd *redis.Client, userID uint64) (string, error) {
	cacheKey := fmt.Sprintf("auth_role:%d", userID)

	if rd != nil {
		rCtx, cancel := context.WithTimeout(ctx, authRedisTimeout)
		cached, err := rd.Get(rCtx, cacheKey).Result()
		cancel()
		if err == nil && cached != "" {
			return strings.ToLower(strings.TrimSpace(cached)), nil
		}
	}

	if db == nil {
		return "", fmt.Errorf("database not initialized")
	}

	var roleName string
	err := db.WithContext(ctx).
		Model(&models.Auth{}).
		Select("roles.name").
		Joins("JOIN roles ON roles.id = auths.role_id").
		Where("auths.id = ? AND auths.deleted_at IS NULL", userID).
		Take(&roleName).Error
	if err != nil {
		return "", err
	}

	normalized := strings.ToLower(strings.TrimSpace(roleName))
	if rd != nil && normalized != "" {
		rCtx, cancel := context.WithTimeout(ctx, authRedisTimeout)
		_ = rd.Set(rCtx, cacheKey, normalized, roleCacheTTL).Err()
		cancel()
	}

	return normalized, nil
}
