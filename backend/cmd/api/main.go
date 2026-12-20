package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mejaqr/backend/pkg/config"
	"github.com/mejaqr/backend/pkg/database"
	"github.com/mejaqr/backend/pkg/repository"
	"github.com/mejaqr/backend/pkg/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	ctx := context.Background()
	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL, cfg.DBSimpleProtocol)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	defer pool.Close()

	schemaCtx, cancelSchema := context.WithTimeout(ctx, 10*time.Second)
	if err := repository.NewMediaRepository(pool).EnsureSchema(schemaCtx); err != nil {
		cancelSchema()
		log.Fatalf("ensure media_assets schema error: %v", err)
	}
	cancelSchema()

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           server.NewHandler(cfg, pool),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("MejaQR API berjalan di :%s", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown error: %v", err)
	}
}
