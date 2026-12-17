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

## Struktur

```text
.
├── cmd/neoninspect/main.go  # CLI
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

Module path:

```text
github.com/felinonino500-maker/felino-mod
```
