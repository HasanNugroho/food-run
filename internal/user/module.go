package user

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/yourusername/go-boilerplate/internal/shared/config"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
	"github.com/yourusername/go-boilerplate/internal/user/handler"
	"github.com/yourusername/go-boilerplate/internal/user/repository"
	"github.com/yourusername/go-boilerplate/internal/user/usecase"
)

// Register wires up the user module and mounts its routes.
// pf is satisfied by role.RoleUsecase and used by RequirePermission for RBAC checks.
func Register(rg *gin.RouterGroup, db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config, pf middleware.PermissionFetcher) {
	repo := repository.NewPostgresUserRepository(db)
	uc := usecase.NewUserUsecase(repo)
	h := handler.NewUserHandler(uc)

	users := rg.Group("/users")
	users.Use(middleware.Auth(cfg.JWTSecret, nil))
	{
		users.GET("", middleware.RequirePermission(rdb, pf, "user:read"), h.GetAll)
		users.GET("/:id", middleware.RequirePermission(rdb, pf, "user:read"), h.GetByID)
		users.POST("", middleware.RequirePermission(rdb, pf, "user:create"), h.Create)
		users.PUT("/:id", middleware.RequirePermission(rdb, pf, "user:update"), h.Update)
		users.DELETE("/:id", middleware.RequirePermission(rdb, pf, "user:delete"), h.Delete)
	}
}
