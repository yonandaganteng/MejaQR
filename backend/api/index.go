package handler

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"

	"github.com/mejaqr/backend/internal/config"
	"github.com/mejaqr/backend/internal/database"
	apihandler "github.com/mejaqr/backend/internal/handler"
	"github.com/mejaqr/backend/internal/server"
)

var (
	initOnce   sync.Once
	appHandler http.Handler
	initErr    error
)

func initServer() {
	cfg, err := config.Load()
	if err != nil {
		initErr = err
		log.Printf("serverless config error: %v", err)
		return
	}

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Printf("serverless upload dir warning (%s): %v", cfg.UploadDir, err)
	}

	pool, err := database.NewPostgresPool(context.Background(), cfg.DatabaseURL, cfg.DBSimpleProtocol)
	if err != nil {
		initErr = err
		log.Printf("serverless database error: %v", err)
		return
	}

	appHandler = server.NewHandler(cfg, pool)
}

func Handler(w http.ResponseWriter, r *http.Request) {
	initOnce.Do(initServer)
	if initErr != nil {
		apihandler.WriteError(w, http.StatusInternalServerError, "server initialization failed")
		return
	}
	appHandler.ServeHTTP(w, r)
}
