package database

import (
    "database/sql"
    "fmt"
    _ "github.com/lib/pq"
    "link-service/internal/config"
)

func NewPostgresDB(cfg *config.Config) (*sql.DB, error) {
    connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName)

    db, err := sql.Open("postgres", connStr)
    if err != nil {
        return nil, err
    }

    if err = db.Ping(); err != nil {
        return nil, err
    }

    return db, nil
}

func EnsureTables(db *sql.DB) error {
    query := `
        CREATE TABLE IF NOT EXISTS links (
            id SERIAL PRIMARY KEY,
            short_code VARCHAR(50) UNIQUE NOT NULL,
            original_url TEXT NOT NULL,
            created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
            clicks INTEGER DEFAULT 0
        );
        CREATE INDEX IF NOT EXISTS idx_links_short_code ON links(short_code);
    `
    _, err := db.Exec(query)
    return err
}
