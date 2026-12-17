# felino-mod

Module Go untuk mengakses database Neon/PostgreSQL dalam mode **read-only**.

## Fitur

- Membaca connection string dari `.env`.
- Menampilkan daftar schema non-system.
- Menampilkan daftar tabel dan view per schema.
- Default schema untuk daftar tabel adalah `public`.
- Menjalankan satu statement SQL read-only.
- PostgreSQL read-only transaction sebagai perlindungan database.
- Output JSON untuk kebutuhan scripting.
- Boilerplate web app Go di `examples/webapp`.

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

## Struktur

```text
.
├── cmd/neoninspect/main.go  # CLI
├── examples/webapp/         # boilerplate web app Go + HTML
├── neon.go                  # package reusable neon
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
