# Superpowers Adapter for Antigravity (Windows PowerShell)

Aturan ini menjembatani skill dari `obra/superpowers` di `.agent/skills/` agar berjalan mulus di **Antigravity (VS Code) pada Windows PowerShell** khusus untuk repository **MejaQR**.

## 1. Tool Mapping (CLI / Unix -> Antigravity Native)

Setiap instruksi skill yang menyebut tool CLI, Bash, atau subagent generik harus diterjemahkan otomatis ke padanan berikut:

- **Baca / Cari / Edit File:**
  - `cat`, `head`, `tail` -> `read_file`
  - `sed`, patch file -> `edit_file` atau `write_file`
  - `grep`, `rg` -> `Select-String` (PowerShell)
  - `find`, `ls` -> `Get-ChildItem` (PowerShell)
- **Eksekusi Shell (Windows PowerShell 5.1):**
  - Gunakan `run_command` dengan sintaks **Windows PowerShell 5.1**.
  - Jangan gunakan chaining `&&` atau `||`; gunakan `;` lalu periksa `$LASTEXITCODE` / `$?`.
  - Jangan gunakan utilitas POSIX seperti `rm -rf`, `grep`, `sed`, `awk`, `touch`, `export`; gunakan `Remove-Item`, `Select-String`, `New-Item`, `$env:KEY = 'val'`.
  - Untuk menghapus folder dengan file read-only (seperti `.git`), gunakan `cmd /c rmdir /s /q <folder>`.
  - Jika `go` tidak ada di `PATH` default, fallback ke `C:\Program Files\Go\bin\go.exe`.
- **Subagent & Orkestrasi:**
  - Delegasi tugas terpisah / paralel -> `invoke_subagent` (mis. `research` untuk eksplorasi read-only, `self` untuk eksekusi terpisah) dan lanjutkan lewat `send_message`.
  - Progress checklist -> `update_steps` dan `update_focus`.
  - Pertanyaan klarifikasi pilihan ganda -> `ask_question`.
- **Git Worktree / Branching:**
  - Karena workspace aktif berjalan di Windows, hindari path Unix `/tmp/...` atau perintah `ln -s`. Gunakan path relatif repo atau direktori scratch Antigravity saat membutuhkan file sementara.

## 2. Prioritas Desain (MejaQR Frontend)

Untuk seluruh tugas UI / Frontend (`SvelteKit 5 Runes + Tailwind CSS` di `frontend/`):

1. **Prioritas tertinggi:** `.agent/anti-slop.md` selalu mengungguli instruksi gaya generik dari skill mana pun.
2. Gunakan **hanya** token warna, radius, elevasi, dan durasi dari `frontend/src/app.css` (palet *Warm Latte* + token *Dark Roasted Espresso & Caramel* pada Hero landing page). Dilarang hardcode hex/px/ms di luar token tema.
3. Dilarang memakai emoji atau em/en dash pada UI, copywriting, maupun komentar kode.
4. Gunakan bahasa Indonesia kasual yang manusiawi dan fokus *mobile-first*.

## 3. Verifikasi & Batasan Repo

- **Frontend (`frontend/`):**
  - `python frontend/.agent/ux-ui-skills/scripts/check_no_emoji.py frontend/src`
  - `python frontend/.agent/ux-ui-skills/scripts/lint_native_select.py frontend/src`
  - `python frontend/.agent/ux-ui-skills/scripts/lint_hardcodes.py frontend/src`
  - `npm run check` lalu `npm run build`
- **Backend (`backend/`):**
  - `go build ./...` dan `go vet ./...`
  - Pertahankan struktur `backend/pkg/` (bukan `internal/`) agar tetap kompatibel dengan Vercel Go Serverless Function (`backend/api/index.go`).
- **Jangan mengubah:** `.agent/anti-slop.md` dan `.env`. Pastikan `.agent/skills/` serta `frontend/.agent/` tetap diabaikan di `.gitignore`, sementara `.agent/anti-slop.md` dan `.agent/rules/superpowers-adapter.md` boleh di-track Git.
