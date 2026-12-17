# Package Firestore CRUD

Package `firestore` menyediakan operasi CRUD melalui Google Cloud Firestore REST API.

Import:

```go
import "github.com/felinonino500-maker/felino-mod/firestore"
```

## Environment

```env
FIRESTORE_PROJECT_ID=my-firebase-project
FIRESTORE_DATABASE_ID=(default)
FIRESTORE_ACCESS_TOKEN=oauth2-access-token
# FIRESTORE_API_KEY=optional-api-key
```

`FIRESTORE_ACCESS_TOKEN` direkomendasikan untuk backend. Token dikirim sebagai `Authorization: Bearer`. `FIRESTORE_API_KEY` bersifat optional dan dikirim sebagai query `key`.

Jangan menaruh credential di source code, commit `.env`, atau mencetak token ke log.

## Membuat client

```go
_ = godotenv.Load(".env")
client, err := firestore.NewFromEnv()
if err != nil {
	return err
}
```

`FIRESTORE_DATABASE_ID` default ke `(default)` jika kosong.

## Create

```go
ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
defer cancel()

document, err := client.Create(ctx, "users", "user-001", map[string]any{
	"name":   "Tanya",
	"active": true,
	"score":  10,
})
if err != nil {
	return err
}
fmt.Println(document.Name)
```

Jika `documentID` kosong, Firestore akan membuat ID:

```go
document, err := client.Create(ctx, "users", "", map[string]any{
	"name": "Tanpa ID manual",
})
```

## Get

```go
document, err := client.Get(ctx, "users", "user-001")
if err != nil {
	return err
}
fmt.Println(document.Fields)
```

## List

```go
documents, err := client.List(ctx, "users")
if err != nil {
	return err
}
for _, document := range documents {
	fmt.Println(document.Name)
}
```

`List` adalah operasi sederhana tanpa pagination. Untuk collection besar, tambahkan API pagination sebelum dipakai pada production.

## Update

Update seluruh field yang dikirim:

```go
document, err := client.Update(ctx, "users", "user-001", map[string]any{
	"active": false,
	"score":  11,
}, nil)
```

Update hanya field tertentu dengan update mask:

```go
document, err := client.Update(ctx, "users", "user-001", map[string]any{
	"active": false,
}, []string{"active"})
```

## Delete

```go
if err := client.Delete(ctx, "users", "user-001"); err != nil {
	return err
}
```

## Tipe data yang didukung

Map Go dikonversi ke Firestore REST `Value`:

- `string` menjadi `stringValue`.
- `bool` menjadi `booleanValue`.
- Integer menjadi `integerValue`.
- `float32`/`float64` menjadi `doubleValue`.
- `time.Time` menjadi `timestampValue`.
- `[]string`/`[]any` menjadi `arrayValue`.
- `map[string]any` menjadi `mapValue`.
- `nil` menjadi `nullValue`.

Gunakan tipe eksplisit jika presisi atau representasi Firestore penting.

## Command dependency

```bash
go get github.com/felinonino500-maker/felino-mod@master
go get github.com/joho/godotenv
go mod tidy
```

Package Firestore tidak menambah dependency eksternal; HTTP dan encoding JSON memakai standard library Go.

## Verifikasi

```bash
gofmt -w firestore/firestore.go
go test ./firestore
```
