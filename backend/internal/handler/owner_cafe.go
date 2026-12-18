package handler

import (
	"errors"
	"net/http"

	"github.com/mejaqr/backend/internal/middleware"
	"github.com/mejaqr/backend/internal/model"
	"github.com/mejaqr/backend/internal/repository"
)

type OwnerCafeHandler struct {
	cafes *repository.CafeRepository
}

func NewOwnerCafeHandler(cafes *repository.CafeRepository) *OwnerCafeHandler {
	return &OwnerCafeHandler{cafes: cafes}
}

func (h *OwnerCafeHandler) Get(w http.ResponseWriter, r *http.Request) {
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
	WriteJSON(w, http.StatusOK, cafe)
}

type updateCafeRequest struct {
	Name              *string               `json:"name"`
	Description       *string               `json:"description"`
	LogoURL           *string               `json:"logo_url"`
	WhatsappNumber    *string               `json:"whatsapp_number"`
	InstagramURL      *string               `json:"instagram_url"`
	GoogleMapsURL     *string               `json:"google_maps_url"`
	GoogleReviewURL   *string               `json:"google_review_url"`
	GoogleRating      *float64              `json:"google_rating"`
	GoogleReviewCount *int                  `json:"google_review_count"`
	Timezone          *string               `json:"timezone"`
	IsForceClosed     *bool                 `json:"is_force_closed"`
	OperatingHours    *model.OperatingHours `json:"operating_hours"`
	PromoActive       *bool                 `json:"promo_active"`
	PromoTitle        *string               `json:"promo_title"`
	PromoDescription  *string               `json:"promo_description"`
	PromoImageURL     *string               `json:"promo_image_url"`
	WifiSSID          *string               `json:"wifi_ssid"`
	WifiPassword      *string               `json:"wifi_password"`
}

func (h *OwnerCafeHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	var req updateCafeRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteJSONDecodeError(w, err)
		return
	}

	if req.GoogleRating != nil && (*req.GoogleRating < 0 || *req.GoogleRating > 5) {
		WriteError(w, http.StatusBadRequest, "google_rating harus antara 0 sampai 5")
		return
	}
	if req.GoogleReviewCount != nil && *req.GoogleReviewCount < 0 {
		WriteError(w, http.StatusBadRequest, "google_review_count tidak boleh negatif")
		return
	}

	updated, err := h.cafes.Update(r.Context(), claims.CafeID, repository.UpdateCafeParams{
		Name:              req.Name,
		Description:       req.Description,
		LogoURL:           req.LogoURL,
		WhatsappNumber:    req.WhatsappNumber,
		InstagramURL:      req.InstagramURL,
		GoogleMapsURL:     req.GoogleMapsURL,
		GoogleReviewURL:   req.GoogleReviewURL,
		GoogleRating:      req.GoogleRating,
		GoogleReviewCount: req.GoogleReviewCount,
		Timezone:          req.Timezone,
		IsForceClosed:     req.IsForceClosed,
		OperatingHours:    req.OperatingHours,
		PromoActive:       req.PromoActive,
		PromoTitle:        req.PromoTitle,
		PromoDescription:  req.PromoDescription,
		PromoImageURL:     req.PromoImageURL,
		WifiSSID:          req.WifiSSID,
		WifiPassword:      req.WifiPassword,
	})
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "kafe tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memperbarui profil kafe")
		return
	}

	WriteJSON(w, http.StatusOK, updated)
}
