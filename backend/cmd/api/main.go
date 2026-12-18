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

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/mejaqr/backend/internal/config"
	"github.com/mejaqr/backend/internal/database"
	"github.com/mejaqr/backend/internal/handler"
	"github.com/mejaqr/backend/internal/middleware"
	"github.com/mejaqr/backend/internal/repository"
	"github.com/mejaqr/backend/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	if err := os.MkdirAll(cfg.UploadDir, 0o755); err != nil {
		log.Fatalf("create upload dir error: %v", err)
	}

	ctx := context.Background()
	pool, err := database.NewPostgresPool(ctx, cfg.DatabaseURL, cfg.DBSimpleProtocol)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}
	defer pool.Close()

	cafeRepo := repository.NewCafeRepository(pool)
	categoryRepo := repository.NewCategoryRepository(pool)
	menuRepo := repository.NewMenuRepository(pool)
	reviewRepo := repository.NewReviewRepository(pool)
	analyticsRepo := repository.NewAnalyticsRepository(pool)

	authSvc := service.NewAuthService(cfg.JWTSecret, cfg.JWTTTL)

	publicHandler := handler.NewPublicHandler(cafeRepo, categoryRepo, menuRepo, reviewRepo, analyticsRepo)
	authHandler := handler.NewAuthHandler(cafeRepo, authSvc, cfg.JWTTTL, cfg.CookieSecure)
	ownerCafeHandler := handler.NewOwnerCafeHandler(cafeRepo)
	ownerCategoryHandler := handler.NewOwnerCategoryHandler(categoryRepo)
	ownerMenuHandler := handler.NewOwnerMenuHandler(menuRepo)
	ownerReviewHandler := handler.NewOwnerReviewHandler(reviewRepo, analyticsRepo)
	uploadHandler := handler.NewUploadHandler(cfg.UploadDir, cfg.MaxUploadBytes)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Compress(5))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "If-None-Match"},
		ExposedHeaders:   []string{"ETag", "Cache-Control"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			handler.WriteError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		handler.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Static media WebP dengan cache agresif (nama file unik ber-timestamp + UUID)
	fileServer := http.StripPrefix("/uploads/", http.FileServer(http.Dir(cfg.UploadDir)))
	r.Get("/uploads/*", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		fileServer.ServeHTTP(w, r)
	})

	r.Route("/api/v1", func(api chi.Router) {
		// Endpoint Publik Katalog (tanpa login pelanggan)
		api.Get("/public/cafes/{slug}", publicHandler.GetCafeCatalog)
		api.Post("/public/cafes/{slug}/reviews", publicHandler.SubmitReview)
		api.Post("/public/cafes/{slug}/events", publicHandler.TrackEvent)

		// Endpoint Autentikasi Owner
		api.Route("/auth", func(auth chi.Router) {
			auth.Post("/register", authHandler.Register)
			auth.Post("/login", authHandler.Login)
			auth.Post("/logout", authHandler.Logout)

			auth.Group(func(protected chi.Router) {
				protected.Use(middleware.RequireOwnerAuth(authSvc))
				protected.Get("/me", authHandler.Me)
			})
		})

		// Endpoint Dashboard Owner (JWT Protected)
		api.Route("/owner", func(owner chi.Router) {
			owner.Use(middleware.RequireOwnerAuth(authSvc))

			owner.Get("/cafe", ownerCafeHandler.Get)
			owner.Patch("/cafe", ownerCafeHandler.Update)

			owner.Get("/categories", ownerCategoryHandler.List)
			owner.Post("/categories", ownerCategoryHandler.Create)
			owner.Patch("/categories/{id}", ownerCategoryHandler.Update)
			owner.Delete("/categories/{id}", ownerCategoryHandler.Delete)

			owner.Get("/menu-items", ownerMenuHandler.List)
			owner.Post("/menu-items", ownerMenuHandler.Create)
			owner.Patch("/menu-items/{id}", ownerMenuHandler.Update)
			owner.Patch("/menu-items/{id}/sold-out", ownerMenuHandler.ToggleSoldOut)
			owner.Delete("/menu-items/{id}", ownerMenuHandler.Delete)

			owner.Post("/uploads/image", uploadHandler.UploadImage)

			owner.Get("/reviews", ownerReviewHandler.List)
			owner.Patch("/reviews/{id}/resolve", ownerReviewHandler.Resolve)
			owner.Get("/analytics/summary", ownerReviewHandler.AnalyticsSummary)
		})
	})

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           r,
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
