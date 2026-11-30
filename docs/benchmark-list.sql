-- Benchmark 1: Daftar artikel terbaru
-- Dataset: 1.000.003 artikel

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
ORDER BY ar.created_at DESC, ar.id DESC
LIMIT 10;