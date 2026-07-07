 package main
 
 import (
 	"fmt"
 	"log"
 	"os"
 
 	"github.com/gin-gonic/gin"
 
 	"github.com/energy-monitor/backend/internal/api/router"
 	database "github.com/energy-monitor/backend/pkg/database"
 
 	"github.com/energy-monitor/backend/pkg/config"
 	"github.com/energy-monitor/backend/pkg/redis"
 	"github.com/energy-monitor/backend/internal/repository/postgres"
 	"github.com/energy-monitor/backend/internal/repository/tdengine"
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
