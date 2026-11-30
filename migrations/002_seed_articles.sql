
BEGIN;

-- Membuat 9.999 author tambahan.
-- Dua author pertama memiliki nama yang sama.
INSERT INTO authors (name)
SELECT
    CASE
        WHEN n IN (1, 2) THEN 'Penulis Duplikat'
        ELSE 'Penulis Seed ' || n
    END
FROM generate_series(1, 9999) AS n;

-- Membuat daftar author untuk pembagian artikel.
CREATE TEMP TABLE seed_author_pool
ON COMMIT DROP AS
SELECT
    id,
    ROW_NUMBER() OVER (ORDER BY id) AS slot
FROM authors
WHERE id <> 1;

-- Memasukkan 1 juta artikel.
-- 300.000 artikel untuk author utama (id 1).
-- 700.000 artikel dibagikan ke 9.999 author lainnya.
INSERT INTO articles_kd7 (
    title,
    body,
    author_id,
    created_at
)
SELECT
    CASE
        WHEN n % 2 = 0
            THEN 'Teknologi Backend dan PostgreSQL'
        ELSE 'Backend Development with Golang'
    END,

    CASE
        WHEN n % 2 = 0
            THEN 'Artikel ini membahas pengembangan aplikasi menggunakan Golang, PostgreSQL, REST API, dan teknologi backend.'
        ELSE 'This article discusses backend engineering, database optimization, REST API development, and scalable applications.'
    END,

    CASE
        WHEN n <= 300000 THEN 1
        ELSE pool.id
    END,

    CURRENT_TIMESTAMP - (n * INTERVAL '1 second')

FROM generate_series(1, 1000000) AS n

LEFT JOIN seed_author_pool AS pool
    ON pool.slot = ((n - 300001) % 9999) + 1
    AND n > 300000;

ANALYZE authors;
ANALYZE articles_kd7;

COMMIT;