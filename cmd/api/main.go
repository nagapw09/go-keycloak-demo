package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	"github.com/Fullstack/examples/go-keycloak-demo/internal/application/auth"
	"github.com/Fullstack/examples/go-keycloak-demo/internal/infrastructure/config"
	"github.com/Fullstack/examples/go-keycloak-demo/internal/infrastructure/httpapi"
	"github.com/Fullstack/examples/go-keycloak-demo/internal/infrastructure/httpapi/middleware"
	"github.com/Fullstack/examples/go-keycloak-demo/internal/infrastructure/keycloak"
	"github.com/Fullstack/examples/go-keycloak-demo/internal/infrastructure/postgres"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("ping database: %v", err)
	}

	userRepo := postgres.NewUserRepository(db)
	authService := auth.NewService(userRepo)

	verifier, err := keycloak.NewTokenVerifier(context.Background(), cfg.KeycloakIssuerURL)
	if err != nil {
		log.Fatalf("init keycloak verifier: %v", err)
	}

	authMiddleware := middleware.NewAuthMiddleware(verifier)
	handler := httpapi.NewHandler(cfg, authService, authMiddleware)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.Router(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("HTTP API started on :%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen and serve: %v", err)
		}
	}()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	<-ctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown error: %v", err)
	}
}
