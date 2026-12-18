---
name: felino-mod-neon
description: Panduan AI untuk mengembangkan dan memakai module Go felino-mod sebagai client Neon/PostgreSQL read-only. Gunakan saat membuat project yang mengimpor repository ini, mengubah package neon, atau menjalankan CLI neoninspect.
---

# felino-mod: Neon read-only module

## Tujuan repository

`felino-mod` adalah module Go publik untuk inspeksi database Neon/PostgreSQL tanpa menulis data. Repository ini menyediakan package reusable `neon` dan CLI `neoninspect`.

Module path:

```text
github.com/felinonino500-maker/felino-mod
```

Repository:

```text
https://github.com/felinonino500-maker/felino-mod
```

## Struktur utama

```text
neon.go                    # package neon; client dan operasi metadata/SQL
prompt.go                  # generator prompt AI CRUD dari metadata schema
discord/discord.go         # package pengirim Discord webhook
rtdb/rtdb.go               # package pembaca Firebase Realtime Database
firestore/firestore.go     # package CRUD Google Cloud Firestore
chatbot/chatbot.go         # package chatbot OpenRouter dan Gemini
boilerplate/run.sh         # start server, health check, dan buka browser
boilerplate/webapp/        # web app example dengan Discord startup notification
cmd/neoninspect/main.go    # CLI untuk inspeksi database
examples/webapp/main.go    # contoh web app Go dengan API HTTP
examples/webapp/static/    # UI HTML sederhana untuk explorer dan SQL
.env.example               # contoh konfigurasi, tidak berisi credential asli
ddl.sql                    # penanda bahwa module tidak mengubah schema
README.md                  # dokumentasi pengguna
```

## Aturan keamanan dan batasan

1. Pertahankan semua operasi database sebagai read-only.
2. Jangan menambahkan `INSERT`, `UPDATE`, `DELETE`, `ALTER`, `DROP`, `CREATE`, `TRUNCATE`, atau operasi mutasi lain ke package ini tanpa permintaan eksplisit dan perubahan desain yang jelas.
3. `neon.New` mengaktifkan `default_transaction_read_only=on`; `QueryReadOnly` juga memakai transaksi `pgx.ReadOnly`.
4. `QueryReadOnly` hanya menerima statement yang dimulai dengan `SELECT`, `WITH`, `EXPLAIN`, `SHOW`, atau `VALUES`, dan menolak tanda titik koma untuk mencegah multi-statement.
5. Jangan mencetak connection string, password, token, atau nilai rahasia ke log/output.
6. Jangan commit `.env`; gunakan `.env.example` sebagai template.
7. Gunakan parameterized query untuk nilai dinamis. Jangan menggabungkan input schema atau SQL mentah ke query metadata tanpa validasi.
8. Jangan mengarang schema atau nama tabel. Jika belum diketahui, gunakan operasi discovery yang tersedia.
9. Jangan mencetak atau mengirim `DISCORD_WEBHOOK_URL` ke log, response API, prompt AI, atau repository.
10. Jangan mencetak atau mengirim `FIREBASE_AUTH_TOKEN` ke log, response API, prompt AI, atau repository.
11. Jangan mencetak atau mengirim `FIRESTORE_ACCESS_TOKEN` atau `FIRESTORE_API_KEY` ke log, response API, prompt AI, atau repository.
12. Jangan mencetak atau mengirim `OPENROUTER_API_KEY`, `GEMINI_API_KEY`, atau `AI_API_KEY` ke log, response API, prompt AI, atau repository.
13. Jangan mencetak `DISCORD_WEBHOOK_URL`; notifikasi startup harus best effort dan kegagalan webhook tidak boleh menghentikan server.

## Konfigurasi environment

CLI memuat `.env` dari working directory. Urutan connection string:

```text
NEON_DATABASE_URL  # prioritas pertama
DATABASE_URL       # fallback
```

Contoh:

```env
NEON_DATABASE_URL=postgresql://user:password@host/dbname?sslmode=require
```

Library `neon.New` menerima URL secara eksplisit; project pemakai bertanggung jawab memuat `.env`, misalnya dengan `github.com/joho/godotenv`.

## API package `neon`

```go
client, err := neon.New(ctx, databaseURL)
defer client.Close()

schemas, err := client.ListSchemas(ctx)
tables, err := client.ListTables(ctx, "public")
columns, rows, err := client.QueryReadOnly(ctx, "select current_database()")
crudPrompt, err := client.GenerateCRUDPrompt(ctx, "public")
erd, err := client.GetERD(ctx, "public")
```

