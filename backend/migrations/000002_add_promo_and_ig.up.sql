-- Tambah kolom Instagram & Hero Promo untuk MejaQR

ALTER TABLE cafes
    ADD COLUMN IF NOT EXISTS instagram_url     TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS promo_active      BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS promo_title       VARCHAR(120) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS promo_description TEXT NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS promo_image_url   TEXT NOT NULL DEFAULT '';
