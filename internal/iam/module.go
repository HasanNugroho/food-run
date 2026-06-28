package iam

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/yourusername/go-boilerplate/internal/iam/handler"
	"github.com/yourusername/go-boilerplate/internal/iam/repository"
	"github.com/yourusername/go-boilerplate/internal/iam/usecase"
	"github.com/yourusername/go-boilerplate/internal/shared/config"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
)

func Register(rg *gin.RouterGroup, db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config, roleAssigner usecase.DefaultRoleAssigner) {
	authRepo := repository.NewPostgresAuthRepository(db)
	tokenRepo := repository.NewRedisTokenRepository(rdb)
	uc := usecase.NewAuthUsecase(authRepo, tokenRepo, roleAssigner, cfg.JWTSecret, cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	h := handler.NewAuthHandler(uc, cfg.AccessTokenTTL)

	auth := rg.Group("/auth")
	{
		auth.POST("/register", middleware.RateLimit(rdb, "rl:register", 5, time.Minute), h.Register)
		auth.POST("/login", middleware.RateLimit(rdb, "rl:login", 10, time.Minute), h.Login)
		auth.POST("/refresh", middleware.RateLimit(rdb, "rl:refresh", 10, time.Minute), h.RefreshToken)
		auth.POST("/forgot-password", middleware.RateLimit(rdb, "rl:forgot", 3, time.Hour), h.ForgotPassword)
		auth.POST("/reset-password", middleware.RateLimit(rdb, "rl:reset", 5, time.Minute), h.ResetPassword)
		auth.POST("/logout", middleware.Auth(cfg.JWTSecret, tokenRepo), h.Logout)
	}
}
