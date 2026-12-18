---
name: felino-mod-webapp
description: Panduan AI untuk mengembangkan contoh web app Go di examples/webapp yang memakai package felino-mod untuk akses Neon/PostgreSQL read-only. Gunakan saat mengubah server HTTP, UI, endpoint API, atau konfigurasi web app ini.
---

# felino-mod web app

## Tujuan

`examples/webapp` adalah boilerplate web app Go untuk inspeksi Neon/PostgreSQL secara read-only. Contoh ini memakai package root repository:

```go
import neon "github.com/felinonino500-maker/felino-mod"
```

Boilerplate ini adalah starter development, bukan konfigurasi production.

## Struktur

```text
examples/webapp/
├── main.go              # server HTTP, wiring client Neon, dan endpoint API
├── static/index.html    # UI browser yang di-embed dengan go:embed
├── .env.example         # template environment tanpa secret
├── .env                 # lokal saja; jangan commit
├── README.md
└── SKILL.md
```

## Konfigurasi

Server memuat `.env` dari working directory saat dijalankan. Connection string dibaca dengan urutan:

```text
NEON_DATABASE_URL
DATABASE_URL
```

Port memakai `PORT`, default `8080`.

Jalankan dari root repository agar path command dan module konsisten:

```bash
cp examples/webapp/.env.example examples/webapp/.env
go run ./examples/webapp
```

Buka `http://localhost:8080`.

## Endpoint API

Pertahankan kontrak berikut kecuali ada alasan kompatibilitas yang jelas:

```text
GET /api/health
GET /api/schemas
GET /api/tables?schema=public
GET /api/erd?schema=public
GET /api/query?sql=select%20current_database()
```

Response schema/tabel memakai bentuk:

```json
{"data": []}
```

Response query memakai bentuk:

```json
{"columns": ["column_name"], "rows": [["value"]]}
```

Error memakai bentuk:

```json
{"error": "message"}
```

Endpoint `/api/tables` harus default ke schema `public` jika parameter `schema` kosong. Endpoint `/api/query` harus selalu memanggil `Client.QueryReadOnly` dan tidak boleh menjalankan SQL lewat driver secara langsung.

Endpoint `/api/erd` mengembalikan metadata read-only tabel, kolom, primary key, dan foreign key pada schema aktif. UI menampilkannya dalam layout tiga kolom: explorer schema, canvas ERD, dan SQL read-only. Node tabel pada canvas harus tetap dapat dipindahkan dengan drag tanpa mengubah database.

## Generator prompt CRUD

Package root kini menyediakan:

```go
result, err := client.GenerateCRUDPrompt(ctx, "public")
```

Method tersebut membaca tabel, seluruh kolom, primary key, dan semua foreign key dari schema. Schema kosong memakai `public`; foreign key komposit dibaca dengan pasangan kolom yang benar. Hasilnya adalah `CRUDPrompt{Schema, Prompt}` untuk diberikan ke AI sebagai dasar rancangan CRUD.

Web app saat ini **belum** mengekspos generator prompt sebagai endpoint. Jangan mengklaim endpoint prompt sudah tersedia dan jangan menambahkannya ke UI/API tanpa permintaan eksplisit. Jika fitur tersebut diminta, desain endpoint server-side terlebih dahulu, misalnya endpoint terautentikasi yang menerima `schema` tervalidasi dan memanggil `GenerateCRUDPrompt`; jangan menerima SQL mentah untuk proses generator.

Prompt hasil metadata harus dianggap sebagai bantuan desain, bukan sumber kebenaran business rule. AI tetap harus meminta atau menyatakan asumsi untuk aturan status, authorization, transaksi, archive, pagination, dan validasi yang tidak tersimpan di schema.

## Aturan read-only dan keamanan

1. Jangan menambahkan endpoint mutasi seperti create, update, delete, migration, atau arbitrary write SQL.
2. Pertahankan penggunaan `neon.New`, `ListSchemas`, `ListTables`, `QueryReadOnly`, dan `GenerateCRUDPrompt` bila fitur terkait prompt dikembangkan.
3. Jangan menaruh connection string, password, token, atau secret di HTML, JavaScript, response API, atau log.
4. Jangan commit `.env`; hanya commit `.env.example` dengan placeholder.
5. Jangan menganggap UI sebagai boundary keamanan. Validasi dan read-only enforcement harus tetap dilakukan di server/package.
6. Sebelum deployment publik, tambahkan autentikasi, authorization, rate limit, request size limit, CORS policy yang spesifik, CSRF strategy bila diperlukan, dan audit logging tanpa secret.
7. Hindari menampilkan error database mentah ke pengguna production jika dapat membocorkan schema, host, atau credential.
8. Query SQL dari browser harus diperlakukan sebagai fitur development/admin. Untuk deployment publik, batasi ke query terdaftar atau role pengguna yang sesuai.

## Aturan frontend

- Pertahankan UI tanpa framework untuk boilerplate sederhana kecuali ada permintaan eksplisit.
- Setiap file HTML wajib memiliki `title`, `meta description`, `meta theme-color`, `og:type`, `og:title`, `og:description`, `og:url`, dan Twitter card metadata yang sesuai halaman.
- Gunakan style minimalis modern: layout responsif, whitespace yang cukup, tipografi sistem yang jelas, kontras accessible, border radius secukupnya, dan state hover/focus yang terlihat.
- Jangan menambahkan style dekoratif yang mengorbankan keterbacaan, performa, atau mobile layout.
- Gunakan `textContent` atau escaping sebelum menampilkan data dari database; jangan memasukkan nilai database mentah ke `innerHTML`.
- Pertahankan state loading, error, dan empty state.
- Gunakan `encodeURIComponent` untuk parameter `schema` dan `sql` pada fetch.
- Jika UI berkembang besar, pisahkan asset dengan jelas dan dokumentasikan perubahan build tool.

## Workflow perubahan

1. Baca `main.go`, `static/index.html`, `README.md`, serta package root `neon.go` dan `prompt.go` sebelum mengubah behavior.
2. Pertahankan `//go:embed static/index.html` atau perbarui mekanisme asset secara eksplisit jika menambah banyak asset.
3. Gunakan context timeout untuk request database.
4. Format dan validasi:

```bash
gofmt -w examples/webapp/main.go
git diff --check
go test ./...
go vet ./...
```

5. Jalankan manual bila environment Neon tersedia:

```bash
go run ./examples/webapp
curl -fsS http://localhost:8080/api/health
curl -fsS http://localhost:8080/api/schemas
curl -fsS 'http://localhost:8080/api/tables?schema=public'
```

6. Perbarui `examples/webapp/README.md` jika endpoint, environment, atau cara menjalankan berubah.
7. Gunakan Conventional Commit dan push ke branch `master` setelah perubahan diverifikasi.
