# MejaQR — Anti-Slop Design & Copy Guidelines

Dokumen ini wajib dibaca sebelum membuat atau mengubah UI/UX di `frontend/`.
Tujuannya: tampilan terasa seperti dirancang desainer manusia untuk kafe artisan lokal, bukan template generik buatan AI.

## 1. Visual & Warna ("Warm Latte, Soft & Tactile")
- Gunakan **hanya** CSS custom properties / token tema dari `frontend/src/app.css`. Jangan hardcode hex baru di komponen.
- Pertahankan nuansa coklat hangat: krem susu (`bg`), oat milk (`featured`), espresso lembut (`ink`), caramel panggang (`accent`).
- Hindari warna hitam pekat (`#000`), putih silau tanpa nuansa hangat, atau gradien biru/ungu khas SaaS AI.
- Gunakan sudut yang halus dan ramah (`rounded-2xl` untuk kartu, `rounded-3xl` untuk modal/hero, `rounded-full` untuk pill/tombol).
- Ganti border garis tegas/kaku dengan border tipis transparan atau bayangan lembut bernuansa coklat hangat.

## 2. Layout & Anti-Slop
- **Jangan** membuat grid 3 kartu metrik yang lebarnya sama persis dan simetris. Gunakan hierarki asimetris (1 elemen utama dominan, sisanya pendukung tenang).
- Beri *whitespace* (ruang kosong vertikal) yang lega antar-bagian agar tidak terasa sesak saat dibuka di HP.
- Jangan menumpuk banyak badge/label di satu kartu menu. Cukup 1 penanda penting (misal `Best Seller` atau `Habis`).
- Hapus kotak outline fokus yang mengganggu pada klik mouse/sentuhan; gunakan `:focus-visible` yang halus hanya untuk navigasi keyboard.

## 3. Tipografi & Micro-Detail
- Judul kafe / heading utama harus punya karakter dan ukuran kontras yang jelas dengan teks deskripsi.
- Harga selalu menggunakan `tabular-nums` agar rapi sejajar saat dipindai mata pelanggan.
- Batasi panjang teks deskripsi (`max-w-[65ch]`) agar nyaman dibaca di layar mobile.
- Dilarang memakai emoji di judul, tombol, navigasi, atau label UI. Gunakan ikon `lucide-svelte`.

## 4. Copywriting Lokal & Manusiawi
- Hindari bahasa kaku khas terjemahan AI. Gunakan bahasa Indonesia kasual yang natural untuk pemilik kafe & pelanggan:
  - Buruk: *"Kelola ketersediaan inventaris produk Anda dengan mudah."*
  - Baik: *"Ada menu yang habis? Tinggal geser di sini."*
  - Buruk: *"Kirimkan umpan balik Anda untuk meningkatkan layanan kami."*
  - Baik: *"Ada masukan buat kami? Ceritain di sini."*
