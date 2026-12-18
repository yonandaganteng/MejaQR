# MejaQR Backend (Go + PostgreSQL)

REST API ringan untuk katalog menu digital **MejaQR** menggunakan `chi/v5`, `pgx/v5`, JWT, dan konversi gambar otomatis ke `.webp` (pure Go via `nativewebp`).

## Setup Cepat (Supabase / Neon / PostgreSQL)

1. Salin `.env.example` menjadi `.env`:
   ```bash
   cp .env.example .env
   ```
2. Isi `DATABASE_URL` dengan connection string PostgreSQL (Supabase/Neon atau lokal).
   - Jika memakai **Supabase Transaction Pooler (port 6543)**, set `DB_SIMPLE_PROTOCOL=true`.
3. Jalankan migrasi SQL pada database target:
   - `migrations/000001_init_schema.up.sql` (skema tabel `cafes`, `categories`, `menu_items`, `internal_reviews`, `analytics_events`)
   - `migrations/000002_seed_kopi_senja.up.sql` (opsional, data demo `/kopi-senja`)
4. Unduh dependensi dan jalankan server:
   ```bash
   go mod tidy
   go run ./cmd/api
   ```

Server akan berjalan di `http://localhost:8080` (`GET /healthz`).
