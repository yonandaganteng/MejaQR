package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/mejaqr/backend/pkg/model"
	"github.com/mejaqr/backend/pkg/repository"
	"github.com/mejaqr/backend/pkg/service"
)

type PublicHandler struct {
	cafes      *repository.CafeRepository
	categories *repository.CategoryRepository
	menus      *repository.MenuRepository
	reviews    *repository.ReviewRepository
	analytics  *repository.AnalyticsRepository
}

func NewPublicHandler(
	cafes *repository.CafeRepository,
	categories *repository.CategoryRepository,
	menus *repository.MenuRepository,
	reviews *repository.ReviewRepository,
	analytics *repository.AnalyticsRepository,
) *PublicHandler {
	return &PublicHandler{
		cafes:      cafes,
		categories: categories,
		menus:      menus,
		reviews:    reviews,
		analytics:  analytics,
	}
}

func (h *PublicHandler) GetCafeCatalog(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	if slug == "" {
		WriteError(w, http.StatusBadRequest, "slug kafe wajib diisi")
		return
	}

	cafe, err := h.cafes.GetBySlug(r.Context(), slug)
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "kafe tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memuat profil kafe")
		return
	}

	status := service.ComputeOpenStatus(*cafe, time.Now())
	cafe.IsOpenNow = &status.IsOpen
	cafe.TodayHours = status.TodayHours

	openToken := "closed"
	if status.IsOpen {
		openToken = "open"
	}
	etag := fmt.Sprintf(`"v%d-%s-%s"`, cafe.MenuVersion, openToken, Slugify(status.TodayHours))
	w.Header().Set("ETag", etag)
	w.Header().Set("Cache-Control", "public, max-age=30, stale-while-revalidate=120")
	w.Header().Set("Vary", "Accept-Encoding")

	if etagMatches(r.Header.Get("If-None-Match"), etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}

	cats, err := h.categories.ListPublicByCafe(r.Context(), cafe.ID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memuat kategori")
		return
	}

	items, err := h.menus.ListPublicByCafe(r.Context(), cafe.ID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memuat daftar menu")
		return
	}

	WriteJSON(w, http.StatusOK, model.PublicCafeResponse{
		Cafe:       *cafe,
		Categories: cats,
		MenuItems:  items,
	})
}

func etagMatches(ifNoneMatch, etag string) bool {
	raw := strings.TrimSpace(ifNoneMatch)
	if raw == "" {
		return false
	}
	target := strings.TrimPrefix(strings.TrimSpace(etag), "W/")
	for _, candidate := range strings.Split(raw, ",") {
		c := strings.TrimSpace(candidate)
		if c == "*" {
			return true
		}
		if strings.TrimPrefix(c, "W/") == target {
			return true
		}
	}
	return false
}

type submitReviewRequest struct {
	Rating          int    `json:"rating"`
	Comment         string `json:"comment"`
	CustomerName    string `json:"customer_name"`
	CustomerContact string `json:"customer_contact"`
}

func (h *PublicHandler) SubmitReview(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	cafeID, err := h.cafes.GetIDBySlug(r.Context(), slug)
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "kafe tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memproses kafe")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	var req submitReviewRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	if req.Rating < 1 || req.Rating > 5 {
		WriteError(w, http.StatusBadRequest, "rating harus antara 1 sampai 5")
		return
	}
	comment := strings.TrimSpace(req.Comment)
	customerName := strings.TrimSpace(req.CustomerName)
	customerContact := strings.TrimSpace(req.CustomerContact)
	if comment == "" {
		WriteError(w, http.StatusBadRequest, "masukan tidak boleh kosong")
		return
	}
	if utf8.RuneCountInString(comment) > 2000 {
		WriteError(w, http.StatusBadRequest, "masukan maksimal 2000 karakter")
		return
	}
	if utf8.RuneCountInString(customerName) > 80 {
		WriteError(w, http.StatusBadRequest, "nama maksimal 80 karakter")
		return
	}
	if utf8.RuneCountInString(customerContact) > 80 {
		WriteError(w, http.StatusBadRequest, "kontak maksimal 80 karakter")
		return
	}

	id, err := h.reviews.Create(
		r.Context(),
		cafeID,
		req.Rating,
		comment,
		customerName,
		customerContact,
	)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal menyimpan masukan")
		return
	}

	_ = h.analytics.RecordEvent(r.Context(), cafeID, "internal_review", map[string]any{
		"rating": req.Rating,
	})

	WriteJSON(w, http.StatusCreated, map[string]string{
		"id":      id,
		"message": "Terima kasih atas masukannya. Tim kami akan segera menindaklanjuti.",
	})
}

type trackEventRequest struct {
	EventType string         `json:"event_type"`
	Metadata  map[string]any `json:"metadata"`
}

func (h *PublicHandler) TrackEvent(w http.ResponseWriter, r *http.Request) {
	slug := strings.TrimSpace(chi.URLParam(r, "slug"))
	cafeID, err := h.cafes.GetIDBySlug(r.Context(), slug)
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "kafe tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memproses kafe")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16*1024)
	var req trackEventRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	switch req.EventType {
	case "page_view", "gmaps_click", "review_redirect", "internal_review":
	default:
		WriteError(w, http.StatusBadRequest, "event_type tidak didukung")
		return
	}

	if len(req.Metadata) > 0 {
		encoded, err := json.Marshal(req.Metadata)
		if err != nil || len(encoded) > 4096 {
			WriteError(w, http.StatusBadRequest, "metadata event terlalu besar")
			return
		}
	}

	if err := h.analytics.RecordEvent(r.Context(), cafeID, req.EventType, req.Metadata); err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal mencatat event")
		return
	}

	WriteJSON(w, http.StatusAccepted, map[string]bool{"ok": true})
}
