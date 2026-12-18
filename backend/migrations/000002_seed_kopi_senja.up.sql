-- Optional seed data untuk preview demo Kopi Senja Kemang (/kopi-senja)
-- Password default akun demo: "KopiSenja2026!" (hash bcrypt cost 10)
INSERT INTO cafes (
    id, slug, name, description, logo_url, whatsapp_number,
    google_maps_url, google_review_url, google_rating, google_review_count,
    operating_hours, timezone, is_force_closed, menu_version,
    owner_email, password_hash, is_active
) VALUES (
    '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f',
    'kopi-senja',
    'Kopi Senja Kemang',
    'Specialty coffee, matcha & freshly baked pastry setiap hari di Kemang.',
    '/images/kopi-senja-logo.svg',
    '6281234567890',
    'https://maps.google.com/?q=Kemang+Raya+Jakarta+Selatan',
    'https://search.google.com/local/writereview?placeid=ChIJKopiSenjaMock',
    4.8,
    342,
    '{
        "mon": {"open": "07:30", "close": "22:30", "closed": false},
        "tue": {"open": "07:30", "close": "22:30", "closed": false},
        "wed": {"open": "07:30", "close": "22:30", "closed": false},
        "thu": {"open": "07:30", "close": "22:30", "closed": false},
        "fri": {"open": "07:30", "close": "23:30", "closed": false},
        "sat": {"open": "08:00", "close": "23:30", "closed": false},
        "sun": {"open": "08:00", "close": "22:30", "closed": false}
    }'::jsonb,
    'Asia/Jakarta',
    FALSE,
    1,
    'owner@kopisenja.id',
    '$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy',
    TRUE
) ON CONFLICT (slug) DO NOTHING;

INSERT INTO categories (id, cafe_id, name, slug, sort_order, is_active) VALUES
    ('11111111-1111-4111-8111-111111111101', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', 'Kopi', 'kopi', 1, TRUE),
    ('11111111-1111-4111-8111-111111111102', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', 'Non-Kopi', 'non-kopi', 2, TRUE),
    ('11111111-1111-4111-8111-111111111103', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', 'Makanan', 'makanan', 3, TRUE)
ON CONFLICT (cafe_id, slug) DO NOTHING;

INSERT INTO menu_items (id, cafe_id, category_id, name, description, price, image_url, is_best_seller, is_sold_out, is_available, sort_order) VALUES
    ('22222222-2222-4222-8222-222222222201', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', '11111111-1111-4111-8111-111111111101', 'Es Kopi Susu Senja', 'Double ristretto house blend, susu segar, dan gula aren organik.', 24000, '/images/menu/iced-coffee.svg', TRUE, FALSE, TRUE, 1),
    ('22222222-2222-4222-8222-222222222202', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', '11111111-1111-4111-8111-111111111101', 'Caramel Sea Salt Latte', 'Espresso arabika dengan saus karamel gurih dan milk foam lembut.', 30000, '/images/menu/iced-coffee.svg', TRUE, FALSE, TRUE, 2),
    ('22222222-2222-4222-8222-222222222203', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', '11111111-1111-4111-8111-111111111101', 'Iced Long Black', 'Single origin Toraja & Flores, clean finish dengan notes cokelat gelap.', 22000, '/images/menu/americano.svg', FALSE, FALSE, TRUE, 3),
    ('22222222-2222-4222-8222-222222222204', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', '11111111-1111-4111-8111-111111111101', 'Manual Brew V60 Gayo', 'Seduhan pour-over beans Aceh Gayo natural process (hot / iced).', 28000, '/images/menu/americano.svg', FALSE, TRUE, TRUE, 4),
    ('22222222-2222-4222-8222-222222222205', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', '11111111-1111-4111-8111-111111111102', 'Ceremonial Matcha Oat', 'Uji matcha grade ceremonial Jepang dipadu oat milk creamy.', 32000, '/images/menu/matcha.svg', TRUE, FALSE, TRUE, 5),
    ('22222222-2222-4222-8222-222222222206', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', '11111111-1111-4111-8111-111111111102', 'Belgian Dark Chocolate', 'Cokelat hitam 70% pekat hangat atau dingin tanpa pemanis berlebih.', 29000, '/images/menu/chocolate.svg', FALSE, FALSE, TRUE, 6),
    ('22222222-2222-4222-8222-222222222207', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', '11111111-1111-4111-8111-111111111102', 'Lychee Yakult Breeze', 'Kesegaran sirup leci, buah leci utuh, yakult, dan soda dingin.', 26000, '/images/menu/lychee.svg', FALSE, FALSE, TRUE, 7),
    ('22222222-2222-4222-8222-222222222208', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', '11111111-1111-4111-8111-111111111103', 'French Butter Croissant', 'Pastry berlapis renyah dipanggang hangat dengan Elle & Vire butter.', 28000, '/images/menu/croissant.svg', TRUE, FALSE, TRUE, 8),
    ('22222222-2222-4222-8222-222222222209', '8f14e45f-ea3c-4d91-9b10-0a2b3c4d5e6f', '11111111-1111-4111-8111-111111111103', 'Truffle Egg Brioche Toast', 'Roti brioche panggang dengan scrambled egg lembut dan truffle oil.', 38000, '/images/menu/toast.svg', FALSE, TRUE, TRUE, 9)
ON CONFLICT (id) DO NOTHING;
