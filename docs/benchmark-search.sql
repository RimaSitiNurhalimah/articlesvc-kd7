-- Benchmark 4: Full-text search
-- Keyword: optimization
-- Hasil pengujian: 500.000 artikel ditemukan
-- Index: idx_articles_search_vector (GIN)

EXPLAIN (ANALYZE, BUFFERS)
SELECT id, title
FROM articles_kd7
WHERE search_vector @@ websearch_to_tsquery('simple', 'optimization');