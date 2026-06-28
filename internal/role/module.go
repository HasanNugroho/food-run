package role

import (
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/yourusername/go-boilerplate/internal/role/handler"
	"github.com/yourusername/go-boilerplate/internal/role/repository"
	"github.com/yourusername/go-boilerplate/internal/role/usecase"
	"github.com/yourusername/go-boilerplate/internal/shared/config"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
)

// Register wires up the role module and mounts its routes.
// It returns the RoleUsecase so other modules (e.g. iam) can depend on it.
func Register(rg *gin.RouterGroup, db *pgxpool.Pool, rdb *redis.Client, cfg *config.Config) usecase.RoleUsecase {
	repo := repository.NewPostgresRoleRepository(db)
	uc := usecase.NewRoleUsecase(repo)
	h := handler.NewRoleHandler(uc, rdb)

	roles := rg.Group("/roles")
	roles.Use(middleware.Auth(cfg.JWTSecret, nil))
	{
		roles.GET("", middleware.RequirePermission(rdb, uc, "role:read"), h.GetAll)
		roles.GET("/:id", middleware.RequirePermission(rdb, uc, "role:read"), h.GetByID)
		roles.POST("", middleware.RequirePermission(rdb, uc, "role:create"), h.Create)
		roles.PUT("/:id", middleware.RequirePermission(rdb, uc, "role:update"), h.Update)
		roles.DELETE("/:id", middleware.RequirePermission(rdb, uc, "role:delete"), h.Delete)

		roles.GET("/users/:user_id", middleware.RequirePermission(rdb, uc, "role:read"), h.GetUserRoles)
		roles.POST("/:id/users/:user_id", middleware.RequirePermission(rdb, uc, "role:assign"), h.AssignToUser)
		roles.DELETE("/:id/users/:user_id", middleware.RequirePermission(rdb, uc, "role:assign"), h.RevokeFromUser)
	}

	return uc
}
