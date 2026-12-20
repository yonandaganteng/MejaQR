package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/mejaqr/backend/pkg/model"
)

var ErrNotFound = errors.New("not found")

const cafeProfileColumns = `
	id::text, slug, name, description, logo_url, whatsapp_number, instagram_url,
	google_maps_url, google_review_url, google_rating::float8, google_review_count,
	operating_hours, timezone, is_force_closed,
	promo_active, promo_title, promo_description, promo_image_url,
	wifi_ssid, wifi_password, menu_version
`

type CafeRepository struct {
	pool *pgxpool.Pool
}

func NewCafeRepository(pool *pgxpool.Pool) *CafeRepository {
	return &CafeRepository{pool: pool}
}

func (r *CafeRepository) GetBySlug(ctx context.Context, slug string) (*model.CafeProfile, error) {
	q := fmt.Sprintf(`SELECT %s FROM cafes WHERE slug = $1 AND is_active = TRUE`, cafeProfileColumns)
	return r.scanCafeProfile(r.pool.QueryRow(ctx, q, slug))
}

func (r *CafeRepository) GetIDBySlug(ctx context.Context, slug string) (string, error) {
	const q = `SELECT id::text FROM cafes WHERE slug = $1 AND is_active = TRUE`
	var id string
	err := r.pool.QueryRow(ctx, q, slug).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return id, err
}

func (r *CafeRepository) GetByID(ctx context.Context, id string) (*model.CafeProfile, error) {
	q := fmt.Sprintf(`SELECT %s FROM cafes WHERE id = $1::uuid AND is_active = TRUE`, cafeProfileColumns)
	return r.scanCafeProfile(r.pool.QueryRow(ctx, q, id))
}

