package handler

import (
	"net/http"

	"github.com/mejaqr/backend/internal/middleware"
	"github.com/mejaqr/backend/internal/service"
)

type UploadHandler struct {
	uploadRoot     string
	maxUploadBytes int64
}

func NewUploadHandler(uploadRoot string, maxUploadBytes int64) *UploadHandler {
	return &UploadHandler{
		uploadRoot:     uploadRoot,
		maxUploadBytes: maxUploadBytes,
	}
}

func (h *UploadHandler) UploadImage(w http.ResponseWriter, r *http.Request) {
	if _, ok := middleware.OwnerFromContext(r.Context()); !ok {
		WriteError(w, http.StatusUnauthorized, "autentikasi diperlukan")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.maxUploadBytes)
	if err := r.ParseMultipartForm(h.maxUploadBytes); err != nil {
		WriteError(w, http.StatusBadRequest, "ukuran file melebihi batas maksimum")
		return
	}

	file, _, err := r.FormFile("file")
	if err != nil {
		WriteError(w, http.StatusBadRequest, "field 'file' wajib disertakan")
		return
	}
	defer file.Close()

	kind := r.FormValue("type")
	subDir := "menu"
	maxWidth := 800
	switch kind {
	case "logo":
		subDir = "cafes"
		maxWidth = 400
	case "promo":
		subDir = "promo"
		maxWidth = 1200
	}

	result, err := service.ProcessAndSaveWebP(file, h.uploadRoot, subDir, maxWidth)
	if err != nil {
		WriteError(w, http.StatusBadRequest, err.Error())
		return
	}

	WriteJSON(w, http.StatusCreated, result)
}
