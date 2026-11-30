-- Benchmark 2: Filter author utama
-- Author ID: 1
-- Jumlah artikel: 300.003

EXPLAIN (ANALYZE, BUFFERS)
SELECT
    ar.id,
    ar.title,
    ar.body,
    ar.author_id,
    au.name,
    ar.created_at
FROM articles_kd7 ar
JOIN authors au ON au.id = ar.author_id
WHERE ar.author_id = 1
ORDER BY ar.created_at DESC, ar.id DESC
LIMIT 10;