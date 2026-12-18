package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mejaqr/backend/internal/middleware"
	"github.com/mejaqr/backend/internal/repository"
)

type OwnerMenuHandler struct {
	menus *repository.MenuRepository
}

func NewOwnerMenuHandler(menus *repository.MenuRepository) *OwnerMenuHandler {
	return &OwnerMenuHandler{menus: menus}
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
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" || req.Price < 0 {
		WriteError(w, http.StatusBadRequest, "nama menu wajib diisi dan harga tidak boleh negatif")
		return
	}

	item, err := h.menus.Create(r.Context(), repository.CreateMenuItemParams{
		CafeID:       claims.CafeID,
		CategoryID:   req.CategoryID,
		Name:         name,
		Description:  strings.TrimSpace(req.Description),
		Price:        req.Price,
		ImageURL:     strings.TrimSpace(req.ImageURL),
		IsBestSeller: req.IsBestSeller,
		IsSoldOut:    req.IsSoldOut,
		SortOrder:    req.SortOrder,
	})
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "category_id tidak valid")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal membuat item menu")
		return
	}
	WriteJSON(w, http.StatusCreated, item)
}

type updateMenuItemRequest struct {
	CategoryID   *string `json:"category_id"`
	Name         *string `json:"name"`
	Description  *string `json:"description"`
	Price        *int    `json:"price"`
	ImageURL     *string `json:"image_url"`
	IsBestSeller *bool   `json:"is_best_seller"`
	IsSoldOut    *bool   `json:"is_sold_out"`
	IsAvailable  *bool   `json:"is_available"`
	SortOrder    *int    `json:"sort_order"`
}

func (h *OwnerMenuHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	itemID := chi.URLParam(r, "id")

	var req updateMenuItemRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}
	if req.Price != nil && *req.Price < 0 {
		WriteError(w, http.StatusBadRequest, "harga tidak boleh negatif")
		return
	}

	item, err := h.menus.Update(r.Context(), claims.CafeID, itemID, repository.UpdateMenuItemParams{
		CategoryID:   req.CategoryID,
		SetCategory:  req.CategoryID != nil,
		Name:         req.Name,
		Description:  req.Description,
		Price:        req.Price,
		ImageURL:     req.ImageURL,
		IsBestSeller: req.IsBestSeller,
		IsSoldOut:    req.IsSoldOut,
		IsAvailable:  req.IsAvailable,
		SortOrder:    req.SortOrder,
	})
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "id menu atau kategori tidak valid")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "item menu tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memperbarui item menu")
		return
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
	itemID := chi.URLParam(r, "id")

	var req toggleSoldOutRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	version, err := h.menus.SetSoldOut(r.Context(), claims.CafeID, itemID, req.IsSoldOut)
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "id menu tidak valid")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "item menu tidak ditemukan")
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
	itemID := chi.URLParam(r, "id")

	err := h.menus.Delete(r.Context(), claims.CafeID, itemID)
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "id menu tidak valid")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "item menu tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal menghapus item menu")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
