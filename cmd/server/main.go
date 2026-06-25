package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/rs/zerolog/log"
	"github.com/vigil/backend/internal/api"
	"github.com/vigil/backend/internal/config"
	"github.com/vigil/backend/internal/repository"
	"github.com/vigil/backend/internal/services"
	ws "github.com/vigil/backend/internal/websocket"
	"github.com/vigil/backend/pkg/database"
	jwtpkg "github.com/vigil/backend/pkg/jwt"
	"github.com/vigil/backend/pkg/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("load config")
	}

	logger.Init(cfg.Env)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	db, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal().Err(err).Msg("connect database")
	}
	defer db.Close()

	jwtMgr := jwtpkg.NewManager(cfg.JWTSecret, cfg.JWTExpiry, cfg.JWTRefreshExpiry)

	hub := ws.NewHub()
	go hub.Run()

	userRepo := repository.NewUserRepository(db)
	serverRepo := repository.NewServerRepository(db)
	metricRepo := repository.NewMetricRepository(db)
	serviceRepo := repository.NewServiceRepository(db)

	authSvc := services.NewAuthService(userRepo, jwtMgr)
	serverSvc := services.NewServerService(serverRepo, metricRepo, serviceRepo)
	metricSvc := services.NewMetricService(serverRepo, metricRepo, serviceRepo, hub)

	router := api.NewRouter(api.Deps{
		DB:            db,
		JWT:           jwtMgr,
		Hub:           hub,
		AuthService:   authSvc,
		ServerService: serverSvc,
		MetricService: metricSvc,
	}, cfg.AllowedOrigins)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Stale server checker — marks servers offline if no heartbeat for 2m
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			if err := serverRepo.MarkOfflineIfStale(context.Background()); err != nil {
				log.Error().Err(err).Msg("mark stale servers offline")
			}
		}
	}()

	go func() {
		log.Info().Str("addr", srv.Addr).Msg("vigil server starting")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("shutting down...")
	shutCtx, shutCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutCancel()
	srv.Shutdown(shutCtx)
}
