package model

import "time"

type Link struct {
    ID        int       `json:"id"`
    ShortCode string    `json:"short_code"`
    UrlCode   string    `json:"url"`
    CreatedAt time.Time `json:"created_at"`
    Visits    int       `json:"visits"`
}

type LinkURL struct {
    UrlCode string `json:"url"`
    Visits  int    `json:"visits"`
}

type LinkStatus struct {
    ShortCode string    `json:"short_code"`
    UrlCode   string    `json:"url"`
    CreatedAt time.Time `json:"created_at"`
    Visits    int       `json:"visits"`
}