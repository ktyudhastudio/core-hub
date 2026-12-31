# core-hub

Aplikasi backend (Laravel for Go) dengan API v1, queue job, dan integrasi WhatsApp.

## Kebutuhan

- Go (versi sesuai `go.mod`)
- PostgreSQL
- Node.js + npm (untuk frontend Inertia)
- [Air](https://github.com/air-verse/air) untuk live reload (`make air-install`)
- Postman CLI (opsional, untuk `make postman-*`)

## Instalasi

```sh
# 1. Salin environment lalu isi nilainya
cp .env.example .env

# 2. Install dependency
go mod download
npm install

# 3. Generate APP_KEY
make key

# 4. Buat database, lalu isi DATABASE_URL di .env, contoh:
#    DATABASE_URL=postgres://postgres@127.0.0.1/core_hub

# 5. Jalankan migrasi (termasuk tabel jobs dan failed_jobs untuk queue)
make migrate
```

### Konfigurasi WhatsApp

WhatsApp berjalan lewat service [whatsapp-baileys](../bot/whatsapp-baileys). Isi di `.env`:

```env
WHATSAPP_URL=http://127.0.0.1:2881
WHATSAPP_INTERNAL_TOKEN=   # token acak, mis. dari `openssl rand -hex 32`; isi CORE_HUB_TOKEN di bot dengan nilai yang sama
```

Satu bot menjalankan banyak nomor. Daftar nomor (`whatsapp_devices`) dan sesi login-nya (`creds` dan `whatsapp_auth_keys`, terenkripsi dengan `APP_KEY`) disimpan di sini; bot membaca dan menulisnya lewat `/api/internal/whatsapp`. Bot tidak punya database maupun file sesi. Kalau `APP_KEY` diganti, simpan yang lama di `APP_PREVIOUS_KEYS`; tanpa itu semua nomor harus scan ulang. Jangan buka `/api/internal` ke publik di reverse proxy.

Migrasi membuat satu device default, "Utama", karena login butuh OTP lewat WhatsApp. QR-nya muncul di log bot. Setelah login, tambah nomor lain lewat `POST /api/v1/whatsapp/devices`.

Service itu tidak punya autentikasi, jadi biarkan hanya core-hub yang bisa menjangkaunya (jaringan privat / localhost) dan akses WhatsApp selalu lewat core-hub.

## Menjalankan

```sh
make dev     # server HTTP dengan live reload (http://127.0.0.1:8000)
```

Untuk frontend: `npm run dev` (development) atau `npm run build` (produksi).

## Endpoint WhatsApp

Kontrak ini milik core-hub, bukan milik bot. Bot dipasang lewat adapter di [repositories/whatsapp](repositories/whatsapp), jadi mengganti bot cukup menulis adapter baru yang memenuhi `whatsapp.Repository`; use case dan handler tidak berubah.

| Endpoint | Body | Keterangan |
| --- | --- | --- |
| `POST /api/v1/whatsapp/messages` | `to`, `message` | `to`: nomor (`0812…`, `+62812…`) atau id chat/grup (berisi `@`) |
| `POST /api/v1/whatsapp/media` | multipart: `to`, `file`, `caption` | jenis (gambar/video/audio/dokumen) mengikuti tipe file |
| `GET /api/v1/whatsapp/status` | - | `{"connected": true}` |
| `/api/v1/whatsapp/devices` | CRUD: `name`, `enabled`, `is_default` | satu device = satu nomor; permission `whatsapp-devices read` / `manage` |
| `GET /api/v1/whatsapp/devices/{device}/connection` | - | status dan QR device |

Semua path `/api/v1/whatsapp/...` memakai device default. Untuk nomor tertentu pakai `/api/v1/whatsapp/devices/{device}/...`, misalnya `/api/v1/whatsapp/devices/{device}/messages`. OTP selalu dikirim dari device default.

Dikirim langsung (tanpa antrean). Bot mati atau belum tersambung ke WhatsApp → `502`.

## Deployment

Deploy hanya lewat GitHub Release. Push dan pull request hanya menjalankan test.

| Release | Tag | Tag dibuat dari | Tujuan |
| --- | --- | --- | --- |
| Pre-release | `v1.2.0-rc.1` | `develop` | environment `stage` |
| Release | `v1.2.0` | `main` | environment `production` |

```sh
make release-stage VERSION=v1.2.0-rc.1
make release-prod VERSION=v1.2.0
make releases
make release-remove VERSION=v1.2.0-rc.1   # batalkan dan hapus release beserta tag-nya
```

Tiap environment di GitHub (Settings → Environments) butuh variable `DEPLOY_PATH`, serta secret `DEPLOY_HOST`, `DEPLOY_USER`, `DEPLOY_SSH_KEY`.
Di server, tiap environment punya folder sendiri berisi `.env` dengan `DEPLOY_ENV` (`stage` atau `production`), `DATABASE_URL`, dan `SERVER_PORT` sendiri. Tanpa `DEPLOY_ENV` yang cocok, deploy ditolak.

Rollback: jalankan ulang job deploy pada release versi sebelumnya di tab Actions.

## Perintah berguna

```sh
make help      # daftar semua shortcut
make test      # jalankan test (butuh user database dengan izin CREATEDB)
make check     # gofmt, go vet, dan test
make routes    # daftar route
```

## Postman

Collection ada di `postman/collections/COREHUB`, environment di `postman/environments`.
Isi variabel `whatsappTo` di environment sebelum menjalankan request WhatsApp.

```sh
make postman-lint
```

## Struktur

```
handlers/         handler HTTP (api/v1/<resource>)
usecases/         logika bisnis, satu aksi per file (Execute)
jobs/             queue job
utils/helpers/    fungsi kecil lintas domain, satu folder per topik
repositories/      lapisan data (database, dan adapter layanan luar seperti WhatsApp)
responses/        format balasan JSON
routes/           definisi route
tests/feature/    test fitur, satu folder per domain
```

Aturan alur: handler (HTTP) → usecase (bisnis, mendefinisikan kontrak yang dibutuhkan) → repository (data, adapter layanan luar).
