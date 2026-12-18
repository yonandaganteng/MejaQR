package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/mejaqr/backend/internal/service"
)

const AuthCookieName = "mejaqr_token"

type contextKey string

const ownerClaimsKey contextKey = "owner_claims"

func RequireOwnerAuth(authSvc *service.AuthService) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rawToken := extractToken(r)
			if rawToken == "" {
				writeUnauthorized(w)
				return
			}

			claims, err := authSvc.ParseToken(rawToken)
			if err != nil {
				writeUnauthorized(w)
				return
			}

			ctx := context.WithValue(r.Context(), ownerClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func OwnerFromContext(ctx context.Context) (*service.OwnerClaims, bool) {
	claims, ok := ctx.Value(ownerClaimsKey).(*service.OwnerClaims)
	return claims, ok && claims != nil
}

func extractToken(r *http.Request) string {
	authHeader := strings.TrimSpace(r.Header.Get("Authorization"))
	if strings.HasPrefix(strings.ToLower(authHeader), "bearer ") {
		return strings.TrimSpace(authHeader[7:])
	}
	if c, err := r.Cookie(AuthCookieName); err == nil {
		return strings.TrimSpace(c.Value)
	}
	return ""
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"autentikasi diperlukan"}`))
}
