# Package chatbot OpenRouter dan Gemini

Package `chatbot` menyediakan API percakapan yang sama untuk OpenRouter dan Google Gemini.

Import:

```go
import "github.com/felinonino500-maker/felino-mod/chatbot"
```

Provider dipilih melalui `AI_PROVIDER`:

```env
AI_PROVIDER=openrouter
```

atau:

```env
AI_PROVIDER=gemini
```

## Konfigurasi environment

### OpenRouter

```env
AI_PROVIDER=openrouter
OPENROUTER_API_KEY=sk-or-v1-...
OPENROUTER_MODEL=openai/gpt-4o-mini
```

### Gemini

```env
AI_PROVIDER=gemini
GEMINI_API_KEY=AIza...
GEMINI_MODEL=gemini-2.0-flash
```

Variable umum:

```env
AI_MODEL=nama-model-override
AI_SYSTEM_PROMPT=Anda adalah asisten aplikasi.
AI_BASE_URL=optional-base-url-override
```

Jika `AI_PROVIDER` kosong, provider dipilih dari key yang tersedia. `AI_API_KEY` dapat dipakai sebagai key umum. Model dapat diganti tanpa mengubah source code.

Simpan key di `.env` atau secret manager. Jangan commit atau mencetak key ke log.

## Contoh penggunaan

```go
package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/joho/godotenv"
	"github.com/felinonino500-maker/felino-mod/chatbot"
)

func main() {
	_ = godotenv.Load(".env")

	client, err := chatbot.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	result, err := client.Chat(ctx, []chatbot.Message{
		{Role: "user", Content: "Jelaskan cara kerja modul ini secara singkat."},
	}, chatbot.Options{MaxTokens: 500})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Text)
}
```

## Percakapan multi-turn

```go
messages := []chatbot.Message{
	{Role: "system", Content: "Jawab dalam bahasa Indonesia."},
	{Role: "user", Content: "Apa itu PostgreSQL?"},
	{Role: "assistant", Content: "PostgreSQL adalah database relasional."},
	{Role: "user", Content: "Sebutkan kelebihannya."},
}

result, err := client.Chat(ctx, messages, chatbot.Options{})
```

`assistant` otomatis dipetakan menjadi role `model` untuk Gemini. System prompt global juga dapat diatur melalui `AI_SYSTEM_PROMPT`.

## API yang digunakan

- OpenRouter: OpenAI-compatible `POST /api/v1/chat/completions`.
- Gemini: `POST /v1beta/models/{model}:generateContent`.

Response provider dinormalisasi menjadi:

```go
type Response struct {
	Provider chatbot.Provider
	Model    string
	Text     string
}
```

Package tidak mengaktifkan streaming. Tambahkan API streaming terpisah jika aplikasi membutuhkan token incremental.

## Menambahkan ke project baru

```bash
go get github.com/felinonino500-maker/felino-mod@master
go get github.com/joho/godotenv
go mod tidy
```

## Verifikasi

```bash
gofmt -w chatbot/chatbot.go
go test ./chatbot
```

## Keamanan dan reliability

Gunakan context timeout, retry dengan backoff hanya untuk status yang memang retryable, dan batasi ukuran input dari user. Jangan mengirim credential, connection string, atau data sensitif ke model tanpa policy yang jelas. Simpan provider dan model di konfigurasi agar mudah diganti.
