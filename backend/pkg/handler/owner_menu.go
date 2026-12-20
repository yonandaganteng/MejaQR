package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mejaqr/backend/pkg/middleware"
	"github.com/mejaqr/backend/pkg/model"
	"github.com/mejaqr/backend/pkg/repository"
)

const mediaPathPrefix = "/api/v1/media/"

type menuStore interface {
	ListByCafe(ctx context.Context, cafeID string) ([]model.MenuItem, error)
	Create(ctx context.Context, p repository.CreateMenuItemParams) (*model.MenuItem, error)
	Update(ctx context.Context, cafeID, itemID string, p repository.UpdateMenuItemParams) (*model.MenuItem, string, error)
	SetSoldOut(ctx context.Context, cafeID, itemID string, soldOut bool) (int64, error)
	Delete(ctx context.Context, cafeID, itemID string) (string, error)
}

type mediaCleaner interface {
	DeleteUnusedByIDAndCafe(ctx context.Context, id, cafeID string) error
}

type OptionalNullableString struct {
	Set   bool
	Value *string
}

func (o *OptionalNullableString) UnmarshalJSON(data []byte) error {
	o.Set = true
	trimmedData := strings.TrimSpace(string(data))
	if trimmedData == "null" {
		o.Value = nil
		return nil
	}
	var s string
	if err := json.Unmarshal(data, &s); err != nil {
		return err
	}
	clean := strings.TrimSpace(s)
	if clean == "" {
		o.Value = nil
		return nil
	}
	o.Value = &clean
	return nil
}

func ExtractMediaAssetID(rawURL string) (string, bool) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", false
	}

	path := trimmed
	if strings.HasPrefix(trimmed, "http://") || strings.HasPrefix(trimmed, "https://") {
		parsed, err := url.Parse(trimmed)
		if err != nil {
			return "", false
		}
		path = parsed.Path
	} else {
		if idx := strings.IndexAny(path, "?#"); idx >= 0 {
			path = path[:idx]
		}
	}

	if !strings.HasPrefix(path, mediaPathPrefix) {
		return "", false
	}
	id := strings.TrimPrefix(path, mediaPathPrefix)
	if id == "" || strings.Contains(id, "/") {
		return "", false
	}
	parsedID, err := uuid.Parse(id)
	if err != nil {
		return "", false
	}
	return parsedID.String(), true
}

type OwnerMenuHandler struct {
	menus menuStore
	media mediaCleaner
}

func NewOwnerMenuHandler(menus menuStore, media mediaCleaner) *OwnerMenuHandler {
	return &OwnerMenuHandler{
		menus: menus,
		media: media,
	}
}

func (h *OwnerMenuHandler) cleanupUnusedMedia(ctx context.Context, cafeID, oldImageURL, newImageURL string) {
	if h.media == nil {
		return
	}
	oldID, ok := ExtractMediaAssetID(oldImageURL)
	if !ok {
		return
	}
	if newID, newOK := ExtractMediaAssetID(newImageURL); newOK && newID == oldID {
		return
	}
	if err := h.media.DeleteUnusedByIDAndCafe(ctx, oldID, cafeID); err != nil {
		log.Printf("[media cleanup warning] cafe=%s asset=%s: %v", cafeID, oldID, err)
	}
}

func (h *OwnerMenuHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	items, err := h.menus.ListByCafe(r.Context(), claims.CafeID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memuat menu")
		return
	}
	WriteJSON(w, http.StatusOK, items)
}

