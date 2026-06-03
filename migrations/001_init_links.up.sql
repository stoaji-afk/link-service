CREATE TABLE IF NOT EXISTS links (
    id        SERIAL PRIMARY KEY,
    ShortCode VARCHAR(50) UNIQUE NOT NULL,
    urlCode   TEXT NOT NULL,
    CreatedAt TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    Visits    INTEGER DEFAULT 0
);

-- Индекс для быстрого поиска по short_code
CREATE INDEX IF NOT EXISTS idx_links_short_code ON links(ShortCode);
