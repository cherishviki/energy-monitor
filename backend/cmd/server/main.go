package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"

	"github.com/energy-monitor/backend/internal/api/router"
	"github.com/energy-monitor/backend/migrations"
	database "github.com/energy-monitor/backend/pkg/database"

	"github.com/energy-monitor/backend/internal/repository/postgres"
	"github.com/energy-monitor/backend/internal/repository/tdengine"
	"github.com/energy-monitor/backend/pkg/config"
	"github.com/energy-monitor/backend/pkg/redis"
)

func main() {
	// Load config
	cfgPath := "config/config.yaml"
	if env := os.Getenv("CONFIG_PATH"); env != "" {
		cfgPath = env
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	// Connect PostgreSQL
	pgDB, err := database.NewPostgres(&cfg.Database)
	if err != nil {
		log.Printf("WARNING: PostgreSQL not available: %v", err)
		pgDB = nil
	}

	// Run migrations
	if pgDB != nil {
		if err := database.RunMigrations(pgDB, migrations.Files); err != nil {
			log.Fatalf("migration failed: %v", err)
		}
	} else {
		log.Println("WARNING: skipping migrations because DB is nil")
	}

	// Connect Redis
	rdb, err := redis.NewRedis(&cfg.Redis)
	if err != nil {
		log.Printf("WARNING: Redis not available: %v", err)
	}
	_ = rdb

	// Connect TDengine
	var tdRepo *tdengine.ReadingRepo
	_ = tdRepo

	// Init repos
	pgRepo := postgres.NewAllRepos(pgDB)

	// Setup Gin
	r := gin.Default()
	router.Setup(r, cfg, pgRepo, tdRepo)

	// Start server
	addr := fmt.Sprintf(":%s", cfg.Server.Port)
	log.Printf("Server starting on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
