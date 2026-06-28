package main

import (
	"fmt"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/yourusername/go-boilerplate/docs"
	"github.com/yourusername/go-boilerplate/internal/shared/config"
	"github.com/yourusername/go-boilerplate/internal/shared/middleware"
)

type Server struct {
	cfg    *config.Config
	engine *gin.Engine
	db     *pgxpool.Pool
	rdb    *redis.Client
}

func NewServer(cfg *config.Config, db *pgxpool.Pool, rdb *redis.Client) *Server {
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	engine := gin.New()
	engine.Use(gin.Recovery())
	engine.Use(middleware.Logger())
	engine.Use(middleware.CORS())
	engine.Use(middleware.SecurityHeaders())

	// Swagger
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return &Server{cfg: cfg, engine: engine, db: db, rdb: rdb}
}

func (s *Server) RouterGroup() *gin.RouterGroup {
	return s.engine.Group("/api/v1")
}

func (s *Server) Run() error {
	return s.engine.Run(fmt.Sprintf(":%s", s.cfg.Port))
}
