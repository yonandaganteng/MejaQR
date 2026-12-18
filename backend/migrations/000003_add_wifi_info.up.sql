-- Tambah info Wi-Fi kafe untuk MejaQR

ALTER TABLE cafes
    ADD COLUMN IF NOT EXISTS wifi_ssid     VARCHAR(100) NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS wifi_password VARCHAR(100) NOT NULL DEFAULT '';
