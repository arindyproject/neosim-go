# Neosim API: Panduan Docker

Semua perintah dijalankan dari root `neosim-go/`.

## 1. Daftar service

| Service    | Fungsi                   | Jalan saat`up`           |
| ---------- | ------------------------ | ------------------------ |
| `api`      | REST API (port 1323)     | Ya                       |
| `postgres` | Database                 | Ya                       |
| `redis`    | Cache                    | Ya                       |
| `migrate`  | Migrasi (sekaligus seed) | Tidak, dijalankan manual |
| `seed`     | Seeder                   | Tidak, dijalankan manual |

## 2. Persiapan

Butuh Docker Engine atau Docker Desktop dengan Compose v2 (`docker compose`, bukan `docker-compose`).

```bash
docker --version
docker compose version
```

Pastikan perubahan kode ini sudah diterapkan:

- `config/config.go` membaca `APP_ENV`.
- `cmd/migrate` dan `cmd/seed` menolak `-env` yang berbeda dengan `APP_ENV`.
- `config/database.go` memakai `c.Env == "development"`.

Isi minimal `config/.env.dev`:

```env
APP_ENV=DEV
ENV=development
ENV_FILE=config/.env.dev
SERVER_PORT=1323
DB_USER=postgres
DB_PASS=ganti_password
DB_NAME=neosim
REDIS_PASSWORD=
JWT_SECRET=ganti_dengan_string_acak_panjang
```

Untuk `config/.env.prod`, pakai `APP_ENV=PROD`, `ENV=production`, `ENV_FILE=config/.env.prod`, dan password yang berbeda. Jangan commit file `.env` ke Git.

### Supaya tidak mengetik `--env-file` terus

Set sekali per sesi terminal (Compose 2.24 ke atas):

```bash
# Linux / macOS / Git Bash
export COMPOSE_ENV_FILES=config/.env.dev
```

```powershell
# PowerShell
$env:COMPOSE_ENV_FILES="config/.env.dev"
```

**Semua perintah di bawah menganggap variabel ini sudah di-set.** Kalau belum, tambahkan `--env-file config/.env.dev` setelah `docker compose`.

## 3. Menjalankan pertama kali

```bash
docker compose build api migrate seed
docker compose run --rm migrate
docker compose up -d
docker compose ps
```

## 4. Melihat yang sedang up

```bash
docker compose ps              # service project ini yang berjalan
docker compose ps -a           # termasuk yang berhenti atau gagal
docker compose ls              # semua project Compose di komputer
docker ps                      # semua container yang berjalan
docker compose top             # proses di dalam container
docker compose port api 1323   # port host yang dipakai API
docker stats                   # CPU dan RAM (Ctrl+C untuk keluar)
```

Arti kolom `STATUS`:

| Status                   | Arti                                             |
| ------------------------ | ------------------------------------------------ |
| `Up`                     | Berjalan                                         |
| `Up (healthy)`           | Berjalan dan lolos healthcheck (postgres, redis) |
| `Up (health: starting)`  | Masih dicek                                      |
| `Restarting`             | Crash berulang, cek log                          |
| `Exited (0)`             | Selesai normal                                   |
| `Exited (1)`atau lainnya | Gagal, cek log                                   |

Cek API:

- Health: [http://localhost:1323/](http://localhost:1323/)
- Swagger (hanya development): [http://localhost:1323/swagger/index.html](http://localhost:1323/swagger/index.html)
- RapiDoc (hanya development): [http://localhost:1323/docs](http://localhost:1323/docs)

## 5. Log

```bash
docker compose logs                      # semua service
docker compose logs -f api               # ikuti log API
docker compose logs --tail=100 api       # 100 baris terakhir
docker compose logs --since=10m api      # 10 menit terakhir
docker compose logs -f -t api postgres   # dua service, dengan waktu
```

## 6. Start, stop, restart

```bash
docker compose up -d            # nyalakan
docker compose stop             # hentikan, container tetap ada
docker compose start            # nyalakan lagi
docker compose restart api      # restart API saja
docker compose down             # hapus container dan network, DATA AMAN
```

> **Bahaya:**`docker compose down -v` menghapus volume, artinya ​**database, Redis, uploads, dan log hilang permanen**​.

`restart` tidak membaca ulang file env. Setelah mengubah env, jalankan:

```bash
docker compose up -d --force-recreate api
```

## 7. Setelah kode berubah

```bash
docker compose up -d --build api             # build ulang API
docker compose build --no-cache api          # build dari nol
```

## 8. Migrasi dan seed

Pakai `--build` supaya kode terbaru ikut.

```bash
docker compose run --rm --build migrate              # GORM auto-migrate
docker compose run --rm --build migrate -type=sql    # migrasi SQL
docker compose run --rm --build seed                 # seed saja
```

Khusus **DEV** (menghapus data):

```bash
docker compose run --rm --build migrate -fresh
docker compose run --rm --build seed -fresh
```

## 9. Masuk ke container

```bash
docker compose exec api sh
docker compose exec postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'
docker compose exec redis redis-cli
```

Perintah `psql` yang sering dipakai: `\dt` (daftar tabel), `\d nama_tabel` (struktur), `\q` (keluar).

Di Redis: `PING`, `DBSIZE`, `SCAN 0`.

### Cek apakah data seed sudah masuk

Masuk ke `psql` (perintah di atas), lalu jalankan query ini untuk melihat jumlah baris semua tabel:

```sql
SELECT table_name,
       (xpath('/row/c/text()',
          query_to_xml(format('SELECT count(*) AS c FROM public.%I', table_name),
                       false, true, '')))[1]::text::int AS jumlah
FROM information_schema.tables
WHERE table_schema = 'public' AND table_type = 'BASE TABLE'
ORDER BY jumlah, table_name;
```

Tabel kosong (`jumlah = 0`) muncul paling atas. Untuk tabel log atau transaksi, kosong itu wajar.

Lihat isi satu tabel:

```sql
SELECT * FROM farmasi_obat_golongans LIMIT 10;
```

Tekan `q` untuk keluar dari tampilan hasil yang panjang.

Kalau tabel master kosong, jalankan seeder dan cari baris `❌ Gagal seed ...`:

```bash
docker compose run --rm --build seed
```

Seeder berhenti di kegagalan pertama, jadi modul setelahnya belum dijalankan. Jangan pakai `-fresh` kalau data yang ada ingin dipertahankan.

### Akses database dari DBeaver / pgAdmin (DEV saja)

Buat file `docker-compose.db.yml`:

```yaml
services:
  postgres:
    ports:
      - "127.0.0.1:5433:5432"
```

```bash
docker compose -f docker-compose.yml -f docker-compose.db.yml up -d
```

Koneksi: host `localhost`, port `5433`, user, password, dan database sesuai env.

## 10. Backup dan restore

### Database

```bash
# Backup
docker compose exec postgres sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc -f /tmp/backup.dump'
docker compose cp postgres:/tmp/backup.dump ./backup.dump
```

```bash
# Restore (menimpa data yang ada)
docker compose stop api
docker compose cp ./backup.dump postgres:/tmp/backup.dump
docker compose exec postgres sh -c 'pg_restore -U "$POSTGRES_USER" -d "$POSTGRES_DB" --clean --if-exists /tmp/backup.dump'
docker compose start api
```

### Uploads

```bash
# Backup
docker compose cp api:/app/uploads ./uploads-backup
```

```bash
# Restore
docker compose cp ./uploads-backup/. api:/app/uploads
docker compose exec -u root api chown -R app:app /app/uploads
```

Data SIMRS bersifat sensitif. Simpan backup di tempat yang aman, jangan di Git, dan sesekali uji restore-nya.

## 11. Production

```bash
export COMPOSE_ENV_FILES=config/.env.prod
docker compose build api migrate
# backup database dulu (bagian 10)
docker compose run --rm migrate
docker compose up -d api
docker compose ps
```

- `migrate` juga menjalankan `SeedAll`, jadi data seed ikut masuk.
- Jangan pernah memakai `-fresh` atau `down -v`.
- Pasang reverse proxy HTTPS (Nginx, Caddy, atau Traefik) di depan API.

## 12. Bersih-bersih disk

```bash
docker system df         # pemakaian disk
docker image prune       # hapus image tanpa tag
docker builder prune     # hapus cache build
```

Hati-hati dengan `docker system prune --volumes` dan `docker volume prune`, karena data bisa ikut terhapus.

## 13. Troubleshooting

| Masalah                            | Penyebab umum                                | Solusi                                                                                               |
| ---------------------------------- | -------------------------------------------- | ---------------------------------------------------------------------------------------------------- |
| `DB_PASS wajib diisi`              | Env file tidak terbaca                       | Set`COMPOSE_ENV_FILES`atau pakai`--env-file`                                                         |
| `port is already allocated`        | Port 1323 dipakai proses lain                | Ganti`SERVER_PORT`                                                                                   |
| `password authentication failed`   | `DB_PASS`diubah setelah volume dibuat        | Ubah password lewat`psql`(`\password`)                                                               |
| `connection refused`ke DB/Redis    | Host masih`localhost`atau service belum siap | Cek`docker compose ps`                                                                               |
| API`Restarting`                    | Crash saat startup                           | `docker compose logs --tail=100 api`                                                                 |
| `permission denied`di logs/uploads | API berjalan sebagai user`app`               | `docker compose run --rm --no-deps -u root --entrypoint chown api -R app:app /app/uploads /app/logs` |
| `go.mod requires go >= x.y`        | `GO_VERSION`terlalu lama                     | Naikkan di`Dockerfile`                                                                               |
| Swagger 404                        | `ENV`bukan`development`                      | Cek env, lalu`up -d --force-recreate api`                                                            |

Lihat konfigurasi akhir Compose (​**menampilkan password**​, jangan dibagikan):

```bash
docker compose config
```
