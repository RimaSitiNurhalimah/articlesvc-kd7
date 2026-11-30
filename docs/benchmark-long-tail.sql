-- Benchmark 3: Filter author long-tail
-- Author ID: 2
-- Jumlah artikel: sekitar 71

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
WHERE ar.author_id = 2
ORDER BY ar.created_at DESC, ar.id DESC
LIMIT 10;