# Panduan membuat aplikasi web dengan felino-mod

Dokumen ini menjelaskan cara membuat aplikasi web Go yang memakai module `felino-mod` untuk membaca metadata Neon/PostgreSQL dan menjalankan SQL read-only.

Module ini tidak menyediakan operasi tulis database. Gunakan module ini untuk dashboard admin, database explorer, generator prompt CRUD, atau aplikasi internal yang membutuhkan akses inspeksi database.

## Prasyarat

Pasang Go dan pastikan command berikut tersedia:

```bash
go version
git --version
```

Project ini menggunakan Go `1.24` dan package PostgreSQL `pgx/v5`.

## Clone repository

Clone repository dari URL public:

```bash
git clone https://github.com/felinonino500-maker/felino-mod.git
cd felino-mod
```

Jangan memakai URL GitHub yang mengandung `/tree/master` untuk clone. URL tersebut hanya untuk membuka folder melalui browser.

## Package dan dependency

### Package dari repository

Root module menyediakan package `neon`:

```go
import neon "github.com/felinonino500-maker/felino-mod"
```

API utama:

| API | Fungsi |
| --- | --- |
| `neon.New(ctx, databaseURL)` | Membuka client PostgreSQL read-only |
| `client.Close()` | Menutup connection pool |
| `client.ListSchemas(ctx)` | Membaca daftar schema non-system |
| `client.ListTables(ctx, schema)` | Membaca tabel/view pada schema; default `public` |
| `client.QueryReadOnly(ctx, sql)` | Menjalankan satu statement SQL read-only |
| `client.GenerateCRUDPrompt(ctx, schema)` | Menghasilkan prompt AI dari tabel, kolom, key, dan relasi |

### Dependency Go

Package yang dipakai oleh repository:

```text
github.com/jackc/pgx/v5
github.com/jackc/pgx/v5/pgxpool
github.com/joho/godotenv
```

Fungsi masing-masing package:

- `pgx/v5`: driver dan API PostgreSQL.
- `pgxpool`: connection pool untuk koneksi database.
- `godotenv`: membaca variable dari file `.env`.
- `net/http`: HTTP server bawaan Go.
- `embed`: menyertakan file HTML ke dalam binary Go.
- `encoding/json`: response API JSON.

## Membuat project web baru

Buat folder project di lokasi yang dapat ditulis:

```bash
mkdir neon-web
cd neon-web

go mod init github.com/username/neon-web
go get github.com/felinonino500-maker/felino-mod@master
go get github.com/joho/godotenv
go mod tidy
```

Untuk aplikasi production, gunakan tag release jika repository sudah memiliki tag, misalnya:

```bash
go get github.com/felinonino500-maker/felino-mod@v0.1.0
```

## Konfigurasi environment

Buat file `.env` pada root project aplikasi:

```env
NEON_DATABASE_URL=postgresql://user:password@host/dbname?sslmode=require
PORT=8080
```

`NEON_DATABASE_URL` diprioritaskan. `DATABASE_URL` dapat digunakan sebagai fallback.

Tambahkan `.env` ke `.gitignore`:

```gitignore
.env
bin/
dist/
```

Jangan menaruh password atau connection string asli di repository.

## Standar HTML, Open Graph, dan style

Setiap halaman HTML yang dibuat atau diubah harus memiliki metadata dasar berikut di dalam `<head>`:

```html
<meta name="description" content="Deskripsi singkat halaman.">
<meta property="og:type" content="website">
<meta property="og:title" content="Judul halaman">
<meta property="og:description" content="Deskripsi singkat halaman.">
<meta property="og:url" content="https://example.com/halaman">
```

`og:url` harus memakai URL publik kanonis jika aplikasi sudah memiliki domain. Untuk aplikasi lokal atau boilerplate, gunakan URL development yang konsisten seperti `http://localhost:8080/` dan ganti saat deployment. Tambahkan `og:image` hanya jika tersedia asset publik yang benar-benar dapat diakses. Jangan memakai placeholder URL gambar yang tidak ada.

