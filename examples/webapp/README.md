# Web app example

Boilerplate web app Go untuk memakai package `felino-mod` dan menginspeksi Neon/PostgreSQL secara read-only.

## Menjalankan

Dari root repository:

```bash
cp examples/webapp/.env.example examples/webapp/.env
# Isi NEON_DATABASE_URL di examples/webapp/.env

go run ./examples/webapp
```

Buka:

```text
http://localhost:8080
```

Jika memakai port lain:

```env
PORT=3000
```

## API

```text
GET /api/health
GET /api/schemas
GET /api/tables?schema=public
GET /api/query?sql=select%20current_database()
```

Semua query database tetap mengikuti batasan read-only dari package `neon`.
