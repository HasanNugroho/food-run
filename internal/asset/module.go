package asset

import (
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	"github.com/yourusername/go-boilerplate/internal/asset/handler"
	"github.com/yourusername/go-boilerplate/internal/asset/repository"
	"github.com/yourusername/go-boilerplate/internal/asset/usecase"
	"github.com/yourusername/go-boilerplate/internal/shared/config"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
	"github.com/yourusername/go-boilerplate/internal/shared/storage/r2"
)

// Register wires up the asset module and mounts its routes.
// Returns AssetUsecase so other modules (place, checkin) can inject it.
func Register(rg *gin.RouterGroup, db *gorm.DB, _ *redis.Client, cfg *config.Config, r2Client *r2.Client) usecase.AssetUsecase {
	repo := repository.NewPostgresAssetRepository(db)
	uc := usecase.NewAssetUsecase(repo, r2Client)
	h := handler.NewAssetHandler(uc)

	// DELETE /assets/:id — auth required, uploader only
	assets := rg.Group("/assets")
	assets.Use(middleware.Auth(cfg.JWTSecret, nil))
	{
		assets.DELETE("/:id", h.DeleteAsset)
	}

	// POST /places/:placeID/assets — nested under places, auth required
	places := rg.Group("/places")
	places.Use(middleware.Auth(cfg.JWTSecret, nil))
	{
		places.POST("/:placeID/assets", h.UploadPlaceAsset)
	}

	return uc
}
