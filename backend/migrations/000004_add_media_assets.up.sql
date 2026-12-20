-- Simpan aset media (menu, logo, promo) langsung di PostgreSQL sebagai WebP BYTEA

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
