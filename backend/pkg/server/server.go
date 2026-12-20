package server

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mejaqr/backend/pkg/config"
	"github.com/mejaqr/backend/pkg/handler"
	"github.com/mejaqr/backend/pkg/middleware"
	"github.com/mejaqr/backend/pkg/repository"
	"github.com/mejaqr/backend/pkg/service"
)

func isOriginAllowed(origin string, allowed []string) bool {
	normalized := strings.TrimRight(strings.TrimSpace(origin), "/")
	if normalized == "" {
		return false
	}

	for _, pattern := range allowed {
		p := strings.TrimRight(strings.TrimSpace(pattern), "/")
		if p == "" || p == "*" {
			continue
		}
		if strings.EqualFold(normalized, p) {
			return true
		}
		// Dukung pola wildcard terbatas ke prefix subdomain (mis. https://meja-qr-*.vercel.app)
		// Tolak wildcard multi-tenant terlalu luas seperti https://*.vercel.app
		if strings.Contains(p, "*") && strings.Count(p, "*") == 1 {
			prefix, suffix, ok := strings.Cut(p, "*")
			if !ok {
				continue
			}
			_, afterScheme, hasScheme := strings.Cut(prefix, "://")
			if !hasScheme || strings.TrimSpace(afterScheme) == "" {
				continue
			}
			if strings.HasPrefix(strings.ToLower(normalized), strings.ToLower(prefix)) &&
				strings.HasSuffix(strings.ToLower(normalized), strings.ToLower(suffix)) {
				return true
			}
		}
	}

	return false
}

func NewHandler(cfg *config.Config, pool *pgxpool.Pool) http.Handler {
	cafeRepo := repository.NewCafeRepository(pool)
	categoryRepo := repository.NewCategoryRepository(pool)
	menuRepo := repository.NewMenuRepository(pool)
	reviewRepo := repository.NewReviewRepository(pool)
	analyticsRepo := repository.NewAnalyticsRepository(pool)
	mediaRepo := repository.NewMediaRepository(pool)

	authSvc := service.NewAuthService(cfg.JWTSecret, cfg.JWTTTL)

	publicHandler := handler.NewPublicHandler(cafeRepo, categoryRepo, menuRepo, reviewRepo, analyticsRepo)
	authHandler := handler.NewAuthHandler(cafeRepo, authSvc, cfg.JWTTTL, cfg.CookieSecure)
	ownerCafeHandler := handler.NewOwnerCafeHandler(cafeRepo, mediaRepo)
	ownerCategoryHandler := handler.NewOwnerCategoryHandler(categoryRepo)
	ownerMenuHandler := handler.NewOwnerMenuHandler(menuRepo, mediaRepo)
	ownerReviewHandler := handler.NewOwnerReviewHandler(reviewRepo, analyticsRepo)
	uploadHandler := handler.NewUploadHandler(mediaRepo, cfg.MaxUploadBytes)

	r := chi.NewRouter()
	r.Use(chimw.RequestID)
	r.Use(chimw.RealIP)
	r.Use(chimw.Logger)
	r.Use(chimw.Recoverer)
	r.Use(chimw.Compress(5))
	r.Use(cors.Handler(cors.Options{
		AllowOriginFunc: func(_ *http.Request, origin string) bool {
			return isOriginAllowed(origin, cfg.CORSAllowedOrigins)
		},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "If-None-Match"},
		ExposedHeaders:   []string{"ETag", "Cache-Control"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	healthCheck := func(w http.ResponseWriter, r *http.Request) {
		if err := pool.Ping(r.Context()); err != nil {
			handler.WriteError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}
		handler.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	}
	r.Get("/health", healthCheck)
	r.Get("/healthz", healthCheck)

	r.Route("/api/v1", func(api chi.Router) {
		// Endpoint Publik Media WebP dari Neon PostgreSQL BYTEA
		api.Get("/media/{id}", uploadHandler.ServeMedia)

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
			owner.Delete("/media/{id}", uploadHandler.DeleteUnusedMedia)

			owner.Get("/reviews", ownerReviewHandler.List)
			owner.Patch("/reviews/{id}/resolve", ownerReviewHandler.Resolve)
			owner.Get("/analytics/summary", ownerReviewHandler.AnalyticsSummary)
		})
	})

	return r
}
