# felino-mod

Module Go untuk akses Neon/PostgreSQL read-only serta integrasi Discord, Firebase RTDB, dan Firestore.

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
- Package `chatbot` untuk OpenRouter dan Google Gemini.
- Boilerplate web app di `boilerplate` dengan script run, browser otomatis, dan notifikasi Discord.
- Command `cmd/yolo` untuk detection, classification, segmentation, pose, OBB, dan tracking lokal memakai Ultralytics YOLO gratis tanpa API key.
- Command `cmd/camera` untuk membaca barcode, QR code, OCR, dan mendeteksi wajah dari webcam atau gambar secara lokal.
- Contoh aplikasi GoCV di `examples/camera` untuk webcam, QR code, dan deteksi wajah.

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

Untuk Firestore CRUD, gunakan access token backend:

```env
FIRESTORE_PROJECT_ID=my-firebase-project
FIRESTORE_DATABASE_ID=(default)
FIRESTORE_ACCESS_TOKEN=oauth2-access-token
# FIRESTORE_API_KEY=optional-api-key
```

Untuk chatbot, pilih provider dan isi key yang sesuai:

```env
AI_PROVIDER=openrouter
OPENROUTER_API_KEY=sk-or-v1-...
OPENROUTER_MODEL=openai/gpt-4o-mini
```

atau:

```env
AI_PROVIDER=gemini
GEMINI_API_KEY=AIza...
GEMINI_MODEL=gemini-2.0-flash
```

Credential bersifat rahasia. Jangan commit `.env`, token Firebase, token Firestore, atau URL Discord webhook.

## Package yang tersedia

### Package `neon`

```go
import neon "github.com/felinonino500-maker/felino-mod"
```

API utama:

```text
New
ListSchemas
ListTables
QueryReadOnly
GenerateCRUDPrompt
GetERD
```

### Package `discord`

```go
import "github.com/felinonino500-maker/felino-mod/discord"

client, err := discord.NewFromEnv()
err = client.SendMessage(ctx, "Pesan dari aplikasi Go")
```

### Package `rtdb`

```go
import "github.com/felinonino500-maker/felino-mod/rtdb"

client, err := rtdb.NewFromEnv()
err = client.Get(ctx, "users/user-001", &user)
err = client.Set(ctx, "users/user-001", data)
err = client.Update(ctx, "users/user-001", data, nil)
key, err := client.Push(ctx, "events", data)
```

### Package `firestore`

```go
import "github.com/felinonino500-maker/felino-mod/firestore"

client, err := firestore.NewFromEnv()
document, err := client.Create(ctx, "users", "user-001", data)
document, err = client.Get(ctx, "users", "user-001")
documents, err := client.List(ctx, "users")
document, err = client.Update(ctx, "users", "user-001", data, nil)
err = client.Delete(ctx, "users", "user-001")
```

### Package `chatbot`

```go
import "github.com/felinonino500-maker/felino-mod/chatbot"

client, err := chatbot.NewFromEnv()
result, err := client.Chat(ctx, []chatbot.Message{
	{Role: "user", Content: "Halo"},
}, chatbot.Options{})
fmt.Println(result.Text)
```

Dokumentasi detail:

- [`docs/web-app-guide.md`](./docs/web-app-guide.md)
- [`docs/discord-webhook.md`](./docs/discord-webhook.md)
- [`docs/firebase-rtdb.md`](./docs/firebase-rtdb.md)
- [`docs/firestore.md`](./docs/firestore.md)
- [`docs/chatbot.md`](./docs/chatbot.md)

## Instalasi dependency

```bash
go mod tidy
```

Untuk memakai module ini dari project lain:

```bash
go get github.com/felinonino500-maker/felino-mod@master
go get github.com/joho/godotenv
go mod tidy
```

## Menjalankan CLI

### Camera: barcode, QR code, OCR, dan deteksi wajah

Install dependency Python:

```bash
python3 -m pip install opencv-python pyzbar pytesseract
```

Jalankan semua scanner dari webcam pertama:

```bash
go run ./cmd/camera --mode all --source 0
```

Atau gunakan file gambar:

```bash
go run ./cmd/camera --mode qrcode --source ./foto.jpg
go run ./cmd/camera --mode ocr --source ./dokumen.jpg
go run ./cmd/camera --mode face --source ./orang.jpg
```

Dokumentasi lengkap tersedia di [`docs/camera.md`](./docs/camera.md). Deteksi wajah hanya mendeteksi lokasi wajah, bukan mengenali identitas.

### Analisis gambar dan video dengan YOLO

Install dependency lokal terlebih dahulu:

```bash
python3 -m pip install ultralytics
```

Deteksi objek pada gambar:

```bash
go run ./cmd/yolo --task detect --source ./foto.jpg
```

Task lain yang tersedia:

```bash
go run ./cmd/yolo --task classify --source ./foto.jpg
go run ./cmd/yolo --task segment --source ./foto.jpg --output ./out/segment.jpg
go run ./cmd/yolo --task pose --source ./orang.jpg --output ./out/pose.jpg
go run ./cmd/yolo --task obb --source ./dokumen.jpg --output ./out/obb.jpg
go run ./cmd/yolo --task track --source ./video.mp4
```

Model default untuk setiap task akan diunduh otomatis oleh Ultralytics pada pemakaian pertama. Dokumentasi lengkap tersedia di [`docs/yolo.md`](./docs/yolo.md).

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

Contoh aplikasi camera berbasis GoCV tersedia di [`examples/camera`](./examples/camera). Contoh tersebut memakai nested Go module karena membutuhkan OpenCV native dan CGO.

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

## Boilerplate dengan Discord startup notification

Folder [`boilerplate`](./boilerplate) berisi aplikasi web Go siap jalan. Script `run.sh` menjalankan server, menunggu health check, membuka browser, dan server mengirim pesan startup ke Discord melalui `DISCORD_WEBHOOK_URL`.

```bash
cp boilerplate/.env.example boilerplate/.env
# Isi DISCORD_WEBHOOK_URL di boilerplate/.env
chmod +x boilerplate/run.sh
./boilerplate/run.sh
```

Jika browser tidak terbuka otomatis, buka `http://localhost:8080`. Dokumentasi tersedia di [`boilerplate/README.md`](./boilerplate/README.md).

## Struktur

```text
.
├── cmd/neoninspect/main.go  # CLI
├── cmd/yolo/main.go         # deteksi objek gambar dengan YOLO lokal
├── cmd/camera/main.go       # barcode, QR, OCR, dan deteksi wajah lokal
├── examples/camera/         # contoh GoCV webcam + QR + deteksi wajah
├── examples/webapp/         # boilerplate web app Go + HTML
├── discord/                 # package pengirim Discord webhook
├── rtdb/                    # package pembaca Firebase Realtime Database
├── firestore/              # package CRUD Google Cloud Firestore
├── chatbot/                # package OpenRouter dan Gemini
├── boilerplate/             # web app + script run + Discord startup message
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
