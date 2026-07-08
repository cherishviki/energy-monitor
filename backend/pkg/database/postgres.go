 package database
 
 import (
 	"database/sql"
 	"fmt"
 	"log"
 	"time"
 
 	_ "github.com/lib/pq"
 
 	"github.com/energy-monitor/backend/pkg/config"
 )
 
 func NewPostgres(cfg *config.DatabaseConfig) (*sql.DB, error) {
 	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
 		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName)
 	db, err := sql.Open("postgres", dsn)
 	if err != nil {
 		return nil, fmt.Errorf("failed to open postgres: %w", err)
 	}
 
 	var pingErr error
 	for i := 0; i < 30; i++ {
 		pingErr = db.Ping()
 		if pingErr == nil {
 			break
 		}
 		log.Printf("Waiting for PostgreSQL... attempt %d/30: %v", i+1, pingErr)
 		time.Sleep(2 * time.Second)
 	}
 	if pingErr != nil {
 		return nil, fmt.Errorf("failed to ping postgres after 30 retries: %w", pingErr)
 	}
 
 	db.SetMaxOpenConns(25)
 	db.SetMaxIdleConns(5)
 	log.Println("PostgreSQL connected")
 	return db, nil
 }
