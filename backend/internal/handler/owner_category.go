package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/mejaqr/backend/internal/middleware"
	"github.com/mejaqr/backend/internal/repository"
)

type OwnerCategoryHandler struct {
	categories *repository.CategoryRepository
}

func NewOwnerCategoryHandler(categories *repository.CategoryRepository) *OwnerCategoryHandler {
	return &OwnerCategoryHandler{categories: categories}
}

func (h *OwnerCategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	cats, err := h.categories.ListByCafe(r.Context(), claims.CafeID)
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memuat kategori")
		return
	}
	WriteJSON(w, http.StatusOK, cats)
}

type createCategoryRequest struct {
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	SortOrder int    `json:"sort_order"`
}

func (h *OwnerCategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	var req createCategoryRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	name := strings.TrimSpace(req.Name)
	slug := Slugify(req.Slug)
	if slug == "" {
		slug = Slugify(name)
	}
	if name == "" || slug == "" {
		WriteError(w, http.StatusBadRequest, "nama kategori wajib diisi")
		return
	}

	cat, err := h.categories.Create(r.Context(), claims.CafeID, name, slug, req.SortOrder)
	if IsUniqueViolation(err) {
		WriteError(w, http.StatusConflict, "kategori dengan slug tersebut sudah ada")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal membuat kategori")
		return
	}
	WriteJSON(w, http.StatusCreated, cat)
}

type updateCategoryRequest struct {
	Name      *string `json:"name"`
	Slug      *string `json:"slug"`
	SortOrder *int    `json:"sort_order"`
	IsActive  *bool   `json:"is_active"`
}

func (h *OwnerCategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	catID := chi.URLParam(r, "id")

	var req updateCategoryRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, http.StatusBadRequest, "format JSON tidak valid")
		return
	}

	if req.Slug != nil {
		s := Slugify(*req.Slug)
		req.Slug = &s
	}

	cat, err := h.categories.Update(r.Context(), claims.CafeID, catID, req.Name, req.Slug, req.SortOrder, req.IsActive)
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "id kategori tidak valid")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "kategori tidak ditemukan")
		return
	}
	if IsUniqueViolation(err) {
		WriteError(w, http.StatusConflict, "slug kategori sudah digunakan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memperbarui kategori")
		return
	}
	WriteJSON(w, http.StatusOK, cat)
}

func (h *OwnerCategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}
	catID := chi.URLParam(r, "id")

	err := h.categories.Delete(r.Context(), claims.CafeID, catID)
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "id kategori tidak valid")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "kategori tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal menghapus kategori")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
