# Benchmark Results

## 1. Environment

Pengujian dilakukan menggunakan lingkungan lokal dengan spesifikasi:

- Device: MSI Modern 14 C7M
- Processor: AMD Ryzen 7 7730U with Radeon Graphics
- CPU: 8 cores / 16 logical processors
- RAM: 15.38 GB
- Operating System: Windows 10 Home Single Language
- Database: PostgreSQL 17
- Dataset: 1.000.000 artikel hasil seeding, ditambah data pengujian aplikasi.

## 2. Benchmark Summary

| Skenario | Rows Returned | Execution Time | Index |
|---|---:|---:|---|
| Daftar artikel terbaru | 10 | 0.723 ms | idx_articles_created_at |
| Author utama (ID 1) | 10 | 0.282 ms | idx_articles_author_created |
| Author long-tail (ID 2) | 10 | 0.481 ms | idx_articles_author_created |
| Full-text search (`optimization`) | 500.000 | 1151.829 ms | idx_articles_search_vector (GIN) |

Kolom Rows Returned menunjukkan jumlah baris yang dikembalikan oleh query setelah penerapan LIMIT. Pada skenario full-text search, terdapat 500.000 baris yang cocok sebelum penerapan LIMIT 10 pada hasil akhir API.

| Skenario | Execution Time | Index |
|---|---:|---|
| Daftar artikel terbaru | 0.723 ms | idx_articles_created_at |
| Author utama (ID 1) | 0.282 ms | idx_articles_author_created |
| Author long-tail (ID 2) | 0.481 ms | idx_articles_author_created |
| Full-text search (`optimization`) | 1151.829 ms | idx_articles_search_vector (GIN) |

## 3. Analysis

### 3.1 Daftar Artikel Terbaru

PostgreSQL menggunakan index `idx_articles_created_at` untuk mengambil artikel terbaru. Hasil pengujian menunjukkan execution time sebesar 0.723 ms.

### 3.2 Filter Author Utama

Pencarian artikel berdasarkan author ID 1 menggunakan index `idx_articles_author_created`. Execution time sebesar 0.282 ms.

### 3.3 Filter Author Long-tail

Pencarian artikel berdasarkan author ID 2 juga menggunakan index `idx_articles_author_created`. Execution time sebesar 0.481 ms.

### 3.4 Full-text Search

Pencarian menggunakan keyword `optimization` menghasilkan 500.000 baris. PostgreSQL menggunakan GIN index `idx_articles_search_vector` melalui Bitmap Index Scan dan Bitmap Heap Scan. Execution time sebesar 1151.829 ms.

Waktu pencarian lebih tinggi karena jumlah baris yang cocok sangat besar sehingga PostgreSQL perlu membaca banyak halaman data.

## 4. Raw EXPLAIN Outputs

Hasil mentah setiap pengujian disimpan pada file berikut:

- `benchmark-list.txt`
- `benchmark-large-author.txt`
- `benchmark-long-tail.txt`
- `benchmark-search.txt`

Query pengujian masing-masing tersedia dalam file SQL dengan nama yang sama.