Tipe hasil:

- `Schema{Name string}`
- `Table{Schema string, Name string, Kind string}`
- `QueryReadOnly` mengembalikan `[]string` kolom dan `[][]any` baris.
- `GenerateCRUDPrompt(ctx, schema)` mengembalikan `CRUDPrompt{Schema, Prompt}` berdasarkan tabel, kolom, primary key, dan semua foreign key; schema kosong memakai `public`.
- `GetERD(ctx, schema)` mengembalikan tabel, kolom, primary key, dan foreign key read-only untuk menggambar ERD; schema kosong memakai `public`.

## API package `discord`

```go
client, err := discord.NewFromEnv()
if err != nil { return err }
err = client.SendMessage(ctx, "pesan")
```

Package ini membaca `DISCORD_WEBHOOK_URL`, memvalidasi HTTPS dan host Discord, membatasi pesan hingga 2.000 karakter, memakai timeout HTTP 15 detik, dan menerima status response 2xx sebagai sukses. Gunakan `discord.Message` dan `client.Send` bila memerlukan username, avatar, atau TTS.

## API package `rtdb`

```go
client, err := rtdb.NewFromEnv()
if err != nil { return err }

var result map[string]any
err = client.Get(ctx, "users", &result)
```

Package `rtdb` membaca `FIREBASE_DATABASE_URL` dan optional `FIREBASE_AUTH_TOKEN`. `Get`/`GetRaw` memakai REST API `GET`; `Set` memakai `PUT`; `Update` memakai `PATCH`; dan `Push` memakai `POST` lalu mengembalikan key baru. Path harus relatif terhadap root dan tidak boleh mengandung query string atau segment `.`/`..`. Package tidak menyediakan delete.

## API package `firestore`

```go
client, err := firestore.NewFromEnv()
if err != nil { return err }

document, err := client.Create(ctx, "users", "user-001", map[string]any{"name": "Tanya"})
documents, err := client.List(ctx, "users")
document, err = client.Get(ctx, "users", "user-001")
document, err = client.Update(ctx, "users", "user-001", map[string]any{"name": "Baru"}, nil)
err = client.Delete(ctx, "users", "user-001")
```

Package `firestore` memakai Firestore REST API dan membaca `FIRESTORE_PROJECT_ID`, `FIRESTORE_ACCESS_TOKEN`, `FIRESTORE_DATABASE_ID`, serta `FIRESTORE_API_KEY` optional. `Create`, `Get`, `List`, `Update`, dan `Delete` adalah operasi CRUD. Gunakan access token backend dan permission minimum.

## API package `chatbot`

```go
client, err := chatbot.NewFromEnv()
if err != nil { return err }

result, err := client.Chat(ctx, []chatbot.Message{
	{Role: "user", Content: "Halo"},
}, chatbot.Options{})
```

Package `chatbot` memilih `openrouter` atau `gemini` dari `AI_PROVIDER`, lalu menormalisasi response menjadi `Response{Provider, Model, Text}`. OpenRouter memakai Chat Completions; Gemini memakai `generateContent`. Model, system prompt, timeout, dan API key harus berasal dari konfigurasi/secret. Chat tidak streaming.

`ListSchemas` menampilkan schema non-system dari `information_schema.schemata`. `ListTables` membaca tabel/view dari `information_schema.tables`; schema kosong dinormalisasi menjadi `public`.

## Cara memakai dari project baru

```bash
go mod init github.com/username/project-baru
go get github.com/felinonino500-maker/felino-mod@master
go get github.com/joho/godotenv
go mod tidy
```

Import package:

```go
import neon "github.com/felinonino500-maker/felino-mod"
```

Gunakan context dengan timeout dan selalu panggil `client.Close()`.

## Cara memakai CLI repository

```bash
cp .env.example .env
go mod tidy

go run ./cmd/neoninspect schemas
go run ./cmd/neoninspect tables
go run ./cmd/neoninspect tables --schema app
go run ./cmd/neoninspect query --sql "select current_database()"
go run ./cmd/neoninspect prompt
go run ./cmd/neoninspect prompt --schema app
```

Output JSON:

```bash
go run ./cmd/neoninspect --json schemas
go run ./cmd/neoninspect --json tables --schema public
go run ./cmd/neoninspect --json query --sql "select count(*) from public.users"
```

Custom environment file:

