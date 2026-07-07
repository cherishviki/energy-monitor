 package database
 
 import (
 	"database/sql"
 	"fmt"
 	"log"
 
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
 	if err := db.Ping(); err != nil {
 		return nil, fmt.Errorf("failed to ping postgres: %w", err)
 	}
 	db.SetMaxOpenConns(25)
 	db.SetMaxIdleConns(5)
 	log.Println("PostgreSQL connected")
 	return db, nil
 }
