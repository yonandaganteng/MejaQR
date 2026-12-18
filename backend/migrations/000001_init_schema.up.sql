-- MejaQR MVP Schema (Katalog Menu Digital Read-Only, tanpa nomor meja & tanpa keranjang/payment)

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Trigger helper untuk kolom updated_at otomatis
CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- 1. Tabel cafes (profil toko + akun owner untuk MVP)
CREATE TABLE IF NOT EXISTS cafes (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    slug                VARCHAR(80) UNIQUE NOT NULL,
    name                VARCHAR(120) NOT NULL,
    description         TEXT NOT NULL DEFAULT '',
    logo_url            TEXT NOT NULL DEFAULT '',
    whatsapp_number     VARCHAR(20) NOT NULL DEFAULT '',
    google_maps_url     TEXT NOT NULL DEFAULT '',
    google_review_url   TEXT NOT NULL DEFAULT '',
    google_rating       NUMERIC(2,1) NOT NULL DEFAULT 0.0 CHECK (google_rating >= 0.0 AND google_rating <= 5.0),
    google_review_count INTEGER NOT NULL DEFAULT 0 CHECK (google_review_count >= 0),
    operating_hours     JSONB NOT NULL DEFAULT '{
        "mon": {"open": "08:00", "close": "22:00", "closed": false},
        "tue": {"open": "08:00", "close": "22:00", "closed": false},
        "wed": {"open": "08:00", "close": "22:00", "closed": false},
        "thu": {"open": "08:00", "close": "22:00", "closed": false},
        "fri": {"open": "08:00", "close": "23:00", "closed": false},
        "sat": {"open": "08:00", "close": "23:00", "closed": false},
        "sun": {"open": "08:00", "close": "22:00", "closed": false}
    }'::jsonb,
    timezone            VARCHAR(50) NOT NULL DEFAULT 'Asia/Jakarta',
    is_force_closed     BOOLEAN NOT NULL DEFAULT FALSE,
    menu_version        BIGINT NOT NULL DEFAULT 1,
    owner_email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash       TEXT NOT NULL,
    is_active           BOOLEAN NOT NULL DEFAULT TRUE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_cafes_updated_at
    BEFORE UPDATE ON cafes
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- 2. Tabel categories
CREATE TABLE IF NOT EXISTS categories (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cafe_id     UUID NOT NULL REFERENCES cafes(id) ON DELETE CASCADE,
    name        VARCHAR(60) NOT NULL,
    slug        VARCHAR(60) NOT NULL,
    sort_order  INTEGER NOT NULL DEFAULT 0,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (cafe_id, slug)
);

CREATE INDEX IF NOT EXISTS idx_categories_cafe_sort
    ON categories (cafe_id, is_active, sort_order);

CREATE TRIGGER trg_categories_updated_at
    BEFORE UPDATE ON categories
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- 3. Tabel menu_items
CREATE TABLE IF NOT EXISTS menu_items (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cafe_id         UUID NOT NULL REFERENCES cafes(id) ON DELETE CASCADE,
    category_id     UUID REFERENCES categories(id) ON DELETE SET NULL,
    name            VARCHAR(120) NOT NULL,
    description     TEXT NOT NULL DEFAULT '',
    price           INTEGER NOT NULL CHECK (price >= 0),
    image_url       TEXT NOT NULL DEFAULT '',
    is_best_seller  BOOLEAN NOT NULL DEFAULT FALSE,
    is_sold_out     BOOLEAN NOT NULL DEFAULT FALSE,
    is_available    BOOLEAN NOT NULL DEFAULT TRUE,
    sort_order      INTEGER NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_menu_items_public
    ON menu_items (cafe_id, is_available, sort_order);
CREATE INDEX IF NOT EXISTS idx_menu_items_category
    ON menu_items (category_id);

CREATE TRIGGER trg_menu_items_updated_at
    BEFORE UPDATE ON menu_items
    FOR EACH ROW EXECUTE FUNCTION set_updated_at();

-- 4. Tabel internal_reviews (bintang 1-3 masuk ke inbox internal owner, tanpa table_number)
CREATE TABLE IF NOT EXISTS internal_reviews (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cafe_id          UUID NOT NULL REFERENCES cafes(id) ON DELETE CASCADE,
    rating           SMALLINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment          TEXT NOT NULL DEFAULT '',
    customer_name    VARCHAR(80) NOT NULL DEFAULT '',
    customer_contact VARCHAR(80) NOT NULL DEFAULT '',
    is_resolved      BOOLEAN NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_internal_reviews_cafe_created
    ON internal_reviews (cafe_id, is_resolved, created_at DESC);

-- 5. Tabel analytics_events (tanpa table_number)
CREATE TABLE IF NOT EXISTS analytics_events (
    id           BIGSERIAL PRIMARY KEY,
    cafe_id      UUID NOT NULL REFERENCES cafes(id) ON DELETE CASCADE,
    event_type   VARCHAR(40) NOT NULL CHECK (
        event_type IN ('page_view', 'gmaps_click', 'review_redirect', 'internal_review')
    ),
    metadata     JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_analytics_cafe_type_date
    ON analytics_events (cafe_id, event_type, created_at DESC);
