# Gobackend

Go backend API dengan Fiber, PostgreSQL, MinIO/S3, JWT, dan Google OAuth.

**Repository:** https://github.com/cecep31/fiberbackend  
**Docker Hub:** https://hub.docker.com/r/cecep31/gobackend

## Setup

Siapkan `.env`:

```bash
cp .env.example .env
```

Edit `.env` dan isi minimal:
- `DATABASE_URL`: PostgreSQL DSN (wajib)
- `S3_ENDPOINT`, `S3_BUCKET`, `S3_ACCESS_KEY`, `S3_SECRET_KEY`
- `JWT_KEY`: String rahasia untuk JWT
- `GOOGLE_CLIENT_ID`, `GOOGLE_CLIENT_SECRET`, `DOMAIN` (untuk Google OAuth)

Jalankan:

```bash
# Windows
.\rundev.ps1

# Linux/macOS
chmod +x rundev.bash
./rundev.bash

# atau
go run .
```

Server di `http://localhost:8080`

## Docker

```bash
docker build -t gobackend .
docker run --rm -p 8080:8080 --env-file .env gobackend
```

## API Routes

**Auth:** POST `/auth/login`, GET `/auth/oauth`, GET `/auth/oauth/callback`, GET/PUT `/auth/profile`

**Users:** GET/POST `/v1/users`, GET/DELETE `/v1/users/:id`, GET `/v1/writers`

**Posts:** GET/POST `/v1/posts`, GET `/v1/posts/random`, GET `/v1/posts/:slug`, PUT/DELETE `/v1/posts/:id`, POST `/v1/posts/image`

Gunakan header `Authorization: Bearer <token>` untuk endpoint yang memerlukan autentikasi.

## Build

```bash
go build -o dist/gobackend .
```

## Test

```bash
go test ./...
```
