# Article Service

**Build ID: kd7**

REST API untuk pengelolaan artikel menggunakan Golang, PostgreSQL, dan Redis. Aplikasi menyediakan fitur pembuatan artikel, pengambilan daftar artikel, pencarian teks, filter penulis, pagination, caching, dan idempotency.

## 1. Teknologi

- Go 1.23.10
- PostgreSQL 17
- Redis 7
- Docker dan Docker Compose
- REST API menggunakan `net/http`
- PostgreSQL driver: `pgx`
- Redis client: `go-redis`

## 2. Fitur

- Membuat artikel melalui `POST /articles`.
- Mengambil daftar artikel melalui `GET /articles`.
- Mengurutkan artikel berdasarkan waktu terbaru.
- Pencarian artikel berdasarkan judul dan isi.
- Filter artikel berdasarkan nama penulis.
- Pagination menggunakan parameter `page` dan `limit`.
- Redis caching untuk hasil daftar artikel.
- Idempotency menggunakan header `Idempotency-Key`.
- Validasi input dan penanganan error.
- Health check melalui `GET /health`.
- Structured logging untuk mencatat aktivitas HTTP.

## 3. Struktur Project

```text
articlesvc-kd7/
├── cmd/
│   └── main.go
├── internal/
│   ├── cache/
│   │   └── redis.go
│   ├── config/
│   │   └── config.go
│   ├── handler/
│   │   └── article_handler.go
│   ├── model/
│   │   ├── article.go
│   │   └── author.go
│   ├── repository/
│   │   ├── article_repository.go
│   │   └── postgres.go
│   └── service/
│       └── article_service.go
├── migrations/
│   ├── 001_create_tables.sql
│   ├── 002_seed_articles.sql
│   └── 003_create_idempotency_keys.sql
├── tests/
│   └── integration_test.go
├── docs/
│   ├── benchmark-list.sql
│   ├── benchmark-list.txt
│   ├── benchmark-large-author.sql
│   ├── benchmark-large-author.txt
│   ├── benchmark-long-tail.sql
│   ├── benchmark-long-tail.txt
│   ├── benchmark-search.sql
│   ├── benchmark-search.txt
│   └── benchmark-results.md
├── docker-compose.yml
├── go.mod
├── go.sum
└── README.md
```

## 4. Menjalankan Aplikasi

### Prasyarat

Pastikan perangkat sudah memiliki:

- Go 1.23 atau versi yang kompatibel.
- Docker Desktop.
- Docker Compose.

### Menjalankan PostgreSQL dan Redis

```bash
docker compose up -d
```

### Menjalankan migrasi database

Jalankan migrasi secara berurutan:

```powershell
Get-Content .\migrations\001_create_tables.sql -Raw | docker exec -i articlesvc-postgres psql -U article_user -d articlesvc_db
```

```powershell
Get-Content .\migrations\002_seed_articles.sql -Raw | docker exec -i articlesvc-postgres psql -U article_user -d articlesvc_db
```

```powershell
Get-Content .\migrations\003_create_idempotency_keys.sql -Raw | docker exec -i articlesvc-postgres psql -U article_user -d articlesvc_db
```

Catatan: migrasi seed menghasilkan dataset besar dan dijalankan satu kali pada database yang masih kosong. Jangan menjalankannya kembali pada database yang sudah berisi data tanpa memeriksa isi script.

### Menjalankan aplikasi

```bash
go mod tidy
go run ./cmd
```

Server berjalan pada port `8080`.

### Memeriksa kesehatan aplikasi

```http
GET http://localhost:8080/health
```

Health check memeriksa koneksi PostgreSQL dan Redis.

## 5. API Endpoints

| Method | Endpoint | Keterangan |
|---|---|---|
| POST | `/articles` | Membuat artikel |
| GET | `/articles` | Mengambil daftar artikel |
| GET | `/health` | Memeriksa kesehatan aplikasi |

### 5.1 POST /articles

Digunakan untuk membuat artikel baru.

**Request Header:**

```http
Content-Type: application/json
Idempotency-Key: unique-request-key-001
```

Header `Idempotency-Key` wajib disertakan untuk mencegah pembuatan artikel duplikat ketika client mengirim ulang permintaan yang sama.

**Request Body:**

```json
{
  "title": "Belajar Golang",
  "body": "Artikel tentang backend development",
  "author_id": 1
}
```

**HTTP Response:**

- `201 Created`: Artikel berhasil dibuat.
- `200 OK`: Permintaan duplikat dengan idempotency key dan payload yang sama.
- `400 Bad Request`: Data tidak valid.
- `409 Conflict`: Idempotency key digunakan kembali dengan payload berbeda.

### 5.2 GET /articles

Digunakan untuk mengambil daftar artikel berdasarkan waktu terbaru.

**Contoh Request:**

```text
GET /articles?page=1&limit=10
GET /articles?query=Golang
GET /articles?author=Rima
GET /articles?page=1&limit=10&query=Golang&author=Rima
```

**Query Parameters:**

