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

	"github.com/yourusername/go-boilerplate/internal/iam"
	"github.com/yourusername/go-boilerplate/internal/role"
	"github.com/yourusername/go-boilerplate/internal/shared/cache"
	"github.com/yourusername/go-boilerplate/internal/shared/config"
	"github.com/yourusername/go-boilerplate/internal/shared/database"
	"github.com/yourusername/go-boilerplate/internal/user"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect postgres: %v", err)
	}
	defer db.Close()

	rdb := cache.NewRedis(cfg.RedisURL)
	defer rdb.Close()

	server := NewServer(cfg, db, rdb)

	// Register modules — role must be registered before iam/user so the
	// RoleUsecase can be injected as DefaultRoleAssigner and PermissionFetcher.
	roleUC := role.Register(server.RouterGroup(), db, rdb, cfg)
	iam.Register(server.RouterGroup(), db, rdb, cfg, roleUC)
	user.Register(server.RouterGroup(), db, rdb, cfg, roleUC)

	log.Printf("server running on :%s", cfg.Port)
	if err := server.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
