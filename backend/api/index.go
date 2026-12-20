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
	initMu     sync.Mutex
	appHandler http.Handler
)

func getHandler() (http.Handler, error) {
	initMu.Lock()
	defer initMu.Unlock()

	if appHandler != nil {
		return appHandler, nil
	}

	cfg, err := config.Load()
	if err != nil {
		log.Printf("serverless config error: %v", err)
		return nil, err
	}

	pool, err := database.NewPostgresPool(context.Background(), cfg.DatabaseURL, cfg.DBSimpleProtocol)
	if err != nil {
		log.Printf("serverless database error: %v", err)
		return nil, err
	}

	schemaCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := repository.NewMediaRepository(pool).EnsureSchema(schemaCtx); err != nil {
		pool.Close()
		log.Printf("serverless media_assets schema error: %v", err)
		return nil, err
	}

	appHandler = server.NewHandler(cfg, pool)
	return appHandler, nil
}

func Handler(w http.ResponseWriter, r *http.Request) {
	h, err := getHandler()
	if err != nil {
		apihandler.WriteError(w, http.StatusInternalServerError, "server initialization failed")
		return
	}
	h.ServeHTTP(w, r)
}
