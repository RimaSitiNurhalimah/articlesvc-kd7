-- 1. Tabel authors
CREATE TABLE IF NOT EXISTS authors (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name VARCHAR(255) NOT NULL
);

-- 2. Tabel articles
CREATE TABLE IF NOT EXISTS articles_kd7 (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    author_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_articles_author
        FOREIGN KEY (author_id)
        REFERENCES authors(id),

    -- Indeks pencarian bahasa campuran Indonesia dan Inggris
    search_vector TSVECTOR GENERATED ALWAYS AS (
        to_tsvector(
            'simple'::regconfig,
            title || ' ' || body
        )
    ) STORED
);

-- 3. Indeks pengurutan artikel terbaru
CREATE INDEX IF NOT EXISTS idx_articles_created_at
ON articles_kd7 (created_at DESC);

-- 4. Indeks filter author sekaligus pengurutan
CREATE INDEX IF NOT EXISTS idx_articles_author_created
ON articles_kd7 (author_id, created_at DESC);

-- 5. Indeks Full-Text Search
CREATE INDEX IF NOT EXISTS idx_articles_search_vector
ON articles_kd7 USING GIN (search_vector);
