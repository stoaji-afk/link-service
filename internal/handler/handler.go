package handler

import (
    "net/http"
    "strconv"

    "link-service/internal/service"

    "github.com/gin-gonic/gin"
)

type Handler struct {
    linkService *service.LinkService
}

func NewHandler(linkService *service.LinkService) *Handler {
    return &Handler{linkService: linkService}
}

func (h *Handler) CreateShortLink(c *gin.Context) {
    var req struct {
        URL string `json:"url"`
    }
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    shortCode, err := h.linkService.CreateShortLink(req.URL)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }

    c.JSON(http.StatusOK, gin.H{"short_code": shortCode})
}

func (h *Handler) GetOriginalURL(c *gin.Context) {
    shortCode := c.Param("short_code")
    linkURL, err := h.linkService.GetOriginalURL(shortCode)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, linkURL)
}

func (h *Handler) GetAllLinks(c *gin.Context) {
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

    links, err := h.linkService.GetAllLinks(limit, offset)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, links)
}

func (h *Handler) DeleteLink(c *gin.Context) {
    shortCode := c.Query("short_code")
    message, err := h.linkService.DeleteLink(shortCode)
    if err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, gin.H{"message": message})
}

func (h *Handler) GetStats(c *gin.Context) {
    stats, err := h.linkService.GetStats()
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, stats)
}

func (h *Handler) HealthHandler(c *gin.Context) {
    // Можно добавить проверку БД
    c.JSON(200, gin.H{
        "status":   "OK",
        "service":  "link-service",
        "version": "1.0.0",
    })
}
