# Boilerplate web app

Boilerplate ini menjalankan aplikasi web Go yang memakai package `discord` dari repository `felino-mod`.

Saat aplikasi dijalankan:

1. Script menjalankan server Go.
2. Server mengirim pesan startup ke Discord webhook jika `DISCORD_WEBHOOK_URL` tersedia.
3. Script menunggu `/api/health` aktif.
4. Script membuka browser pada `http://localhost:8080`.

## Persiapan

Dari root repository:

```bash
cp boilerplate/.env.example boilerplate/.env
```

Isi `boilerplate/.env` dengan URL webhook Discord yang benar. Jangan commit file `.env`.

## Menjalankan

```bash
./boilerplate/run.sh
```

Script membutuhkan `bash`, `curl`, dan Go. Browser dibuka memakai `xdg-open`, `open`, atau `start`, sesuai sistem operasi.

Jika browser tidak dapat dibuka otomatis, buka URL berikut secara manual:

```text
http://localhost:8080
```

## Menjalankan tanpa script

```bash
go run ./boilerplate/webapp
```

## Endpoint

```text
GET /
GET /api/health
```

## Struktur

```text
boilerplate/
├── .env.example
├── README.md
├── run.sh
└── webapp/
    ├── main.go
    └── static/index.html
```

Notifikasi Discord bersifat best effort. Jika webhook kosong atau gagal, server tetap dapat berjalan dan error hanya ditulis ke log.
