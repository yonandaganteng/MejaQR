package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/mejaqr/backend/pkg/middleware"
	"github.com/mejaqr/backend/pkg/repository"
	"github.com/mejaqr/backend/pkg/service"
)

const (
	defaultServerlessMaxUploadBytes int64 = 4 * 1024 * 1024
	multipartOverheadBytes          int64 = 64 * 1024
)

type UploadHandler struct {
	media          *repository.MediaRepository
	maxUploadBytes int64
}

func NewUploadHandler(media *repository.MediaRepository, maxUploadBytes int64) *UploadHandler {
	if maxUploadBytes <= 0 || maxUploadBytes > defaultServerlessMaxUploadBytes {
		maxUploadBytes = defaultServerlessMaxUploadBytes
	}
	return &UploadHandler{
		media:          media,
		maxUploadBytes: maxUploadBytes,
	}
}

type uploadImageResponse struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	ImageURL  string `json:"image_url"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	SizeBytes int    `json:"size_bytes"`
}

func (h *UploadHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes+multipartOverheadBytes)
	if err := r.ParseMultipartForm(h.maxUploadBytes + multipartOverheadBytes); err != nil {
		WriteError(w, http.StatusRequestEntityTooLarge, "ukuran file melebihi batas maksimum 4 MB")
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "field 'file' wajib disertakan")
		return
	}
	defer file.Close()
	if fileHeader != nil && fileHeader.Size > h.maxUploadBytes {
		WriteError(w, http.StatusRequestEntityTooLarge, "ukuran file melebihi batas maksimum 4 MB")
		return
	}

	assetType := strings.ToLower(strings.TrimSpace(r.FormValue("type")))
	maxWidth := 1000
	switch assetType {
	case "logo":
		maxWidth = 512
	case "promo":
		maxWidth = 1000
	default:
		assetType = "menu"
		maxWidth = 1000
	}

	encoded, err := service.EncodeWebP(file, maxWidth)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	assetID := uuid.NewString()
	cafeID := claims.CafeID
	err = h.media.Create(r.Context(), repository.MediaAsset{
		ID:          assetID,
		CafeID:      &cafeID,
		AssetType:   assetType,
		ContentType: encoded.ContentType,
		Data:        encoded.Data,
		SizeBytes:   encoded.SizeBytes,
	})
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal menyimpan gambar ke database")
		return
	}

	mediaURL := "/api/v1/media/" + assetID
	WriteJSON(w, http.StatusCreated, uploadImageResponse{
		ID:        assetID,
		URL:       mediaURL,
		ImageURL:  mediaURL,
		Width:     encoded.Width,
		Height:    encoded.Height,
		SizeBytes: encoded.SizeBytes,
	})
}

func (h *UploadHandler) ServeMedia(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimSpace(chi.URLParam(r, "id"))
	if _, err := uuid.Parse(id); err != nil {
		WriteError(w, http.StatusNotFound, "media tidak ditemukan")
		return
	}

	etag := fmt.Sprintf(`"%s"`, id)
	if match := strings.TrimSpace(r.Header.Get("If-None-Match")); match != "" {
		if match == etag || match == "W/"+etag || strings.Trim(match, `"`) == id {
			w.Header().Set("ETag", etag)
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			w.WriteHeader(http.StatusNotModified)
			return
		}
	}

	asset, err := h.media.GetByID(r.Context(), id)
	if errors.Is(err, repository.ErrNotFound) {
		WriteError(w, http.StatusNotFound, "media tidak ditemukan")
		return
	}
	if err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal memuat media")
		return
	}

	w.Header().Set("Content-Type", asset.ContentType)
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.Header().Set("ETag", etag)
	w.Header().Set("Content-Length", strconv.Itoa(len(asset.Data)))
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(asset.Data)
}

func (h *UploadHandler) DeleteUnusedMedia(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.OwnerFromContext(r.Context())
	if !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	id := strings.TrimSpace(chi.URLParam(r, "id"))
	parsedID, err := uuid.Parse(id)
	if err != nil {
		WriteError(w, http.StatusBadRequest, "ID media tidak valid.")
		return
	}

	if err := h.media.DeleteUnusedByIDAndCafe(r.Context(), parsedID.String(), claims.CafeID); err != nil {
		WriteError(w, http.StatusInternalServerError, "gagal menghapus media")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
