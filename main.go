package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jimohabdol/goroutine-lab/api"
	"github.com/jimohabdol/goroutine-lab/models"
	"github.com/jimohabdol/goroutine-lab/repository"
	"github.com/jimohabdol/goroutine-lab/service"
	"github.com/jimohabdol/goroutine-lab/worker"

	"github.com/go-redis/redis/v8"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	db, err := initDB()
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	redisClient, err := initRedis()
	if err != nil {
		log.Fatalf("Failed to connect to Redis: %v", err)
	}

	jobRepo := repository.NewJobRespository(db)
	queueRepo := repository.NewQueueRepository(redisClient)

	jobService := service.NewJobService(jobRepo, queueRepo)

	workerPool := worker.NewWorkerPool(jobService, queueRepo)

	handler := api.NewHandler(jobService)
	mux := api.SetupRoutes(handler)

	// start server
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	numWorkers := 5
	workerPool.Start(ctx, numWorkers)

	go func() {
		log.Println("Server starting on :8080")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	gracefulShutdown(server, workerPool, cancel)
}

func initDB() (*gorm.DB, error) {
	dsn := "host=localhost user=jobqueue password=jobqueue123 dbname=jobqueue port=5432 sslmode=disable TimeZone=UTC"
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&models.Job{}); err != nil {
		return nil, fmt.Errorf("failed to migrate: %w", err)
	}

	log.Println("Database connected")
	return db, nil
}

func initRedis() (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}

	log.Println("Redis connected")
	return client, nil
}

func gracefulShutdown(server *http.Server, workerPool worker.WorkerPool, cancel context.CancelFunc) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}

	workerPool.Stop()

	log.Println("Server exited")
}