```bash
go run ./cmd/neoninspect --env ./config/.env tables
```

## Boilerplate web app

`examples/webapp` adalah contoh server Go HTTP yang memakai package `neon`.
Server meng-embed `static/index.html` dan menyediakan:

```text
GET /api/health
GET /api/schemas
GET /api/tables?schema=public
GET /api/query?sql=select%20current_database()
```

Jalankan dari root repository:

```bash
cp examples/webapp/.env.example examples/webapp/.env
go run ./examples/webapp
```

Port default adalah `8080` dan dapat diubah dengan `PORT`. UI harus tetap dianggap sebagai contoh awal; sebelum deployment publik, tambahkan autentikasi, rate limit, pembatasan query, logging yang aman, dan pengaturan CORS sesuai kebutuhan.

### Standar HTML dan visual

Setiap HTML baru atau HTML yang diubah di repository ini wajib memiliki `title`, `meta name="description"`, `meta property="og:type"`, `og:title`, `og:description`, dan `og:url`. Tambahkan `og:image` hanya jika asset publik yang sesuai tersedia; jika tidak, jangan membuat URL gambar palsu. Metadata Twitter card boleh ditambahkan sebagai pelengkap.

Gunakan style minimalis modern dengan layout responsif, whitespace yang cukup, tipografi system sans-serif, palet warna netral dengan satu warna aksen, border atau shadow yang halus, serta state hover dan focus yang jelas. Pastikan struktur semantik, kontras, dan ukuran target interaksi tetap nyaman pada perangkat mobile.

## Boilerplate dengan script run

`boilerplate/run.sh` harus dijalankan dari repository yang dapat ditulis. Script menjalankan `go run ./boilerplate/webapp`, menunggu `/api/health`, lalu membuka browser dengan `xdg-open`, `open`, atau `start`. Server mengirim startup message memakai `discord.New` jika `DISCORD_WEBHOOK_URL` tersedia. Jika webhook kosong/gagal, server tetap berjalan.

```bash
cp boilerplate/.env.example boilerplate/.env
chmod +x boilerplate/run.sh
./boilerplate/run.sh
```

Jangan menjalankan clone atau script pada filesystem read-only. Jika browser tidak tersedia, tampilkan URL `http://localhost:${PORT}` agar user dapat membukanya manual.

## Workflow perubahan kode

1. Baca `README.md`, `neon.go`, dan CLI terkait sebelum mengubah perilaku.
2. Pertahankan package root sebagai `package neon`; CLI tetap berada di `cmd/neoninspect`.
3. Jika mengubah query metadata, pertahankan parameterized query dan filter system schema.
4. Jalankan format dan static checks:

```bash
gofmt -w .
go test ./...
go vet ./...
git diff --check
```

5. Perbarui README bila command atau environment berubah.
6. Perbarui `ddl.sql` bila desain schema berubah; default module ini tidak memiliki migration dan tidak menulis schema.
7. Commit perubahan dengan pesan Conventional Commit dan push ke branch `master`.

## Generator prompt CRUD

`GenerateCRUDPrompt` hanya membaca metadata. Prompt mencantumkan nama tabel, jenis tabel/view, semua kolom beserta tipe/nullability/default, primary key, serta seluruh foreign key. Relasi foreign key dibaca dari `pg_catalog` agar foreign key komposit mempertahankan pasangan kolom yang benar.

Gunakan hasil prompt sebagai input AI, tetapi tetap verifikasi metadata dan aturan bisnis sebelum membuat kode CRUD. Generator tidak menulis migration dan tidak mengubah database.

## Dependency utama

- `github.com/jackc/pgx/v5`: koneksi dan query PostgreSQL.
- `github.com/joho/godotenv`: pemuatan `.env` pada CLI dan contoh project.
- `discord` tidak menambah dependency eksternal; pengiriman webhook memakai `net/http` dan `encoding/json` dari standard library.
- `rtdb` tidak menambah dependency eksternal; akses Firebase memakai `net/http` dan `encoding/json` dari standard library.
- `firestore` tidak menambah dependency eksternal; akses Firestore memakai `net/http` dan `encoding/json` dari standard library.
- `chatbot` tidak menambah dependency eksternal; akses provider memakai `net/http` dan `encoding/json` dari standard library.

Jika dependency gagal diunduh, jangan menghapus dependency atau mengganti driver secara diam-diam; laporkan masalah jaringan/module proxy dan ulangi verifikasi saat tersedia.
