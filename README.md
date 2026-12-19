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
```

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

Dikirim langsung (tanpa antrean). Bot mati atau belum tersambung ke WhatsApp → `502`.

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
