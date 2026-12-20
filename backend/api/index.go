package handler

import (
	"context"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/mejaqr/backend/pkg/config"
	"github.com/mejaqr/backend/pkg/database"
	apihandler "github.com/mejaqr/backend/pkg/handler"
	"github.com/mejaqr/backend/pkg/repository"
	"github.com/mejaqr/backend/pkg/server"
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

	pool, err := database.NewPostgresPool(context.Background(), cfg.DatabaseURL, cfg.DBSimpleProtocol)
	if err != nil {
		initErr = err
		log.Printf("serverless database error: %v", err)
		return
	}

	schemaCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := repository.NewMediaRepository(pool).EnsureSchema(schemaCtx); err != nil {
		initErr = err
		log.Printf("serverless media_assets schema error: %v", err)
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
