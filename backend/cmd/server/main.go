package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/job-match/backend/internal/config"
	"github.com/job-match/backend/internal/infra/cache"
	"github.com/job-match/backend/internal/infra/database"
	"github.com/job-match/backend/internal/infra/identity"
	"github.com/job-match/backend/internal/infra/messaging"
	"github.com/job-match/backend/internal/infra/storage"
	notificationService "github.com/job-match/backend/internal/module/notification/service"
	notificationWorker "github.com/job-match/backend/internal/module/notification/worker"
	"github.com/job-match/backend/internal/router"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	var logger *zap.Logger
	var level zapcore.Level
	if err := level.UnmarshalText([]byte(cfg.Server.LogLevel)); err != nil {
		level = zap.InfoLevel // fallback default
		if cfg.Server.Env == "development" {
			level = zap.DebugLevel
		}
	}

	if cfg.Server.Env == "development" {
		config := zap.NewDevelopmentConfig()
		config.Level = zap.NewAtomicLevelAt(level)
		logger, _ = config.Build()
	} else {
		config := zap.NewProductionConfig()
		config.Level = zap.NewAtomicLevelAt(level)
		logger, _ = config.Build()
	}
	defer logger.Sync()

	db, err := database.NewPostgres(cfg.Database)
	if err != nil {
		logger.Fatal("postgres", zap.Error(err))
	}

	rdb := cache.NewRedis(cfg.Redis)
	if err := cache.Ping(context.Background(), rdb); err != nil {
		logger.Fatal("redis", zap.Error(err))
	}

	nc, err := messaging.NewNATS(cfg.NATS)
	if err != nil {
		logger.Fatal("nats", zap.Error(err))
	}
	defer nc.Close()

	mc, err := storage.NewMinIO(cfg.MinIO)
	if err != nil {
		logger.Fatal("minio", zap.Error(err))
	}

	kc := identity.NewKeycloak(cfg.Keycloak)

	// Inicializa e inicia o Worker de Notificações
	emailSvc := notificationService.NewEmailService(cfg.Mail, logger)
	notifWorker := notificationWorker.NewNotificationWorker(db, nc, emailSvc, logger)
	notifWorker.Start()
	defer notifWorker.Stop()

	r := router.New(router.Deps{
		Config:   cfg,
		DB:       db,
		Redis:    rdb,
		NATS:     nc,
		MinIO:    mc,
		Keycloak: kc,
		Logger:   logger,
	})

	srv := &http.Server{
		Addr:         ":" + cfg.Server.Port,
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		logger.Info("server started", zap.String("port", cfg.Server.Port))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("server", zap.Error(err))
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("graceful shutdown failed", zap.Error(err))
	}
	logger.Info("server stopped")
}
