package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

var nonSlugChars = regexp.MustCompile(`[^a-z0-9]+`)

func WriteJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

func WriteError(w http.ResponseWriter, status int, message string) {
	WriteJSON(w, status, map[string]string{"error": message})
}

func DecodeJSON(r *http.Request, dst any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		log.Printf("[JSON decode error] %s %s: %v", r.Method, r.URL.Path, err)
		return err
	}
	return nil
}

func WriteJSONDecodeError(w http.ResponseWriter, err error) {
	WriteError(w, http.StatusBadRequest, fmt.Sprintf("format JSON tidak valid (%s)", err.Error()))
}

func Slugify(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	cleaned := nonSlugChars.ReplaceAllString(lower, "-")
	return strings.Trim(cleaned, "-")
}

func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func IsInvalidUUID(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "22P02"
}
