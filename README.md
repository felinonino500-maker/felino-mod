# felino-mod

Module Go untuk mengakses database Neon/PostgreSQL dalam mode **read-only**.

## Fitur

- Membaca connection string dari `.env`.
- Menampilkan daftar schema non-system.
- Menampilkan daftar tabel dan view per schema.
- Default schema untuk daftar tabel adalah `public`.
- Menjalankan satu statement SQL read-only.
- Menghasilkan prompt AI untuk rancangan CRUD berdasarkan tabel dan semua relasi foreign key.
- PostgreSQL read-only transaction sebagai perlindungan database.
- Output JSON untuk kebutuhan scripting.
- Boilerplate web app Go di `examples/webapp`.
- Panduan aplikasi web lengkap di `docs/web-app-guide.md`.
- Package `discord` untuk mengirim pesan melalui Discord webhook.
- Package `rtdb` untuk membaca dan mengirim data Firebase Realtime Database.
- Package `firestore` untuk CRUD Google Cloud Firestore.

## Konfigurasi `.env`

Salin contoh environment:

```bash
cp .env.example .env
```

Isi salah satu variable berikut dengan connection string Neon. `NEON_DATABASE_URL` diprioritaskan:

```env
NEON_DATABASE_URL=postgresql://user:password@host/dbname?sslmode=require
```

`DATABASE_URL` digunakan sebagai fallback. Jangan commit `.env` karena sudah masuk `.gitignore`.

Untuk Discord webhook, gunakan variable berikut:

```env
DISCORD_WEBHOOK_URL=https://discord.com/api/webhooks/WEBHOOK_ID/WEBHOOK_TOKEN
```

Untuk Firebase Realtime Database, gunakan:

```env
FIREBASE_DATABASE_URL=https://project-id-default-rtdb.asia-southeast1.firebasedatabase.app
FIREBASE_AUTH_TOKEN=token-atau-id-token
```

## Instalasi dependency

```bash
go mod tidy
```

## Menjalankan CLI

Melihat daftar schema:

```bash
go run ./cmd/neoninspect schemas
```

Melihat tabel pada schema `public`:

```bash
go run ./cmd/neoninspect tables
```

Melihat tabel pada schema tertentu:

```bash
go run ./cmd/neoninspect tables --schema app
```

Menjalankan SQL read-only:

```bash
go run ./cmd/neoninspect query --sql "select id, name from public.users limit 10"
```

Menghasilkan prompt AI untuk CRUD berdasarkan schema `public`:

```bash
go run ./cmd/neoninspect prompt
```

Menghasilkan prompt dari schema lain:

```bash
go run ./cmd/neoninspect prompt --schema app
```

Command `prompt` membaca nama tabel, seluruh kolom, primary key, dan semua foreign key termasuk foreign key komposit. Hasilnya adalah prompt teks yang dapat langsung disalin ke AI untuk merancang domain, repository, service, handler, endpoint, payload, validasi, transaksi, dan test.

Output JSON:

```bash
go run ./cmd/neoninspect --json schemas
go run ./cmd/neoninspect --json tables --schema public
go run ./cmd/neoninspect --json query --sql "select count(*) from public.users"
```

File environment dapat ditentukan:

```bash
go run ./cmd/neoninspect --env ./config/.env tables
```

SQL hanya menerima statement `SELECT`, `WITH`, `EXPLAIN`, `SHOW`, atau `VALUES`, tanpa tanda titik koma. PostgreSQL juga menjalankan query dalam transaksi `READ ONLY`.

## Boilerplate web app

Contoh web app tersedia di [`examples/webapp`](./examples/webapp). Jalankan dari root repository:

Panduan lengkap command, package, konfigurasi, API, dan struktur aplikasi tersedia di [`docs/web-app-guide.md`](./docs/web-app-guide.md).

```bash
cp examples/webapp/.env.example examples/webapp/.env
# Isi NEON_DATABASE_URL di examples/webapp/.env

go run ./examples/webapp
```

Buka `http://localhost:8080`. Web app menyediakan explorer schema/tabel dan editor SQL read-only melalui endpoint:

```text
GET /api/health
GET /api/schemas
GET /api/tables?schema=public
GET /api/query?sql=select%20current_database()
```

Panduan package Discord tersedia di [`docs/discord-webhook.md`](./docs/discord-webhook.md).

Panduan package Firebase RTDB tersedia di [`docs/firebase-rtdb.md`](./docs/firebase-rtdb.md).

Panduan package Firestore tersedia di [`docs/firestore.md`](./docs/firestore.md).

## Struktur

```text
.
├── cmd/neoninspect/main.go  # CLI
├── examples/webapp/         # boilerplate web app Go + HTML
├── discord/                 # package pengirim Discord webhook
├── rtdb/                    # package pembaca Firebase Realtime Database
├── firestore/               # package CRUD Google Cloud Firestore
├── neon.go                  # package reusable neon
├── prompt.go                # generator prompt AI CRUD dari metadata schema
├── ddl.sql                  # penjelasan: tidak ada perubahan schema
├── .env.example
├── go.mod
└── README.md
```

## Verifikasi

```bash
gofmt -w .
go test ./...
go vet ./...
```

## Module path

```text
github.com/felinonino500-maker/felino-mod
```
