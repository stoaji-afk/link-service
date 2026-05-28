package postgres

import (
    "database/sql"
    "link-service/internal/model"
)

type LinkRepository struct {
    db *sql.DB
}

func NewLinkRepository(db *sql.DB) *LinkRepository {
    return &LinkRepository{db: db}
}

func (r *LinkRepository) FindByURL(url string) (*model.Link, error) {
    var link model.Link
    err := r.db.QueryRow("SELECT id, short_code, url, created_at, visits FROM links WHERE url = $1", url).
        Scan(&link.ID, &link.ShortCode, &link.URL, &link.CreatedAt, &link.Visits)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }
    return &link, nil
}

func (r *LinkRepository) Create(link *model.Link) error {
    query := "INSERT INTO links (id, short_code, url, created_at, visits) VALUES ($1, $2, $3, $4, $5)"
    _, err := r.db.Exec(query, link.ID, link.ShortCode, link.URL, link.CreatedAt, link.Visits)
    return err
}

func (r *LinkRepository) FindByShortCode(shortCode string) (*model.Link, error) {
    var link model.Link
    err := r.db.QueryRow("SELECT id, short_code, url, created_at, visits FROM links WHERE short_code = $1", shortCode).
        Scan(&link.ID, &link.ShortCode, &link.URL, &link.CreatedAt, &link.Visits)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }
    return &link, nil
}

func (r *LinkRepository) IncrementVisits(shortCode string) error {
    _, err := r.db.Exec("UPDATE links SET visits = visits + 1 WHERE short_code = $1", shortCode)
    return err
}

func (r *LinkRepository) DeleteByShortCode(shortCode string) error {
    _, err := r.db.Exec("DELETE FROM links WHERE short_code = $1", shortCode)
    return err
}

func (r *LinkRepository) GetAll(limit, offset int) ([]model.Link, error) {
    rows, err := r.db.Query("SELECT id, short_code, url, created_at, visits FROM links LIMIT $1 OFFSET $2", limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var links []model.Link
    for rows.Next() {
        var link model.Link
        err := rows.Scan(&link.ID, &link.ShortCode, &link.URL, &link.CreatedAt, &link.Visits)
        if err != nil {
            return nil, err
        }
        links = append(links, link)
    }
    return links, nil
}

func (r *LinkRepository) GetStats() ([]model.LinkStatus, error) {
    rows, err := r.db.Query("SELECT short_code, url, created_at, visits FROM links")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var stats []model.LinkStatus
    for rows.Next() {
        var stat model.LinkStatus
        err := rows.Scan(&stat.ShortCode, &stat.URL, &stat.CreatedAt, &stat.Visits)
        if err != nil {
            return nil, err
        }
        stats = append(stats, stat)
    }
    return stats, nil
}