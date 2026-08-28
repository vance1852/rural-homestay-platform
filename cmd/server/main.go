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

	"github.com/vance1852/rural-homestay-platform/internal/config"
	"github.com/vance1852/rural-homestay-platform/internal/httpapi"
	"github.com/vance1852/rural-homestay-platform/internal/repository/postgres"
	"github.com/vance1852/rural-homestay-platform/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("failed to load config: %w", err)
	}

	db, err := postgres.New(cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}
	defer db.Close()

	userRepo := postgres.NewUserRepository(db)
	sessionRepo := postgres.NewSessionRepository(db)
	propertyRepo := postgres.NewPropertyRepository(db)
	bookingRepo := postgres.NewBookingRepository(db)
	auditRepo := postgres.NewAuditRepository(db)

	authService := service.NewAuthService(db, userRepo, sessionRepo, cfg.SessionTTL)
	bookingService := service.NewBookingService(db, bookingRepo, propertyRepo, auditRepo)

	server := httpapi.NewServer(authService, bookingService)

	httpServer := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: server,
	}

	go func() {
		log.Printf("starting server on :%s", cfg.ServerPort)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		return fmt.Errorf("server shutdown error: %w", err)
	}

	log.Println("server stopped gracefully")
	return nil
}
