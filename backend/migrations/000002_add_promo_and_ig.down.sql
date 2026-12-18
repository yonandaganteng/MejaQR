ALTER TABLE cafes
    DROP COLUMN IF EXISTS promo_image_url,
    DROP COLUMN IF EXISTS promo_description,
    DROP COLUMN IF EXISTS promo_title,
    DROP COLUMN IF EXISTS promo_active,
    DROP COLUMN IF EXISTS instagram_url;
