// @title           Go REST API Boilerplate
// @version         1.0
// @description     Production-ready REST API with Clean Architecture, JWT Auth, PostgreSQL, Redis & more.
// @termsOfService  http://swagger.io/terms/

// @contact.name   Your Name
// @contact.url    https://github.com/afidyoga
// @contact.email  your@email.com

// @license.name  MIT
// @license.url   https://opensource.org/licenses/MIT

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and JWT token.
package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/afidyoga/go-restapi-boilerplate/internal/config"
	"github.com/afidyoga/go-restapi-boilerplate/internal/handler/http/v1"
	"github.com/afidyoga/go-restapi-boilerplate/internal/repository/postgres"
	"github.com/afidyoga/go-restapi-boilerplate/internal/service"
	"github.com/afidyoga/go-restapi-boilerplate/pkg/database"
	"github.com/afidyoga/go-restapi-boilerplate/pkg/logger"
)

func main() {
	// ── Load configuration ─────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to load config: %v\n", err)
		os.Exit(1)
	}

	// ── Initialize structured logger ───────────────────────────────
	log := logger.New(cfg.Log.Level, cfg.Log.Format)
	log.Info().Str("env", cfg.App.Env).Msg("starting application")

	// ── Connect to PostgreSQL ──────────────────────────────────────
	db, err := database.NewPostgres(cfg.Postgres)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to postgres")
	}
	defer db.Close()
	log.Info().Msg("connected to postgres")

	// ── Connect to Redis ───────────────────────────────────────────
	rdb, err := database.NewRedis(cfg.Redis)
	if err != nil {
		log.Fatal().Err(err).Msg("failed to connect to redis")
	}
	defer rdb.Close()
	log.Info().Msg("connected to redis")

	// ── Run database migrations ────────────────────────────────────
	if err := database.RunMigrations(cfg.Postgres.DSN(), "migrations"); err != nil {
		log.Fatal().Err(err).Msg("migration failed")
	}
	log.Info().Msg("migrations applied")

	// ── Wire dependencies (Repos → Services → Handlers) ───────────
	repos    := postgres.NewRepositories(db)
	services := service.NewServices(service.Deps{
		Repos:  repos,
		Redis:  rdb,
		Config: cfg,
		Logger: log,
	})
	router := v1.NewRouter(services, cfg, log)

	// ── HTTP server with graceful shutdown ─────────────────────────
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.App.Port),
		Handler:      router,
		ReadTimeout:  cfg.App.ReadTimeout,
		WriteTimeout: cfg.App.WriteTimeout,
		IdleTimeout:  cfg.App.IdleTimeout,
	}

	// Start server in goroutine
	serverErr := make(chan error, 1)
	go func() {
		log.Info().Str("addr", srv.Addr).Msg("http server started")
		if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Wait for interrupt signal or server error
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		log.Fatal().Err(err).Msg("server error")
	case sig := <-quit:
		log.Info().Str("signal", sig.String()).Msg("shutting down gracefully")
	}

	// Graceful shutdown with 30s timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("server forced to shutdown")
	}
	log.Info().Msg("server stopped")
}
