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
    err := r.db.QueryRow("SELECT id, ShortCodee, urlCode, CreatedAt, Visits FROM links WHERE urlCode = $1", url).
        Scan(&link.ID, &link.ShortCode, &link.UrlCode, &link.CreatedAt, &link.Visits)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }
    return &link, nil
}

func (r *LinkRepository) Create(link *model.Link) error {
    query := "INSERT INTO links (id, ShortCode, urlCode, CreatedAt, Visits) VALUES ($1, $2, $3, $4, $5)"
    _, err := r.db.Exec(query, link.ID, link.ShortCode, link.UrlCode, link.CreatedAt, link.Visits)
    return err
}

func (r *LinkRepository) FindByShortCode(shortCode string) (*model.Link, error) {
    var link model.Link
    err := r.db.QueryRow("SELECT id, ShortCode, urlCode, CreatedAt, Visits FROM links WHERE ShortCode = $1", shortCode).
        Scan(&link.ID, &link.ShortCode, &link.UrlCode, &link.CreatedAt, &link.Visits)
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil
        }
        return nil, err
    }
    return &link, nil
}

func (r *LinkRepository) IncrementVisits(shortCode string) error {
    _, err := r.db.Exec("UPDATE links SET Visits = Visits + 1 WHERE ShortCode = $1", shortCode)
    return err
}

func (r *LinkRepository) DeleteByShortCode(shortCode string) error {
    _, err := r.db.Exec("DELETE FROM links WHERE ShortCode = $1", shortCode)
    return err
}

func (r *LinkRepository) GetAll(limit, offset int) ([]model.Link, error) {
    rows, err := r.db.Query("SELECT id, ShortCode, urlCode, CreatedAt, Visits FROM links LIMIT $1 OFFSET $2", limit, offset)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var links []model.Link
    for rows.Next() {
        var link model.Link
        err := rows.Scan(&link.ID, &link.ShortCode, &link.UrlCode, &link.CreatedAt, &link.Visits)
        if err != nil {
            return nil, err
        }
        links = append(links, link)
    }
    return links, nil
}

func (r *LinkRepository) GetStats() ([]model.LinkStatus, error) {
    rows, err := r.db.Query("SELECT ShortCode, urlCode, CreatedAt, Visits FROM links")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var stats []model.LinkStatus
    for rows.Next() {
        var stat model.LinkStatus
        err := rows.Scan(&stat.ShortCode, &stat.UrlCode, &stat.CreatedAt, &stat.Visits)
        if err != nil {
            return nil, err
        }
        stats = append(stats, stat)
    }
    return stats, nil
}