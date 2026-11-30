
# Article Service

Build ID: kd7

REST API untuk pengelolaan artikel menggunakan Golang, PostgreSQL, dan Redis.

## 1. Teknologi

- Go 1.23.10
- PostgreSQL 17
- Redis 7
- Docker dan Docker Compose
- REST API menggunakan net/http

## 2. Fitur

- Membuat artikel melalui POST /articles.
- Mengambil daftar artikel melalui GET /articles.
- Mengurutkan artikel berdasarkan waktu terbaru.
- Pencarian artikel berdasarkan judul dan isi.
- Filter artikel berdasarkan nama penulis.
- Pagination menggunakan page dan limit.
- Redis caching untuk daftar artikel.
- Validasi input dan penanganan error.
- Health check melalui GET /health.

## 3. Struktur Project

```text
articlesvc-kd7/
├── cmd/
│   └── main.go
├── internal/
│   ├── cache/
│   ├── config/
│   ├── handler/
│   ├── model/
│   ├── repository/
│   └── service/
├── migrations/
│   ├── 001_create_tables.sql
│   └── 002_seed_articles.sql
├── tests/
│   └── integration_test.go
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## 4. Menjalankan Aplikasi

### Menjalankan PostgreSQL dan Redis

```bash
docker compose up -d
```

### Menjalankan migrasi database

```powershell
Get-Content .\migrations\001_create_tables.sql -Raw | docker exec -i articlesvc-postgres psql -U article_user -d articlesvc_db
```

### Menjalankan aplikasi

```bash
go mod tidy
go run ./cmd
```

Server berjalan pada port 8080.

## 5. API Endpoints

| Method | Endpoint | Keterangan |
|---|---|---|
| POST | /articles | Membuat artikel |
| GET | /articles | Mengambil daftar artikel |
| GET | /health | Memeriksa kesehatan aplikasi |

### POST /articles

Request:

```json
{
  "title": "Belajar Golang",
  "body": "Artikel tentang backend development",
  "author_id": 1
}
```

### GET /articles

Contoh:

```text
GET /articles?page=1&limit=10
GET /articles?query=Golang
GET /articles?author=Rima
```

Pagination menggunakan page dan limit. Nilai limit maksimal adalah 100.

## 6. Database Design

Database menggunakan PostgreSQL dengan dua tabel utama:

### Authors
- id: Primary key.
- name: Nama penulis.

### Articles

Nama tabel aktual: `articles_kd7`.

- id: Primary key.
- title: Judul artikel.
- body: Isi artikel.
- author_id: Foreign key ke tabel authors.
- created_at: Waktu pembuatan artikel.
- search_vector: Generated TSVECTOR untuk pencarian teks.

### Indexing Strategy

Index yang digunakan:

1. B-tree pada `created_at DESC` untuk pengambilan artikel terbaru.
2. B-tree gabungan `(author_id, created_at DESC)` untuk filter penulis.
3. GIN pada `search_vector` untuk pencarian full-text.

Pencarian menggunakan konfigurasi PostgreSQL `simple` agar dapat memproses teks Indonesia dan Inggris tanpa stemming khusus bahasa.

Nama penulis tidak diasumsikan unik. Filter nama penulis menggunakan seluruh author ID yang cocok dengan nama tersebut.

## 7. Redis Caching

Redis digunakan untuk menyimpan hasil daftar artikel selama 60 detik.

Strategi cache invalidation menggunakan version key:
- `articles:cache:version`
- `articles:list:{version}:{hash}`

Ketika artikel baru dibuat, versi cache dinaikkan sehingga permintaan berikutnya menggunakan cache key versi terbaru.

## 8. Dataset dan Benchmark

### Dataset

Dataset dibuat menggunakan `generate_series()` PostgreSQL.

- Total artikel: 1.000.003.
- Total penulis: 10.000.
- Artikel untuk author utama: 300.003.
- Artikel untuk author lainnya: sekitar 71 artikel per penulis.
- Data seed: 500.000 artikel berbahasa Indonesia dan 500.000 artikel berbahasa Inggris.
- Dua author berbeda memiliki nama yang sama.

### Lingkungan Pengujian

| Komponen | Spesifikasi |
|---|---|
| Laptop | MSI Modern 14 C7M |
| CPU | AMD Ryzen 7 7730U |
| Core / Thread | 8 / 16 |
| RAM | 15,38 GB |
| OS | Windows 10 Home Single Language |
| OS Build | 26300 |
| PostgreSQL | 17 |
| Docker | 29.9.3 |
| Docker Compose | 5.7.1 |
| Go | 1.23.10 |
| Redis | 7-alpine |

### Benchmark Results

Pengujian menggunakan EXPLAIN (ANALYZE, BUFFERS).

| Skenario | Execution Time |
|---|---:|
| Daftar artikel terbaru | 0,525 ms |
| Filter author utama (ID 1) | 0,193 ms |
| Filter author long-tail (ID 2) | 0,313 ms |
| Full-text search `optimization` | 1.050,679 ms |

Pada pencarian `optimization`, PostgreSQL menggunakan Bitmap Index Scan melalui `idx_articles_search_vector` dan menemukan 500.000 artikel.

Waktu pencarian dipengaruhi jumlah artikel yang cocok dengan kata kunci dan jumlah halaman data yang harus dibaca.

Catatan: hasil benchmark merupakan pengukuran pada lingkungan pengujian lokal dan bukan jaminan performa pada lingkungan produksi.

## 9. Testing

Pengujian dilakukan menggunakan Go testing.

### Unit Test
7 pengujian berhasil:
- Pembuatan artikel valid.
- Validasi judul kosong.
- Validasi isi kosong.
- Validasi author ID.
- Penanganan error repository.
- Pengambilan daftar artikel.
- Pembatasan pagination.

### Integration Test
3 pengujian berhasil:
- POST artikel berhasil.
- GET daftar artikel berhasil.
- POST artikel tanpa judul ditolak.

Total: 10 pengujian berhasil.

Jalankan seluruh pengujian dengan:

```bash
go test ./... -v
```
