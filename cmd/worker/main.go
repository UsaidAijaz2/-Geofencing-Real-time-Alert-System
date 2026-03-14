package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/dewanshpatle/geofence-alert/internal/db"
	"github.com/dewanshpatle/geofence-alert/internal/kafka"
	local_redis "github.com/dewanshpatle/geofence-alert/internal/redis"
	"github.com/dewanshpatle/geofence-alert/internal/worker"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	if err := db.InitDB(); err != nil {
		log.Fatalf("Worker DB init failed: %v", err)
	}
	defer db.CloseDB()

	if err := local_redis.InitRedis(); err != nil {
		log.Fatalf("Worker Redis init failed: %v", err)
	}
	defer local_redis.CloseRedis()

	kafka.InitKafka()
	defer kafka.CloseKafka()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Catch graceful shutdown
	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigs
		log.Println("Shutting down worker...")
		cancel()
	}()

	worker.StartProcessing(ctx)
}
