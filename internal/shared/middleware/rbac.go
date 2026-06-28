package middleware

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"github.com/yourusername/go-boilerplate/internal/shared/response"
)

const rbacCacheTTL = 5 * time.Minute

// PermissionFetcher fetches the merged permission set for a user from persistent storage.
// Implemented by role.RoleUsecase.
type PermissionFetcher interface {
	GetMergedPermissions(ctx context.Context, userID string) ([]string, error)
}

func rbacCacheKey(userID string) string {
	return fmt.Sprintf("rbac:%s", userID)
}

// RequirePermission returns a middleware that enforces a single permission gate.
// It reads the user_id from JWT claims (injected by Auth middleware), fetches the
// user's merged permissions from Redis (or the DB on cache miss), and aborts with
// 403 if the required permission is not present.
// A wildcard permission "*" bypasses all checks.
func RequirePermission(rdb *redis.Client, fetcher PermissionFetcher, permission string) gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := GetClaims(c)
		if !ok {
			response.Unauthorized(c, "unauthorized")
			c.Abort()
			return
		}

		perms, err := resolvePermissions(c.Request.Context(), rdb, fetcher, claims.UserID)
		if err != nil {
			response.InternalError(c, "failed to resolve permissions")
			c.Abort()
			return
		}

		for _, p := range perms {
			if p == "*" || p == permission {
				c.Next()
				return
			}
		}

		response.Forbidden(c, "insufficient permissions")
		c.Abort()
	}
}

// resolvePermissions returns cached permissions or fetches from DB and caches the result.
func resolvePermissions(ctx context.Context, rdb *redis.Client, fetcher PermissionFetcher, userID string) ([]string, error) {
	key := rbacCacheKey(userID)

	cached, err := rdb.Get(ctx, key).Result()
	if err == nil {
		var perms []string
		if jsonErr := json.Unmarshal([]byte(cached), &perms); jsonErr == nil {
			return perms, nil
		}
	}

	perms, err := fetcher.GetMergedPermissions(ctx, userID)
	if err != nil {
		return nil, err
	}

	if data, jsonErr := json.Marshal(perms); jsonErr == nil {
		// Best-effort cache write; do not fail the request on Redis error.
		_ = rdb.Set(ctx, key, data, rbacCacheTTL).Err()
	}

	return perms, nil
}

// InvalidatePermissionCache removes the RBAC cache entry for a user.
// Call this whenever a user's role assignments change.
func InvalidatePermissionCache(ctx context.Context, rdb *redis.Client, userID string) error {
	return rdb.Del(ctx, rbacCacheKey(userID)).Err()
}
