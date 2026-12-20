package handler

import (
	"errors"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/mejaqr/backend/pkg/middleware"
	"github.com/mejaqr/backend/pkg/repository"
	"github.com/mejaqr/backend/pkg/service"
)

type AuthHandler struct {
	cafes        *repository.CafeRepository
	authSvc      *service.AuthService
	cookieTTL    time.Duration
	cookieSecure bool
}

func NewAuthHandler(
	cafes *repository.CafeRepository,
	authSvc *service.AuthService,
	cookieTTL time.Duration,
	cookieSecure bool,
) *AuthHandler {
	return &AuthHandler{
		cafes:        cafes,
		authSvc:      authSvc,
		cookieTTL:    cookieTTL,
		cookieSecure: cookieSecure,
	}
}

type registerRequest struct {
	CafeName       string `json:"cafe_name"`
	Slug           string `json:"slug"`
	WhatsappNumber string `json:"whatsapp_number"`
	Email          string `json:"email"`
	Password       string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	cafeName := strings.TrimSpace(req.CafeName)
	email := strings.TrimSpace(strings.ToLower(req.Email))
	waNumber := strings.TrimSpace(req.WhatsappNumber)
	slug := Slugify(req.Slug)
	if slug == "" {
		slug = Slugify(cafeName)
	}

	if cafeName == "" || slug == "" || email == "" || len(req.Password) < 8 {
		WriteError(w, http.StatusBadRequest, "nama kafe, email, dan password minimal 8 karakter wajib diisi")
		return
	}
	if len(req.Password) > 72 {
		WriteError(w, http.StatusBadRequest, "Password maksimal 72 karakter.")
		return
	}
	if utf8.RuneCountInString(cafeName) > 120 || len(slug) > 80 || len(waNumber) > 20 || len(email) > 255 {
		WriteError(w, http.StatusBadRequest, "Panjang data pendaftaran melebihi batas yang diizinkan.")
		return
	}

	hash, err := h.authSvc.HashPassword(req.Password)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memproses password")
		return
	}

	cafe, err := h.cafes.CreateWithDefaultCategories(r.Context(), repository.CreateCafeParams{
		Slug:           slug,
		Name:           cafeName,
		WhatsappNumber: waNumber,
		OwnerEmail:     email,
		PasswordHash:   hash,
	})
	if IsUniqueViolation(err) {
		WriteError(w, http.StatusConflict, "email atau slug kafe sudah terdaftar")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal mendaftarkan kafe")
		return
	}

	token, err := h.authSvc.GenerateToken(cafe.ID, cafe.Slug, email)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal membuat sesi login")
		return
	}

	h.setSessionCookie(w, token)
	WriteJSON(w, http.StatusCreated, map[string]any{
		"token": token,
		"cafe":  cafe,
	})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	email := strings.TrimSpace(strings.ToLower(req.Email))
	if email == "" || req.Password == "" {
		WriteError(w, http.StatusBadRequest, "email dan password wajib diisi")
		return
	}

	rec, err := h.cafes.GetAuthByEmail(r.Context(), email)
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusUnauthorized, "email atau password salah")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memeriksa akun")
		return
	}
	if !rec.IsActive {
		WriteError(w, http.StatusUnauthorized, "email atau password salah")
		return
	}

	if !h.authSvc.VerifyPassword(rec.PasswordHash, req.Password) {
		WriteError(w, http.StatusUnauthorized, "email atau password salah")
		return
	}

	token, err := h.authSvc.GenerateToken(rec.Cafe.ID, rec.Cafe.Slug, rec.OwnerEmail)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal membuat sesi login")
		return
	}

	h.setSessionCookie(w, token)
	WriteJSON(w, http.StatusOK, map[string]any{
		"token": token,
		"cafe":  rec.Cafe,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.AuthCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
	WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	cafe, err := h.cafes.GetByID(r.Context(), claims.CafeID)
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "kafe tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memuat profil kafe")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"email": claims.Email,
		"cafe":  cafe,
	})
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.AuthCookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(h.cookieTTL.Seconds()),
		HttpOnly: true,
		Secure:   h.cookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}
