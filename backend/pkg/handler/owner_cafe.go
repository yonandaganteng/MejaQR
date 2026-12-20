package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mejaqr/backend/pkg/middleware"
	"github.com/mejaqr/backend/pkg/model"
	"github.com/mejaqr/backend/pkg/repository"
)

type cafeStore interface {
	GetByID(ctx context.Context, id string) (*model.CafeProfile, error)
	Update(ctx context.Context, cafeID string, p repository.UpdateCafeParams) (*model.CafeProfile, string, string, error)
}

type OwnerCafeHandler struct {
	cafes cafeStore
	media mediaCleaner
}

func NewOwnerCafeHandler(cafes cafeStore, media mediaCleaner) *OwnerCafeHandler {
	return &OwnerCafeHandler{
		cafes: cafes,
		media: media,
	}
}

func (h *OwnerCafeHandler) cleanupUnusedMedia(ctx context.Context, cafeID, oldURL, newURL string) {
	if h.media == nil {
		return
	}
	oldID, ok := ExtractMediaAssetID(oldURL)
	if !ok {
		return
	}
	if newID, newOK := ExtractMediaAssetID(newURL); newOK && newID == oldID {
		return
	}
	if err := h.media.DeleteUnusedByIDAndCafe(ctx, oldID, cafeID); err != nil {
		log.Printf("[cafe media cleanup warning] cafe=%s asset=%s: %v", cafeID, oldID, err)
	}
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

	if req.Name != nil {
		clean := strings.TrimSpace(*req.Name)
		if clean == "" {
			WriteError(w, http.StatusBadRequest, "Nama kafe tidak boleh kosong.")
			return
		}
		if utf8.RuneCountInString(clean) > 120 {
			WriteError(w, http.StatusBadRequest, "Nama kafe maksimal 120 karakter.")
			return
		}
		req.Name = &clean
	}
	if req.Description != nil {
		clean := strings.TrimSpace(*req.Description)
		if utf8.RuneCountInString(clean) > 1000 {
			WriteError(w, http.StatusBadRequest, "Deskripsi kafe maksimal 1000 karakter.")
			return
		}
		req.Description = &clean
	}
	if req.WhatsappNumber != nil {
		clean := strings.TrimSpace(*req.WhatsappNumber)
		if utf8.RuneCountInString(clean) > 20 {
			WriteError(w, http.StatusBadRequest, "Nomor WhatsApp maksimal 20 karakter.")
			return
		}
		req.WhatsappNumber = &clean
	}
	if req.PromoTitle != nil {
		clean := strings.TrimSpace(*req.PromoTitle)
		if utf8.RuneCountInString(clean) > 120 {
			WriteError(w, http.StatusBadRequest, "Judul promo maksimal 120 karakter.")
			return
		}
		req.PromoTitle = &clean
	}
	if req.PromoDescription != nil {
		clean := strings.TrimSpace(*req.PromoDescription)
		if utf8.RuneCountInString(clean) > 1000 {
			WriteError(w, http.StatusBadRequest, "Deskripsi promo maksimal 1000 karakter.")
			return
		}
		req.PromoDescription = &clean
	}
	if req.WifiSSID != nil {
		clean := strings.TrimSpace(*req.WifiSSID)
		if utf8.RuneCountInString(clean) > 100 {
			WriteError(w, http.StatusBadRequest, "Nama Wi-Fi maksimal 100 karakter.")
			return
		}
		req.WifiSSID = &clean
	}
	if req.WifiPassword != nil {
		clean := strings.TrimSpace(*req.WifiPassword)
		if utf8.RuneCountInString(clean) > 100 {
			WriteError(w, http.StatusBadRequest, "Password Wi-Fi maksimal 100 karakter.")
			return
		}
		req.WifiPassword = &clean
	}
	if req.OperatingHours != nil {
		days := []model.DayOperatingHours{
			req.OperatingHours.Mon, req.OperatingHours.Tue, req.OperatingHours.Wed,
			req.OperatingHours.Thu, req.OperatingHours.Fri, req.OperatingHours.Sat,
			req.OperatingHours.Sun,
		}
		for _, d := range days {
			if !d.Closed && (!isValidHHMM(d.Open) || !isValidHHMM(d.Close)) {
				WriteError(w, http.StatusBadRequest, "Format jam operasional harus HH:mm.")
				return
			}
		}
	}

	if req.LogoURL != nil {
		clean, err := ValidateSafeURL(*req.LogoURL, true)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "logo_url tidak valid: "+err.Error())
			return
		}
		req.LogoURL = &clean
	}
	if req.PromoImageURL != nil {
		clean, err := ValidateSafeURL(*req.PromoImageURL, true)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "promo_image_url tidak valid: "+err.Error())
			return
		}
		req.PromoImageURL = &clean
	}
	if req.GoogleMapsURL != nil {
		clean, err := ValidateSafeURL(*req.GoogleMapsURL, false)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "google_maps_url tidak valid: "+err.Error())
			return
		}
		req.GoogleMapsURL = &clean
	}
	if req.GoogleReviewURL != nil {
		clean, err := ValidateSafeURL(*req.GoogleReviewURL, false)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "google_review_url tidak valid: "+err.Error())
			return
		}
		req.GoogleReviewURL = &clean
	}
	if req.InstagramURL != nil {
		clean, err := ValidateInstagramInput(*req.InstagramURL)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "instagram_url tidak valid: "+err.Error())
			return
		}
		req.InstagramURL = &clean
	}

	if req.GoogleRating != nil && (*req.GoogleRating < 0 || *req.GoogleRating > 5) {
		WriteError(w, http.StatusBadRequest, "google_rating harus antara 0 sampai 5")
		return
	}
	if req.GoogleReviewCount != nil && *req.GoogleReviewCount < 0 {
		WriteError(w, http.StatusBadRequest, "google_review_count tidak boleh negatif")
		return
	}

	updated, oldLogoURL, oldPromoURL, err := h.cafes.Update(r.Context(), claims.CafeID, repository.UpdateCafeParams{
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

	if req.LogoURL != nil && oldLogoURL != updated.LogoURL {
		h.cleanupUnusedMedia(r.Context(), claims.CafeID, oldLogoURL, updated.LogoURL)
	}
	if req.PromoImageURL != nil && oldPromoURL != updated.PromoImageURL {
		h.cleanupUnusedMedia(r.Context(), claims.CafeID, oldPromoURL, updated.PromoImageURL)
	}

	WriteJSON(w, http.StatusOK, updated)
}

func isValidHHMM(val string) bool {
	parts := strings.Split(strings.TrimSpace(val), ":")
	if len(parts) != 2 || len(parts[0]) != 2 || len(parts[1]) != 2 {
		return false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	return err1 == nil && err2 == nil && h >= 0 && h <= 23 && m >= 0 && m <= 59
}
