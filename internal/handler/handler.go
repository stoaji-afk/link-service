package handler

import (
    "bytes"
    "fmt"
	"net/http"
    "net/url"

	"link-service/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
    linkService *service.LinkService
}

func NewHandler(linkService *service.LinkService) *Handler {
    return &Handler{linkService: linkService}
}

//Создание короткой ссылки
func (h *Handler) CreateShortLink(c *gin.Context) {
    var req struct {
        URL string `json:"UrlCode"`
    }

    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    if req.URL == "" {
     c.JSON(http.StatusBadRequest, gin.H{"error": "URL is required"})
     return
    }

    if _, err := url.ParseRequestURI(req.URL); err != nil {
     c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format"})
        return
    }

    if _, err := url.ParseRequestURI(req.URL); err != nil {
    c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format"})
    return
    }

    shortCode, err := h.linkService.CreateShortLink(req.URL)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"ShortCode": shortCode})
}

// Выбор оригинальной ссылки
func (h *Handler) GetOriginalURL(c *gin.Context) {
     shortCode := c.Param("shortCode")
     
     if shortCode == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "shortCode is required"})
        return
    }  

    linkURL, err := h.linkService.GetOriginalURL(shortCode)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, linkURL)
}

// Удаление ссылки
func (h *Handler) DeleteLink(c *gin.Context) {
    shortCode := c.Param("shortCode")
     if shortCode == "" {
        c.JSON(http.StatusBadRequest, gin.H{"error": "shortCode is required"})
        return
    }   

    message, err := h.linkService.DeleteLink(shortCode)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": message})
}

// Статус
func (h *Handler) GetStats(c *gin.Context) {

    var buffer bytes.Buffer

    stats, err := h.linkService.GetStats()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

     for _, stat:= range stats {
      buffer.WriteString(fmt.Sprintf("%+v\n", stat))
    }   

    c.Data(http.StatusOK, "text/plain; charset=utf-8", buffer.Bytes())
}
