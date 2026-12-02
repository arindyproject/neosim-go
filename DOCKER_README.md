# Docker Setup — neosim_go

Panduan menjalankan API **neosim_go** (Echo v5 + GORM/PostgreSQL + Redis) menggunakan Docker.

---

## Prerequisites

- [Docker](https://docs.docker.com/get-docker/) v20.10+
- [Docker Compose](https://docs.docker.com/compose/install/) **v2.24+** (lihat catatan komentar inline di bawah)

---

## Struktur File

```
.
├── cmd/api/main.go      # Entry point aplikasi
├── config/
│   ├── .env.dev         # Environment variables (dev) ← env_file di compose
│   └── ...
├── Dockerfile           # Multi-stage build (builder + alpine runtime)
├── docker-compose.yml   # App + PostgreSQL + Redis
└── .dockerignore
```

---

## Menjalankan dengan Docker Compose (Direkomendasikan)

```bash
docker compose up --build
```

| Perintah | Fungsi |
|---|---|
| `docker compose up -d --build` | Background mode |
| `docker compose logs -f app` | Lihat log app |
| `docker compose ps` | Status container |
| `docker compose down` | Stop & hapus container (data DB tetap) |
| `docker compose down -v` | Stop + **hapus data database** |

Aplikasi berjalan di **http://localhost:1323** (sesuai `SERVER_PORT` di `.env.dev`).

---

## Menjalankan Hanya App (Tanpa Compose)

```bash
docker build -t neosim-api .
docker run -p 1323:1323 --env-file config/.env.dev neosim-api
```

---

## Konfigurasi Environment

File `config/.env.dev` **tidak di-copy ke image** (di-ignore di `.dockerignore`), tapi di-mount lewat `env_file` saat runtime.

### Override Host di Docker

Di dalam Docker network, container saling terhubung lewat **nama service**, bukan `localhost`. `docker-compose.yml` sudah meng-override dua variable ini:

| Variable | Nilai di `.env.dev` (lokal) | Di-override compose jadi |
|---|---|---|
| `DB_HOST` | `localhost` | `postgres` |
| `REDIS_HOST` | `localhost` | `redis` |

> **Penting:** Pastikan config Go kamu membaca `DB_HOST`/`REDIS_HOST` dari environment, bukan hardcode `localhost`. Karena file yang sama dipakai untuk lokal (`go run`) dan Docker, tidak perlu diedit bolak-balik.

### Kredensial Database

Service `postgres` di compose menggunakan kredensial yang sama dengan `.env.dev`:

```
POSTGRES_USER     = users
POSTGRES_PASSWORD = rahasia
POSTGRES_DB       = neosim_go_dev_db
```

Jika kamu mengubah `DB_USER` / `DB_PASSWORD` / `DB_NAME` di `.env.dev`, **samakan juga** di bagian `postgres` pada `docker-compose.yml`.

---

## Catatan: Komentar Inline di .env.dev

File `.env.dev` kamu punya komentar inline, misalnya:

```env
JWT_ACCESS_TOKEN_EXP_MINUTES=10080 #1440 x 7hari
```

- **Docker Compose 2.24+** → sudah support komentar inline, aman langsung dipakai.
- **Compose versi lama** → nilai akan terbaca sebagai `"10080 #1440 x 7hari"` dan parsing `int` bisa gagal. Solusinya: pindahkan komentar ke baris sendiri untuk baris-baris berkomentar:

```env
# 1440 x 7 hari
JWT_ACCESS_TOKEN_EXP_MINUTES=10080
```

---

## Port

| Service | Port Host | Keterangan |
|---|---|---|
| API (Echo) | `1323` | Sesuai `SERVER_PORT` |
| PostgreSQL | `5432` | Bisa diakses dari host (pgAdmin/dbeaver) |
| Redis | `6379` | Bisa diakses dari host |

---

## Build Details

Dockerfile menggunakan **multi-stage build**:

1. **Builder stage** (`golang:1.26-alpine`): `go mod download` lebih dulu (cache layer), lalu build dengan `CGO_ENABLED=0` + `-ldflags="-s -w"`.
2. **Runtime stage** (`alpine:3.21`): hanya binary `main` + `ca-certificates` (SMTP TLS/HTTPS) + `tzdata` (`TimeZone=Asia/Jakarta`). Hasil akhir ~20–30 MB.

Setara dengan perintah di Makefile kamu:

```bash
go build -ldflags="-s -w" -o main ./cmd/api
```

---

## Development

### Database di Docker, app di lokal (paling nyaman)

```bash
docker compose up -d postgres redis
make run        # go run ./cmd/api/main.go
```

App lokal tetap baca `localhost` dari `.env.dev` — tidak perlu override apa pun.

### Full stack di Docker

```bash
docker compose up --build
```

---

## Troubleshooting

**`dial tcp: lookup postgres: no such host`**
→ `DB_HOST` masih terbaca `localhost`. Cek config Go benar-benar membaca env var, atau rebuild: `docker compose up --build --force-recreate app`.

**`strconv.Atoi: parsing "10080 #1440..."` (atau error parsing angka lain)**
→ Versi Compose kamu lama, tidak support komentar inline. Lihat bagian *Catatan: Komentar Inline* di atas.

**Container app langsung exit**
→ Cek log: `docker compose logs app`. Umumnya DB belum siap (sudah ditangani `healthcheck` + `depends_on`).

**Port 1323 / 5432 / 6379 sudah dipakai**
→ Ganti sisi kiri port mapping di `docker-compose.yml`, misal `"1324:1323"`.

**SMTP email tidak terkirim dari container**
→ Host SMTP seperti `smtp.gmail.com` diakses via internet, bukan masalah Docker. Pastikan `SMTP_PASSWORD` sudah benar (app password Gmail).
