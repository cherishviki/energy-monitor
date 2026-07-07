 package redis
 
 import (
 	"context"
 	"fmt"
 	"log"
 
 	"github.com/redis/go-redis/v9"
 
 	"github.com/energy-monitor/backend/pkg/config"
 )
 
 func NewRedis(cfg *config.RedisConfig) (*redis.Client, error) {
 	addr := fmt.Sprintf("%s:%s", cfg.Host, cfg.Port)
 	rdb := redis.NewClient(&redis.Options{Addr: addr, DB: 0})
 	if err := rdb.Ping(context.Background()).Err(); err != nil {
 		return nil, fmt.Errorf("failed to connect to redis: %w", err)
 	}
 	log.Println("Redis connected")
 	return rdb, nil
 }