func (r *CafeRepository) GetAuthByEmail(ctx context.Context, email string) (*model.CafeAuthRecord, error) {
	q := fmt.Sprintf(`
		SELECT %s, owner_email, password_hash, is_active
		FROM cafes
		WHERE LOWER(owner_email) = LOWER($1)
	`, cafeProfileColumns)

	var rec model.CafeAuthRecord
	var hoursBytes []byte
	err := r.pool.QueryRow(ctx, q, email).Scan(
		&rec.Cafe.ID,
		&rec.Cafe.Slug,
		&rec.Cafe.Name,
		&rec.Cafe.Description,
		&rec.Cafe.LogoURL,
		&rec.Cafe.WhatsappNumber,
		&rec.Cafe.InstagramURL,
		&rec.Cafe.GoogleMapsURL,
		&rec.Cafe.GoogleReviewURL,
		&rec.Cafe.GoogleRating,
		&rec.Cafe.GoogleReviewCount,
		&hoursBytes,
		&rec.Cafe.Timezone,
		&rec.Cafe.IsForceClosed,
		&rec.Cafe.PromoActive,
		&rec.Cafe.PromoTitle,
		&rec.Cafe.PromoDescription,
		&rec.Cafe.PromoImageURL,
		&rec.Cafe.WifiSSID,
		&rec.Cafe.WifiPassword,
		&rec.Cafe.MenuVersion,
		&rec.OwnerEmail,
		&rec.PasswordHash,
		&rec.IsActive,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(hoursBytes, &rec.Cafe.OperatingHours); err != nil {
		rec.Cafe.OperatingHours = model.DefaultOperatingHours()
	}
	return &rec, nil
}

type CreateCafeParams struct {
	Slug           string
	Name           string
	WhatsappNumber string
	OwnerEmail     string
	PasswordHash   string
}

func (r *CafeRepository) CreateWithDefaultCategories(ctx context.Context, p CreateCafeParams) (*model.CafeProfile, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	hoursJSON, err := json.Marshal(model.DefaultOperatingHours())
	if err != nil {
		return nil, err
	}

	insertCafe := fmt.Sprintf(`
		INSERT INTO cafes (slug, name, whatsapp_number, operating_hours, owner_email, password_hash)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING %s
	`, cafeProfileColumns)

	cafe, err := r.scanCafeProfile(tx.QueryRow(ctx, insertCafe,
		p.Slug, p.Name, p.WhatsappNumber, hoursJSON, p.OwnerEmail, p.PasswordHash,
	))
	if err != nil {
		return nil, err
	}

	const insertCat = `
		INSERT INTO categories (cafe_id, name, slug, sort_order)
		VALUES ($1::uuid, $2, $3, $4)
	`
	defaults := []struct {
		name string
		slug string
		ord  int
	}{
		{"Kopi", "kopi", 1},
		{"Non-Kopi", "non-kopi", 2},
		{"Makanan", "makanan", 3},
	}
	for _, cat := range defaults {
		if _, err := tx.Exec(ctx, insertCat, cafe.ID, cat.name, cat.slug, cat.ord); err != nil {
			return nil, fmt.Errorf("seed default category: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return cafe, nil
}

type UpdateCafeParams struct {
	Name              *string
	Description       *string
	LogoURL           *string
	WhatsappNumber    *string
	InstagramURL      *string
	GoogleMapsURL     *string
	GoogleReviewURL   *string
	GoogleRating      *float64
	GoogleReviewCount *int
	Timezone          *string
	IsForceClosed     *bool
	OperatingHours    *model.OperatingHours
	PromoActive       *bool
	PromoTitle        *string
	PromoDescription  *string
	PromoImageURL     *string
	WifiSSID          *string
	WifiPassword      *string
}

func (r *CafeRepository) Update(ctx context.Context, cafeID string, p UpdateCafeParams) (*model.CafeProfile, string, string, error) {
	var hoursBytes []byte
	if p.OperatingHours != nil {
		var err error
		hoursBytes, err = json.Marshal(p.OperatingHours)
		if err != nil {
			return nil, "", "", err
		}
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, "", "", err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var oldLogoURL, oldPromoURL string
	err = tx.QueryRow(
		ctx,
		`SELECT logo_url, promo_image_url FROM cafes WHERE id = $1::uuid AND is_active = TRUE FOR UPDATE`,
		cafeID,
	).Scan(&oldLogoURL, &oldPromoURL)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", "", ErrNotFound
	}
	if err != nil {
		return nil, "", "", err
	}

	q := fmt.Sprintf(`
		UPDATE cafes
		SET name                = COALESCE($2, name),
		    description         = COALESCE($3, description),
		    logo_url            = COALESCE($4, logo_url),
		    whatsapp_number     = COALESCE($5, whatsapp_number),
		    instagram_url       = COALESCE($6, instagram_url),
		    google_maps_url     = COALESCE($7, google_maps_url),
		    google_review_url   = COALESCE($8, google_review_url),
		    google_rating       = COALESCE($9, google_rating),
		    google_review_count = COALESCE($10, google_review_count),
		    timezone            = COALESCE($11, timezone),
		    is_force_closed     = COALESCE($12, is_force_closed),
		    operating_hours     = COALESCE($13::jsonb, operating_hours),
		    promo_active        = COALESCE($14, promo_active),
		    promo_title         = COALESCE($15, promo_title),
		    promo_description   = COALESCE($16, promo_description),
		    promo_image_url     = COALESCE($17, promo_image_url),
		    wifi_ssid           = COALESCE($18, wifi_ssid),
		    wifi_password       = COALESCE($19, wifi_password),
		    menu_version        = menu_version + 1
		WHERE id = $1::uuid AND is_active = TRUE
		RETURNING %s
	`, cafeProfileColumns)

	var hoursParam any
	if len(hoursBytes) > 0 {
		hoursParam = string(hoursBytes)
	}

	updated, err := r.scanCafeProfile(tx.QueryRow(ctx, q,
		cafeID,
		p.Name,
		p.Description,
		p.LogoURL,
		p.WhatsappNumber,
		p.InstagramURL,
		p.GoogleMapsURL,
		p.GoogleReviewURL,
		p.GoogleRating,
		p.GoogleReviewCount,
		p.Timezone,
		p.IsForceClosed,
		hoursParam,
		p.PromoActive,
		p.PromoTitle,
		p.PromoDescription,
		p.PromoImageURL,
		p.WifiSSID,
		p.WifiPassword,
	))
	if err != nil {
		return nil, "", "", err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, "", "", err
	}
	return updated, oldLogoURL, oldPromoURL, nil
}

func (r *CafeRepository) BumpMenuVersion(ctx context.Context, cafeID string) (int64, error) {
	const q = `UPDATE cafes SET menu_version = menu_version + 1 WHERE id = $1::uuid RETURNING menu_version`
	var version int64
	err := r.pool.QueryRow(ctx, q, cafeID).Scan(&version)
	return version, err
}

func (r *CafeRepository) scanCafeProfile(row pgx.Row) (*model.CafeProfile, error) {
	var c model.CafeProfile
	var hoursBytes []byte
	err := row.Scan(
		&c.ID,
		&c.Slug,
		&c.Name,
		&c.Description,
		&c.LogoURL,
		&c.WhatsappNumber,
		&c.InstagramURL,
		&c.GoogleMapsURL,
		&c.GoogleReviewURL,
		&c.GoogleRating,
		&c.GoogleReviewCount,
		&hoursBytes,
		&c.Timezone,
		&c.IsForceClosed,
		&c.PromoActive,
		&c.PromoTitle,
		&c.PromoDescription,
		&c.PromoImageURL,
		&c.WifiSSID,
		&c.WifiPassword,
		&c.MenuVersion,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(hoursBytes, &c.OperatingHours); err != nil {
		c.OperatingHours = model.DefaultOperatingHours()
	}
	return &c, nil
}