Tambahkan `theme-color` dan Twitter card bila halaman dibagikan ke platform yang mendukungnya. Nilai `title`, description, dan Open Graph harus menggambarkan halaman yang sama. Setiap halaman juga harus memiliki satu elemen `<title>` yang spesifik.

Gunakan style minimalis modern sebagai default. Layout harus responsif tanpa horizontal scroll pada layar kecil. Pilih system sans-serif, warna netral dengan satu aksen, whitespace yang cukup, dan ukuran teks yang mudah dibaca. Gunakan card, border, dan shadow secara ringan. Sediakan state hover dan focus yang terlihat, label form yang jelas, serta kontras warna yang memadai. Hindari dekorasi yang mengalahkan isi atau menambah dependency tanpa kebutuhan.

## Membuat server web minimal

Buat file `main.go`:

```go
package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"time"

	neon "github.com/felinonino500-maker/felino-mod"
	"github.com/joho/godotenv"
)

type server struct {
	client *neon.Client
}

func main() {
	_ = godotenv.Load(".env")

	databaseURL := os.Getenv("NEON_DATABASE_URL")
	if databaseURL == "" {
		databaseURL = os.Getenv("DATABASE_URL")
	}
	if databaseURL == "" {
		log.Fatal("NEON_DATABASE_URL atau DATABASE_URL wajib diisi")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	client, err := neon.New(ctx, databaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer client.Close()

	app := &server{client: client}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", app.health)
	mux.HandleFunc("GET /api/schemas", app.schemas)
	mux.HandleFunc("GET /api/tables", app.tables)

	log.Println("server berjalan pada http://localhost:8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func (s *server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *server) schemas(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	items, err := s.client.ListSchemas(ctx)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (s *server) tables(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	schema := r.URL.Query().Get("schema")
	if schema == "" {
		schema = "public"
	}

	items, err := s.client.ListTables(ctx, schema)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
```

Jalankan aplikasi:

```bash
go run .
```

Uji endpoint:

```bash
curl -fsS http://localhost:8080/api/health
curl -fsS http://localhost:8080/api/schemas
curl -fsS 'http://localhost:8080/api/tables?schema=public'
```

## Memakai boilerplate web app yang tersedia

Repository sudah memiliki contoh siap jalan di `examples/webapp`:

```bash
cp examples/webapp/.env.example examples/webapp/.env
```

Isi `examples/webapp/.env`, lalu jalankan dari root repository:

```bash
go run ./examples/webapp
```

Buka:

```text
http://localhost:8080
```

Boilerplate menyediakan:

```text
GET /api/health
GET /api/schemas
GET /api/tables?schema=public
GET /api/erd?schema=public
GET /api/query?sql=select%20current_database()
```

File terkait:

- [`examples/webapp/main.go`](../examples/webapp/main.go)
- [`examples/webapp/static/index.html`](../examples/webapp/static/index.html)
- [`examples/webapp/SKILL.md`](../examples/webapp/SKILL.md)

Endpoint `/api/erd` mengembalikan tabel, kolom, primary key, dan foreign key pada schema aktif. UI menampilkan data tersebut sebagai ERD interaktif. Layout desktop memakai tiga kolom: database explorer di kiri, canvas ERD di tengah, dan SQL read-only di kanan. Node tabel dapat di-drag untuk mengatur posisi diagram; perubahan posisi hanya berada di browser dan tidak mengubah database.

## Menjalankan SQL read-only

Gunakan method `QueryReadOnly`:

```go
columns, rows, err := client.QueryReadOnly(
	ctx,
	"select id, name from public.users limit 20",
)
if err != nil {
	return err
}

log.Println(columns)
log.Println(rows)
```

Statement yang diizinkan:

```text
SELECT
WITH
EXPLAIN
SHOW
VALUES
```

Aturan SQL:

- Hanya satu statement.
- Tidak boleh memakai tanda titik koma.
- Transaction PostgreSQL berjalan dalam mode `READ ONLY`.
- Jangan mengirim SQL mentah dari user publik tanpa autentikasi dan pembatasan tambahan.

