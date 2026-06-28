package place

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	assetusecase "github.com/yourusername/go-boilerplate/internal/asset/usecase"
	"github.com/yourusername/go-boilerplate/internal/place/handler"
	"github.com/yourusername/go-boilerplate/internal/place/repository"
	"github.com/yourusername/go-boilerplate/internal/place/usecase"
	"github.com/yourusername/go-boilerplate/internal/shared/config"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
)

// Register wires up the place module and mounts its routes.
// assetUC is injected so place endpoints can hydrate assets without importing the asset module's internals.
func Register(rg *gin.RouterGroup, db *gorm.DB, _ *redis.Client, cfg *config.Config, assetUC assetusecase.AssetUsecase) {
	repo := repository.NewPostgresPlaceRepository(db)
	uc := usecase.NewPlaceUsecase(repo, assetUC)
	h := handler.NewPlaceHandler(uc)

	places := rg.Group("/places")
	{
		// Public: no auth required for browsing
		places.GET("", h.GetAll)
		places.GET("/:id", h.GetByID)

		// Protected: requires JWT
		places.POST("", middleware.Auth(cfg.JWTSecret, nil), h.Create)
	}
}
