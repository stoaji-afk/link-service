CREATE TABLE IF NOT EXISTS links (
    id        SERIAL PRIMARY KEY,
    shortcode VARCHAR(50) UNIQUE NOT NULL,
    urlCode   TEXT NOT NULL,
    createdat TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    visits    INTEGER DEFAULT 0
);

-- Индекс для быстрого поиска по short_code
CREATE INDEX IF NOT EXISTS idx_links_short_code ON links(shortcode);
