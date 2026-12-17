# Package Discord webhook

Package `discord` mengirim pesan ke Discord melalui webhook menggunakan HTTP standar Go.

Package path:

```go
import "github.com/felinonino500-maker/felino-mod/discord"
```

## Konfigurasi

Set environment variable berikut:

```env
DISCORD_WEBHOOK_URL=https://discord.com/api/webhooks/WEBHOOK_ID/WEBHOOK_TOKEN
```

Webhook adalah credential. Jangan commit URL webhook, mencetaknya ke log, atau memasukkannya ke response API.

Jika menggunakan file `.env`, muat file tersebut dari aplikasi dengan `godotenv` sebelum memanggil `discord.NewFromEnv()`:

```go
if err := godotenv.Load(".env"); err != nil {
	log.Printf("warning: .env tidak ditemukan")
}
```

## Mengirim pesan sederhana

```go
package main

import (
	"context"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/felinonino500-maker/felino-mod/discord"
)

func main() {
	_ = godotenv.Load(".env")

	client, err := discord.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := client.SendMessage(ctx, "Pesan dari aplikasi Go"); err != nil {
		log.Fatal(err)
	}
}
```

## Mengirim payload dengan username

```go
message := discord.Message{
	Content:   "Proses import selesai",
	Username:  "Felino Bot",
	AvatarURL: "https://example.com/avatar.png",
}

if err := client.Send(ctx, message); err != nil {
	return err
}
```

`SendMessage` dan `Send` menerima `context.Context`, memakai HTTP timeout 15 detik, dan mengembalikan error jika Discord merespons status non-2xx.

## Aturan payload

- Content wajib tidak kosong.
- Panjang content maksimal 2.000 karakter.
- URL webhook wajib menggunakan HTTPS.
- Host webhook harus berasal dari `discord.com` atau `discordapp.com`.
- Body request dikirim sebagai JSON.
- Response error tidak menyertakan body Discord, sehingga token webhook tidak ikut tersebar.

## Menambahkan ke project baru

```bash
go get github.com/felinonino500-maker/felino-mod@master
go get github.com/joho/godotenv
go mod tidy
```

## Verifikasi

```bash
gofmt -w discord/discord.go
go test ./discord
```

Untuk test aplikasi tanpa mengirim pesan sungguhan, gunakan fake HTTP transport pada test aplikasi atau pisahkan interface pengirim dari business service. Jangan memakai webhook production di unit test.