type createMenuItemRequest struct {
	CategoryID   *string `json:"category_id"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Price        int     `json:"price"`
	ImageURL     string  `json:"image_url"`
	IsBestSeller bool    `json:"is_best_seller"`
	IsSoldOut    bool    `json:"is_sold_out"`
	SortOrder    int     `json:"sort_order"`
}

func (h *OwnerMenuHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	var req createMenuItemRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteJSONDecodeError(w, err)
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || req.Price < 0 {
		WriteError(w, http.StatusBadRequest, "Nama menu wajib diisi dan harga tidak boleh negatif.")
		return
	}
	if utf8.RuneCountInString(name) > 120 {
		WriteError(w, http.StatusBadRequest, "Nama menu maksimal 120 karakter.")
		return
	}

	var catID *string
	if req.CategoryID != nil {
		clean := strings.TrimSpace(*req.CategoryID)
		if clean != "" {
			if _, err := uuid.Parse(clean); err != nil {
				WriteError(w, http.StatusBadRequest, "ID kategori tidak valid.")
				return
			}
			catID = &clean
		}
	}

	imageURL, err := ValidateSafeURL(req.ImageURL, true)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "image_url tidak valid: "+err.Error())
		return
	}

	item, err := h.menus.Create(r.Context(), repository.CreateMenuItemParams{
		CafeID:       claims.CafeID,
		CategoryID:   catID,
		Name:         name,
		Description:  strings.TrimSpace(req.Description),
		Price:        req.Price,
		ImageURL:     imageURL,
		IsBestSeller: req.IsBestSeller,
		IsSoldOut:    req.IsSoldOut,
		SortOrder:    req.SortOrder,
	})
	if errors.Is(err, repository.ErrCategoryNotFound) {
		WriteError(w, http.StatusBadRequest, "Kategori tidak ditemukan atau bukan milik kafe ini.")
		return
	}
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "ID kategori tidak valid.")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal membuat item menu")
		return
	}
	WriteJSON(w, http.StatusCreated, item)
}

type updateMenuItemRequest struct {
	CategoryID   OptionalNullableString `json:"category_id"`
	Name         *string                `json:"name"`
	Description  *string                `json:"description"`
	Price        *int                   `json:"price"`
	ImageURL     *string                `json:"image_url"`
	IsBestSeller *bool                  `json:"is_best_seller"`
	IsSoldOut    *bool                  `json:"is_sold_out"`
	IsAvailable  *bool                  `json:"is_available"`
	SortOrder    *int                   `json:"sort_order"`
}

func (h *OwnerMenuHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	itemID := strings.TrimSpace(chi.URLParam(r, "id"))
	if _, err := uuid.Parse(itemID); err != nil {
		WriteError(w, http.StatusBadRequest, "ID menu tidak valid.")
		return
	}

	var req updateMenuItemRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteJSONDecodeError(w, err)
		return
	}

	if !req.CategoryID.Set &&
		req.Name == nil &&
		req.Description == nil &&
		req.Price == nil &&
		req.ImageURL == nil &&
		req.IsBestSeller == nil &&
		req.IsSoldOut == nil &&
		req.IsAvailable == nil &&
		req.SortOrder == nil {
		WriteError(w, http.StatusBadRequest, "Tidak ada perubahan menu yang dikirim.")
		return
	}

	if req.CategoryID.Set && req.CategoryID.Value != nil {
		if _, err := uuid.Parse(*req.CategoryID.Value); err != nil {
			WriteError(w, http.StatusBadRequest, "ID kategori tidak valid.")
			return
		}
	}

	if req.Name != nil {
		clean := strings.TrimSpace(*req.Name)
		if clean == "" {
			WriteError(w, http.StatusBadRequest, "Nama menu tidak boleh kosong.")
			return
		}
		if utf8.RuneCountInString(clean) > 120 {
			WriteError(w, http.StatusBadRequest, "Nama menu maksimal 120 karakter.")
			return
		}
		req.Name = &clean
	}

	if req.Description != nil {
		clean := strings.TrimSpace(*req.Description)
		req.Description = &clean
	}

	if req.ImageURL != nil {
		clean, err := ValidateSafeURL(*req.ImageURL, true)
		if err != nil {
			WriteError(w, http.StatusBadRequest, "image_url tidak valid: "+err.Error())
			return
		}
		req.ImageURL = &clean
	}

	if req.Price != nil && *req.Price < 0 {
		WriteError(w, http.StatusBadRequest, "Harga tidak boleh negatif.")
		return
	}

	item, oldImageURL, err := h.menus.Update(r.Context(), claims.CafeID, itemID, repository.UpdateMenuItemParams{
		CategoryID:   req.CategoryID.Value,
		SetCategory:  req.CategoryID.Set,
		Name:         req.Name,
		Description:  req.Description,
		Price:        req.Price,
		ImageURL:     req.ImageURL,
		IsBestSeller: req.IsBestSeller,
		IsSoldOut:    req.IsSoldOut,
		IsAvailable:  req.IsAvailable,
		SortOrder:    req.SortOrder,
	})
	if errors.Is(err, repository.ErrCategoryNotFound) {
		WriteError(w, http.StatusBadRequest, "Kategori tidak ditemukan atau bukan milik kafe ini.")
		return
	}
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "ID menu atau kategori tidak valid.")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "Item menu tidak ditemukan.")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memperbarui item menu")
		return
	}

	if req.ImageURL != nil && oldImageURL != item.ImageURL {
		h.cleanupUnusedMedia(r.Context(), claims.CafeID, oldImageURL, item.ImageURL)
	}

	WriteJSON(w, http.StatusOK, item)
}

type toggleSoldOutRequest struct {
	IsSoldOut bool `json:"is_sold_out"`
}

func (h *OwnerMenuHandler) ToggleSoldOut(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	itemID := strings.TrimSpace(chi.URLParam(r, "id"))
	if _, err := uuid.Parse(itemID); err != nil {
		WriteError(w, http.StatusBadRequest, "ID menu tidak valid.")
		return
	}

	var req toggleSoldOutRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteJSONDecodeError(w, err)
		return
	}

	version, err := h.menus.SetSoldOut(r.Context(), claims.CafeID, itemID, req.IsSoldOut)
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "ID menu tidak valid.")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "Item menu tidak ditemukan.")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal mengubah status sold out")
		return
	}

	WriteJSON(w, http.StatusOK, map[string]any{
		"id":           itemID,
		"is_sold_out":  req.IsSoldOut,
		"menu_version": version,
	})
}

func (h *OwnerMenuHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	itemID := strings.TrimSpace(chi.URLParam(r, "id"))
	if _, err := uuid.Parse(itemID); err != nil {
		WriteError(w, http.StatusBadRequest, "ID menu tidak valid.")
		return
	}

	oldImageURL, err := h.menus.Delete(r.Context(), claims.CafeID, itemID)
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "ID menu tidak valid.")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "Item menu tidak ditemukan.")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal menghapus item menu")
		return
	}

	h.cleanupUnusedMedia(r.Context(), claims.CafeID, oldImageURL, "")
	w.WriteHeader(http.StatusNoContent)
}
