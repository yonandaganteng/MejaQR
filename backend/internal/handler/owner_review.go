package handler

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/mejaqr/backend/internal/middleware"
	"github.com/mejaqr/backend/internal/repository"
)

type OwnerReviewHandler struct {
	reviews   *repository.ReviewRepository
	analytics *repository.AnalyticsRepository
}

func NewOwnerReviewHandler(reviews *repository.ReviewRepository, analytics *repository.AnalyticsRepository) *OwnerReviewHandler {
	return &OwnerReviewHandler{
		reviews:   reviews,
		analytics: analytics,
	}
}

func (h *OwnerReviewHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	var resolvedFilter *bool
	if raw := r.URL.Query().Get("resolved"); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			resolvedFilter = &parsed
		}
	}

	list, err := h.reviews.ListByCafe(r.Context(), claims.CafeID, resolvedFilter)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memuat ulasan internal")
		return
	}
	WriteJSON(w, http.StatusOK, list)
}

type resolveReviewRequest struct {
	IsResolved bool `json:"is_resolved"`
}

func (h *OwnerReviewHandler) Resolve(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	reviewID := chi.URLParam(r, "id")

	var req resolveReviewRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	err := h.reviews.SetResolved(r.Context(), claims.CafeID, reviewID, req.IsResolved)
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "id ulasan tidak valid")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "ulasan tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memperbarui status ulasan")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"id":          reviewID,
		"is_resolved": req.IsResolved,
	})
}

func (h *OwnerReviewHandler) AnalyticsSummary(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	days := 7
	if raw := r.URL.Query().Get("days"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed >= 1 && parsed <= 90 {
			days = parsed
		}
	}

	summary, err := h.analytics.Summary(r.Context(), claims.CafeID, days)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memuat ringkasan analitik")
		return
	}
	WriteJSON(w, http.StatusOK, summary)
}
