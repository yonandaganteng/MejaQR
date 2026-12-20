package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MediaAsset struct {
	ID          string
	CafeID      *string
	AssetType   string
	ContentType string
	Data        []byte
	SizeBytes   int
}

type MediaRepository struct {
	pool *pgxpool.Pool
}

func NewMediaRepository(pool *pgxpool.Pool) *MediaRepository {
	return &MediaRepository{pool: pool}
}

func (r *MediaRepository) EnsureSchema(ctx context.Context) error {
	const ddl = `
		CREATE TABLE IF NOT EXISTS media_assets (
			id           UUID PRIMARY KEY,
			cafe_id      UUID NULL REFERENCES cafes(id) ON DELETE CASCADE,
			asset_type   VARCHAR(20) NOT NULL CHECK (asset_type IN ('menu', 'logo', 'promo')),
			content_type VARCHAR(100) NOT NULL,
			data         BYTEA NOT NULL,
			size_bytes   INTEGER NOT NULL CHECK (size_bytes >= 0),
			created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
		);
		CREATE INDEX IF NOT EXISTS idx_media_assets_cafe_id ON media_assets(cafe_id);
	`
	_, err := r.pool.Exec(ctx, ddl)
	return err
}

func (r *MediaRepository) Create(ctx context.Context, asset MediaAsset) error {
	const q = `
		INSERT INTO media_assets (id, cafe_id, asset_type, content_type, data, size_bytes)
		VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6)
	`
	_, err := r.pool.Exec(ctx, q,
		asset.ID,
		asset.CafeID,
		asset.AssetType,
		asset.ContentType,
		asset.Data,
		asset.SizeBytes,
	)
	return err
}

func (r *MediaRepository) GetByID(ctx context.Context, id string) (*MediaAsset, error) {
	const q = `
		SELECT id::text, content_type, data, size_bytes
		FROM media_assets
		WHERE id = $1::uuid
	`
	var a MediaAsset
	err := r.pool.QueryRow(ctx, q, id).Scan(&a.ID, &a.ContentType, &a.Data, &a.SizeBytes)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}
