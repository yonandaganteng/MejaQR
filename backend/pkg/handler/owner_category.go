package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mejaqr/backend/pkg/middleware"
	"github.com/mejaqr/backend/pkg/model"
	"github.com/mejaqr/backend/pkg/repository"
)

type categoryStore interface {
	ListByCafe(ctx context.Context, cafeID string) ([]model.Category, error)
	Create(ctx context.Context, cafeID, name, slug string, sortOrder int) (*model.Category, error)
	Update(ctx context.Context, cafeID, categoryID string, name, slug *string, sortOrder *int, isActive *bool) (*model.Category, error)
	Delete(ctx context.Context, cafeID, categoryID string) error
}

type OwnerCategoryHandler struct {
	categories categoryStore
}

func NewOwnerCategoryHandler(categories categoryStore) *OwnerCategoryHandler {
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
		WriteJSONDecodeError(w, err)
		return
	}

	name := strings.TrimSpace(req.Name)
	if name == "" {
		WriteError(w, http.StatusBadRequest, "Nama kategori wajib diisi.")
		return
	}
	if utf8.RuneCountInString(name) > 60 {
		WriteError(w, http.StatusBadRequest, "Nama kategori maksimal 60 karakter.")
		return
	}

	slug := Slugify(req.Slug)
	if slug == "" {
		slug = Slugify(name)
	}
	if slug == "" {
		WriteError(w, http.StatusBadRequest, "Nama kategori tidak valid.")
		return
	}

	if req.SortOrder < 0 {
		WriteError(w, http.StatusBadRequest, "Urutan kategori tidak boleh negatif.")
		return
	}

	cat, err := h.categories.Create(r.Context(), claims.CafeID, name, slug, req.SortOrder)
	if errors.Is(err, repository.ErrDuplicateCategory) || IsUniqueViolation(err) {
		WriteError(w, http.StatusConflict, "Nama kategori sudah digunakan.")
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
	catID := strings.TrimSpace(chi.URLParam(r, "id"))
	if _, err := uuid.Parse(catID); err != nil {
		WriteError(w, http.StatusBadRequest, "ID kategori tidak valid.")
		return
	}

	var req updateCategoryRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteJSONDecodeError(w, err)
		return
	}

	if req.Name == nil && req.Slug == nil && req.SortOrder == nil && req.IsActive == nil {
		WriteError(w, http.StatusBadRequest, "Tidak ada perubahan kategori yang dikirim.")
		return
	}

	if req.Name != nil {
		trimmed := strings.TrimSpace(*req.Name)
		if trimmed == "" {
			WriteError(w, http.StatusBadRequest, "Nama kategori tidak boleh kosong.")
			return
		}
		if utf8.RuneCountInString(trimmed) > 60 {
			WriteError(w, http.StatusBadRequest, "Nama kategori maksimal 60 karakter.")
			return
		}
		req.Name = &trimmed
	}

	if req.Slug != nil {
		s := Slugify(*req.Slug)
		if s == "" {
			WriteError(w, http.StatusBadRequest, "Slug kategori tidak valid.")
			return
		}
		req.Slug = &s
	} else if req.Name != nil {
		s := Slugify(*req.Name)
		if s == "" {
			WriteError(w, http.StatusBadRequest, "Nama kategori tidak valid.")
			return
		}
		req.Slug = &s
	}

	if req.SortOrder != nil && *req.SortOrder < 0 {
		WriteError(w, http.StatusBadRequest, "Urutan kategori tidak boleh negatif.")
		return
	}

	cat, err := h.categories.Update(r.Context(), claims.CafeID, catID, req.Name, req.Slug, req.SortOrder, req.IsActive)
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "ID kategori tidak valid.")
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "Kategori tidak ditemukan.")
		return
	}
	if errors.Is(err, repository.ErrDuplicateCategory) || IsUniqueViolation(err) {
		WriteError(w, http.StatusConflict, "Nama kategori sudah digunakan.")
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
	catID := strings.TrimSpace(chi.URLParam(r, "id"))
	if _, err := uuid.Parse(catID); err != nil {
		WriteError(w, http.StatusBadRequest, "ID kategori tidak valid.")
		return
	}

	err := h.categories.Delete(r.Context(), claims.CafeID, catID)
	if IsInvalidUUID(err) {
		WriteError(w, http.StatusBadRequest, "ID kategori tidak valid.")
		return
	}
	var inUse *repository.CategoryInUseError
	if errors.As(err, &inUse) {
		WriteError(
			w,
			http.StatusConflict,
			fmt.Sprintf("Kategori masih memiliki %d menu. Pindahkan atau hapus menu terlebih dahulu.", inUse.Count),
		)
		return
	}
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "Kategori tidak ditemukan.")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal menghapus kategori")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
