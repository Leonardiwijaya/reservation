package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "reservation/docs"
	"reservation/internal/config"
	"reservation/internal/database"
	"reservation/internal/logger"
	"reservation/internal/redis"
	"reservation/internal/repository"
	"reservation/internal/route"
	"reservation/internal/service"
	"reservation/internal/validation"
	"reservation/internal/worker"
)

// @title Reservation API
// @version 1.0
// @description REST API for room reservation and booking management.

// @host localhost:8080

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	validation.RegisterFieldNames()

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	slog.SetDefault(logger.New(cfg.GinMode))

	redisClient, err := redis.NewRedis(
		context.Background(),
		cfg.RedisURL,
		cfg.RedisPassword,
		cfg.RedisDB,
	)
	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err := redisClient.Close(); err != nil {
			slog.Error("failed to close redis connection", "error", err)
		}
	}()

	databaseURL := os.Getenv("DATABASE_URL")

	db, err := database.NewPostgres(databaseURL)
	if err != nil {
		log.Fatal(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}

	database.LogConnectionStats(sqlDB)

	defer func() {
		if err := database.ClosePostgres(db); err != nil {
			slog.Error("failed to close database connection", "error", err)
		}
	}()

	bookingRepository := repository.NewBookingRepository(db)
	bookingService := service.NewBookingService(bookingRepository)

	router, err := route.SetupRouter(db, redisClient, cfg)
	if err != nil {
		log.Fatal(err)
	}

	for _, route := range router.Routes() {
		fmt.Println(route.Method, route.Path)
	}

	signalCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go database.StartConnectionStats(ctx, sqlDB)

	bookingWorker := worker.NewBookingWorker(bookingService)

	workerDone := make(chan struct{})

	go func() {
		defer close(workerDone)
		bookingWorker.Start(ctx)
	}()

	server := &http.Server{
		Addr:              ":8080",
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)

	go func() {
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	select {
	case <-signalCtx.Done():
		slog.Info("shutdown signal received")

	case err := <-serverErr:
		slog.Error("HTTP server error", "error", err)
	}

	// Stop worker
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer shutdownCancel()

	// Shutdown HTTP server
	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("HTTP server shutdown error", "error", err)

		if err := server.Close(); err != nil {
			slog.Error("HTTP server close error", "error", err)
		}
	}

	// Wait for worker
	select {
	case <-workerDone:
		slog.Info("booking worker stopped")

	case <-shutdownCtx.Done():
		slog.Error("booking worker shutdown timeout")
	}

	slog.Info("application stopped")
}