| Parameter | Keterangan |
|---|---|
| `page` | Nomor halaman, dimulai dari 1 |
| `limit` | Jumlah artikel per halaman, maksimal 100 |
| `query` | Pencarian berdasarkan judul dan isi artikel |
| `author` | Filter berdasarkan nama penulis |

Nama penulis tidak diasumsikan unik. Jika beberapa penulis memiliki nama yang sama, artikel dari seluruh penulis dengan nama tersebut akan disertakan.

## 6. Database Design

Database menggunakan PostgreSQL dengan tabel utama `authors` dan `articles_kd7`, serta tabel pendukung `idempotency_keys`.

### 6.1 Authors

Menyimpan informasi penulis.

- `id`: Primary key.
- `name`: Nama penulis.

Nama penulis tidak menggunakan unique constraint karena beberapa penulis dapat memiliki nama yang sama.

### 6.2 Articles

Nama tabel aktual: `articles_kd7`.

- `id`: Primary key.
- `title`: Judul artikel.
- `body`: Isi artikel.
- `author_id`: Foreign key ke tabel `authors`.
- `created_at`: Waktu pembuatan artikel.
- `search_vector`: Generated `TSVECTOR` untuk pencarian teks.

Kolom `created_at` digunakan untuk pengurutan artikel terbaru dan tidak berubah ketika judul atau isi artikel diperbarui.

### 6.3 Idempotency Keys

Menyimpan informasi permintaan untuk mencegah artikel dibuat berulang akibat pengiriman request yang sama.

- `idempotency_key`: Primary key.
- `request_hash`: Hash dari payload permintaan.
- `response_body`: Respons hasil pembuatan artikel.
- `response_status`: Status respons.
- `created_at`: Waktu penyimpanan key.

### 6.4 Indexing Strategy

Index yang digunakan:

1. B-tree pada `created_at DESC` untuk pengambilan artikel terbaru.
2. B-tree gabungan `(author_id, created_at DESC)` untuk filter penulis dan pengurutan.
3. GIN pada `search_vector` untuk pencarian full-text.

Pencarian menggunakan konfigurasi PostgreSQL `simple` agar dapat memproses teks Indonesia dan Inggris tanpa stemming khusus bahasa.

Kolom `search_vector` dibuat menggunakan generated stored column sehingga nilainya mengikuti perubahan judul dan isi artikel.

## 7. Redis Caching

Redis digunakan untuk menyimpan hasil daftar artikel selama 60 detik.

Strategi cache invalidation menggunakan version key:

- `articles:cache:version`
- `articles:list:{version}:{hash}`

Ketika artikel baru dibuat, versi cache dinaikkan sehingga permintaan berikutnya menggunakan cache key versi terbaru.

Strategi ini membantu mengurangi pembacaan berulang ke PostgreSQL pada pola akses yang lebih banyak membaca daripada menulis.

## 8. Dataset dan Benchmark

### 8.1 Dataset

Dataset dibuat menggunakan `generate_series()` PostgreSQL.

- Data seed: 1.000.000 artikel.
- Artikel dibagi ke dalam konten berbahasa Indonesia dan Inggris.
- Sekitar 30% artikel dialokasikan kepada author utama.
- Penulis lainnya mewakili pola long-tail.
- Terdapat dua author berbeda dengan nama yang sama.
- Data pengujian aplikasi dapat menambah jumlah artikel di luar data seed.

### 8.2 Lingkungan Pengujian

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

### 8.3 Benchmark Results

Pengujian dilakukan menggunakan `EXPLAIN (ANALYZE, BUFFERS)`.

| Skenario | Execution Time |
|---|---:|
| Daftar artikel terbaru | 0,723 ms |
| Filter author utama (ID 1) | 0,282 ms |
| Filter author long-tail (ID 2) | 0,481 ms |
| Full-text search `optimization` | 1.151,829 ms |

Pada pencarian `optimization`, PostgreSQL menggunakan GIN index `idx_articles_search_vector` melalui Bitmap Index Scan dan Bitmap Heap Scan. Query menghasilkan 500.000 baris yang cocok.

Waktu pencarian lebih tinggi karena jumlah artikel yang cocok sangat besar sehingga PostgreSQL perlu membaca banyak halaman data.

Hasil benchmark merupakan pengukuran pada lingkungan pengujian lokal dan bukan jaminan performa pada lingkungan produksi.

### 8.4 Raw EXPLAIN Outputs

Hasil mentah setiap pengujian tersedia pada:

- `docs/benchmark-list.txt`
- `docs/benchmark-large-author.txt`
- `docs/benchmark-long-tail.txt`
- `docs/benchmark-search.txt`

Query pengujian tersedia pada file SQL dengan nama yang sama.

## 9. Testing

Pengujian dilakukan menggunakan Go testing.

### 9.1 Unit Test

Terdapat 7 pengujian unit yang mencakup:

- Pembuatan artikel valid.
- Validasi judul kosong.
- Validasi isi kosong.
- Validasi author ID.
- Penanganan error repository.
- Pengambilan daftar artikel.
- Pembatasan pagination.

### 9.2 Integration Test

Terdapat 3 skenario integration test:

- POST artikel berhasil.
- GET daftar artikel berhasil.
- POST artikel tanpa judul ditolak.

Total pengujian yang tercatat: 10 pengujian.

Jalankan seluruh pengujian menggunakan:

```bash
go test ./... -v
```

Catatan: integration test membutuhkan koneksi PostgreSQL dan Redis. Pastikan kedua layanan sudah berjalan sebelum pengujian.

## 10. AI Usage and Limitations

**Source brief: PDF parsed directly**

ChatGPT digunakan sebagai alat bantu selama pengerjaan assessment, meliputi eksplorasi desain, diskusi pemilihan teknologi, penyusunan kode awal, debugging, pengujian, dan dokumentasi.

Pengambilan keputusan desain tetap dilakukan berdasarkan pilihan dan persetujuan saya. Seluruh implementasi diperiksa kembali melalui pembacaan kode, pengujian, dan hasil eksekusi secara langsung.

### 10.1 Assessment Naming Requirements

Persyaratan penamaan khusus dari assessment telah diterapkan:
- Go module: `articlesvc-kd7`
- Main article table: `articles_kd7`
- README Build ID: `kd7`

### 10.2 Design Questions and Decisions

Berikut pertanyaan desain yang dibahas selama pengerjaan assessment beserta keputusan yang dipilih:

1. **Database dan alasan:** PostgreSQL dipilih karena mendukung relational data, SQL, indexing, full-text search, dan analisis query plan.
2. **API protocol:** REST API dipilih karena sederhana dan sesuai untuk layanan artikel.
3. **Schema dan indexes:** Menggunakan tabel `authors`, `articles_kd7`, dan `idempotency_keys`. Index yang digunakan adalah B-tree pada `created_at`, composite B-tree pada `author_id` dan `created_at`, serta GIN pada `search_vector`. Distribusi author yang tidak merata ditangani dengan indexing dan pengujian data skew.
4. **Author dengan nama sama:** Filter nama author mencakup seluruh author ID yang memiliki nama tersebut, bukan hanya satu ID.
5. **Pencarian bahasa Indonesia dan Inggris:** PostgreSQL Full-Text Search dengan konfigurasi `simple`, tanpa stemming khusus bahasa.
6. **Pagination:** Menggunakan `LIMIT` dan `OFFSET` berdasarkan nomor halaman.
7. **Perubahan judul dan isi artikel:** Kolom generated `search_vector` mengikuti perubahan judul dan isi secara otomatis. Namun, endpoint untuk mengedit artikel belum diimplementasikan.
8. **Caching:** Redis digunakan dengan cache key berversi dan TTL 60 detik untuk mengurangi pembacaan berulang.
9. **Validasi, error handling, dan idempotency:** Validasi input dilakukan pada service, sedangkan `Idempotency-Key` disimpan di PostgreSQL untuk mencegah pembuatan artikel duplikat akibat pengulangan request.
10. **Testing:** Menggunakan unit test dan integration test.
11. **Observability dan deployment:** Menggunakan structured request logging, health check, serta Docker Compose. Metrics endpoint belum diimplementasikan.

### 10.3 Real AI Failure and Correction

Salah satu keterbatasan yang ditemukan pada kode integration test berbantuan AI adalah penggunaan nilai `Idempotency-Key` yang tetap atau hard-coded.

**Prompt excerpt (ringkasan):**

Meminta bantuan membuat dan memeriksa integration test untuk endpoint `POST /articles`, termasuk memastikan artikel berhasil dibuat.

**AI-assisted initial implementation:**

Integration test menggunakan key tetap:

`integration-test-create-001`

Pendekatan ini tidak cocok untuk pengujian berulang karena key yang sama sudah tersimpan di database setelah pengujian pertama.

**Evidence:**

Saat integration test dijalankan kembali, server mengenali key tersebut sebagai request yang sudah pernah diproses dan mengembalikan HTTP `200` sebagai hasil replay. Test mengharapkan HTTP `201` untuk pembuatan artikel baru sehingga pengujian gagal.

**Correction:**

Saya memperbaiki integration test dengan membuat Idempotency-Key unik pada setiap eksekusi menggunakan timestamp:

`fmt.Sprintf("integration-test-create-%d", time.Now().UnixNano())`

Setelah perbaikan, `go test ./... -v` berhasil dijalankan. Seluruh 7 unit test dan 3 integration test lulus.

Kejadian ini menunjukkan bahwa kode yang dihasilkan atau dibantu AI tetap perlu diuji dalam kondisi nyata, termasuk ketika test dijalankan berulang kali.

### 10.4 Current Limitations

Beberapa hal yang belum diimplementasikan pada versi ini:
- Endpoint untuk memperbarui artikel belum tersedia.
- Metrics endpoint belum tersedia.
- Pagination belum memiliki perlindungan khusus terhadap nilai OFFSET yang sangat besar.
- Pengukuran benchmark dilakukan pada lingkungan lokal dan tidak menjamin performa yang sama pada lingkungan produksi.

AI digunakan sebagai alat bantu, bukan pengganti pemahaman dan tanggung jawab saya terhadap implementasi akhir.