Contoh yang ditolak:

```sql
insert into users (name) values ('A')
update users set name = 'B'
delete from users
select * from users; select * from products
```

## Membaca schema dan tabel

```go
schemas, err := client.ListSchemas(ctx)
if err != nil {
	return err
}

for _, schema := range schemas {
	log.Println(schema.Name)
}

tables, err := client.ListTables(ctx, "public")
if err != nil {
	return err
}

for _, table := range tables {
	log.Printf("%s.%s [%s]", table.Schema, table.Name, table.Kind)
}
```

Jika schema dikirim sebagai string kosong, package menggunakan `public`:

```go
tables, err := client.ListTables(ctx, "")
```

## Membuat prompt AI untuk CRUD

Generator prompt membaca metadata schema secara read-only. Metadata yang dibaca meliputi:

- Nama tabel dan view.
- Nama dan tipe kolom.
- Nullable dan default value.
- Primary key.
- Foreign key.
- Relasi foreign key komposit.

Contoh dari Go:

```go
result, err := client.GenerateCRUDPrompt(ctx, "public")
if err != nil {
	return err
}

fmt.Println(result.Prompt)
```

Contoh melalui CLI repository:

```bash
go run ./cmd/neoninspect prompt
go run ./cmd/neoninspect prompt --schema app
go run ./cmd/neoninspect --json prompt
```

Prompt tersebut dapat dipakai sebagai input AI untuk meminta:

- Domain model.
- Repository.
- Service.
- Handler.
- Endpoint CRUD.
- Payload JSON.
- Validasi.
- Transaction boundary.
- Pagination, filtering, dan sorting.
- Unit test dan integration test.

Prompt metadata tidak berisi business rule yang tidak tersimpan di database. Status lifecycle, authorization, archive behavior, dan aturan transaksi harus ditentukan oleh developer.

## Command Go yang digunakan

```bash
# Menampilkan versi Go
go version

# Menginisialisasi module
go mod init github.com/username/neon-web

# Menambahkan dependency
go get github.com/felinonino500-maker/felino-mod@master
go get github.com/joho/godotenv

# Membersihkan dependency
go mod tidy

# Memformat source
gofmt -w .

# Menjalankan aplikasi
go run .

# Menjalankan package tertentu
go run ./examples/webapp

# Menjalankan semua test
go test ./...

# Static analysis
go vet ./...

# Membuat binary
go build -o bin/webapp .
```

## Struktur aplikasi yang disarankan

Untuk aplikasi web yang lebih besar, pisahkan kode secara logis:

```text
neon-web/
├── cmd/web/main.go
├── internal/
│   ├── handler/
│   ├── service/
│   ├── repository/
│   └── domain/
├── static/
├── .env.example
├── .gitignore
├── go.mod
└── go.sum
```

Batas tanggung jawab:

- `handler`: HTTP request, response, status code, dan input dasar.
- `service`: aturan bisnis dan transaction boundary.
- `repository`: query database dan mapping row.
- `domain`: entity, DTO, dan typed error.
- `cmd/web`: wiring config, logger, database, route, dan server.

## Verifikasi sebelum commit

Jalankan:

```bash
gofmt -w .
go test ./...
go vet ./...
git diff --check
git status
```

Pastikan `.env` tidak masuk commit:

```bash
git status --short
```

Commit perubahan:

```bash
git add .
git commit -m "feat: add web feature"
git push origin master
```

## Keamanan untuk deployment

Boilerplate ini ditujukan untuk development dan aplikasi internal. Sebelum dipublikasikan, tambahkan:

- Authentication dan authorization.
- Rate limiting.
- Request timeout dan request body limit.
- CORS policy yang spesifik.
- TLS atau reverse proxy HTTPS.
- Redaksi connection string dari log.
- Pembatasan query SQL.
- Audit logging tanpa secret.
- Health check dan graceful shutdown.
- Role database dengan permission read-only.
