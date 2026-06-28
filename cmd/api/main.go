// @title           Go Boilerplate API
// @version         1.0
// @description     Clean Architecture + Modular Golang Boilerplate
// @host            localhost:8080
// @BasePath        /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
package main

import (
	"log"

	"github.com/yourusername/go-boilerplate/internal/asset"
	"github.com/yourusername/go-boilerplate/internal/iam"
	"github.com/yourusername/go-boilerplate/internal/place"
	"github.com/yourusername/go-boilerplate/internal/role"
	"github.com/yourusername/go-boilerplate/internal/shared/cache"
	"github.com/yourusername/go-boilerplate/internal/shared/config"
	"github.com/yourusername/go-boilerplate/internal/shared/database"
	"github.com/yourusername/go-boilerplate/internal/shared/storage/r2"
	"github.com/yourusername/go-boilerplate/internal/user"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("failed to get sql.DB: %v", err)
	}
	defer sqlDB.Close()

	rdb := cache.NewRedis(cfg.RedisURL)
	defer rdb.Close()

	server := NewServer(cfg, db, rdb)

	r2Client, err := r2.NewClient(r2.Config{
		AccountID:       cfg.R2AccountID,
		AccessKeyID:     cfg.R2AccessKeyID,
		SecretAccessKey: cfg.R2SecretAccessKey,
		Bucket:          cfg.R2Bucket,
		PublicBase:      cfg.R2PublicBase,
	})
	if err != nil {
		log.Fatalf("failed to init R2 client: %v", err)
	}

	// Register modules — role must be registered before iam/user so the
	// RoleUsecase can be injected as DefaultRoleAssigner and PermissionFetcher.
	roleUC := role.Register(server.RouterGroup(), db, rdb, cfg)
	iam.Register(server.RouterGroup(), db, rdb, cfg, roleUC)
	user.Register(server.RouterGroup(), db, rdb, cfg, roleUC)

	assetUC := asset.Register(server.RouterGroup(), db, rdb, cfg, r2Client)
	place.Register(server.RouterGroup(), db, rdb, cfg, assetUC)

	log.Printf("server running on :%s", cfg.Port)
	if err := server.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
