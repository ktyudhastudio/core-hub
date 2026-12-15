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

Isi variabel berikut di `.env` (nilainya dari gateway WhatsApp):

```env
WHATSAPP_URL=
WHATSAPP_HMAC_PUBLIC_KEY=
WHATSAPP_HMAC_SECRET_KEY=
WHATSAPP_MESSAGE=
```

## Menjalankan

Butuh dua proses yang berjalan bersamaan, masing-masing di terminal sendiri:

```sh
make dev     # server HTTP dengan live reload (http://127.0.0.1:8000)
make queue   # worker queue (queue: whatsapp, default)
```

Tanpa `make queue`, pesan WhatsApp hanya masuk antrean dan tidak terkirim.

Untuk frontend: `npm run dev` (development) atau `npm run build` (produksi).

## Endpoint WhatsApp

`POST /api/v1/whatsapp/messages` (form-data atau `x-www-form-urlencoded`)

| Field     | Keterangan                                            |
| --------- | ----------------------------------------------------- |
| `to`      | Nomor tujuan (`0812…`, `812…`, `+62812…`) atau id chat/grup berakhiran `@c.us` / `@g.us` |
| `message` | Isi pesan                                             |

Balasan `202 Accepted`:

```json
{ "status": "success", "message": "whatsapp message is being sent." }
```

Pesan dikirim oleh worker (3 percobaan, jeda 10 detik lalu 1 menit). Job yang gagal permanen tercatat di log dan tabel `failed_jobs`.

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
utils/integrations/  client layanan luar (WhatsApp, ...)
responses/        format balasan JSON
routes/           definisi route
tests/feature/    test fitur, satu folder per domain
```

Aturan alur: handler → usecase → (queue) job → integration. Use case yang memanggil layanan luar selalu lewat queue job.
