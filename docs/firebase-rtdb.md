# Package Firebase Realtime Database

Package `rtdb` membaca data Firebase Realtime Database melalui REST API. Package ini hanya menyediakan operasi GET dan tidak melakukan write, update, atau delete.

Import:

```go
import "github.com/felinonino500-maker/felino-mod/rtdb"
```

## Konfigurasi

Tambahkan pada `.env`:

```env
FIREBASE_DATABASE_URL=https://project-id-default-rtdb.asia-southeast1.firebasedatabase.app
FIREBASE_AUTH_TOKEN=token-atau-id-token
```

`FIREBASE_AUTH_TOKEN` boleh kosong hanya jika Firebase Rules mengizinkan read tanpa autentikasi. Jangan commit `.env` dan jangan log token.

Jika menggunakan `.env`, muat dari aplikasi:

```go
_ = godotenv.Load(".env")
client, err := rtdb.NewFromEnv()
```

## Membaca data ke struct

```go
type User struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

client, err := rtdb.NewFromEnv()
if err != nil {
	return err
}

ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()

var user User
if err := client.Get(ctx, "users/user-001", &user); err != nil {
	return err
}
fmt.Println(user.Name)
```

Request yang dikirim setara dengan:

```text
GET https://project-id-default-rtdb.../users/user-001.json?auth=...
```

## Membaca map atau slice

```go
var users map[string]User
if err := client.Get(ctx, "users", &users); err != nil {
	return err
}

var values []string
if err := client.Get(ctx, "tags", &values); err != nil {
	return err
}
```

## Membaca JSON mentah

```go
raw, err := client.GetRaw(ctx, "settings")
if err != nil {
	return err
}
fmt.Println(string(raw))
```

Jika path tidak memiliki data, Firebase biasanya mengembalikan JSON `null`. `GetRaw` mengembalikan `null`, sedangkan `Get` mengikuti perilaku `encoding/json` saat decode ke target.

## Aturan path

- Path relatif terhadap root database, misalnya `users/user-001`.
- Slash awal dan akhir boleh digunakan.
- Query string tidak boleh dimasukkan ke path.
- Segment `.` dan `..` ditolak.
- Query option Firebase belum disediakan oleh package ini. Tambahkan API terstruktur jika membutuhkan `orderBy`, `limitToFirst`, atau filter lain.

## Error dan batas response

- Client memvalidasi URL database sebelum digunakan.
- URL harus memakai `http` atau `https`.
- Request timeout default adalah 15 detik.
- Response dibatasi sampai 10 MiB untuk mencegah pembacaan payload tidak terbatas.
- Response non-2xx dikembalikan sebagai error status tanpa body agar data internal tidak bocor ke log aplikasi.

## Menambahkan ke project baru

```bash
go get github.com/felinonino500-maker/felino-mod@master
go get github.com/joho/godotenv
go mod tidy
```

## Verifikasi

```bash
gofmt -w rtdb/rtdb.go
go test ./rtdb
```

Gunakan Firebase Rules dan token dengan permission minimum. Untuk backend production, gunakan service identity atau token yang dikelola secret manager, bukan token yang dikirim ke browser.
