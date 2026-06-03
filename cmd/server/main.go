package main

import (
    "context"
    "os"
    "os/signal"
    "syscall"
    "time"
	"net/http"

    "link-service/internal/config"
    "link-service/internal/handler"
    "link-service/internal/repository/postgres"
    "link-service/internal/service"
    "link-service/internal/middleware"
    "link-service/pkg/database"
    "log"

    "github.com/gin-gonic/gin"
)

func main() {
    cfg := config.Load()

    // Переключаем режим Gin в зависимости от окружения
    if cfg.GINMode == "release" { 
        gin.SetMode(gin.ReleaseMode)
    }

    db, err := database.NewPostgresDB(cfg)
    if err != nil {
        log.Fatalf("Ошибка: %v", err)
    }

    if err := database.EnsureTables(db); err != nil {
    log.Fatalf("Ошибка: %v", err)
    }

    defer db.Close()

    // Инициализация репозитория
    linkRepo := postgres.NewLinkRepository(db)

    // Инициализация сервиса
    linkService := service.NewLinkService(linkRepo)

    // Инициализация обработчиков
    h := handler.NewHandler(linkService)

    statsMW := middleware.NewStatsMiddleware()

    // Создаём роутер с уже подключёнными Logger и Recovery
    r := gin.Default()

    // Добавляем только кастомные middleware
    r.Use(statsMW.Handler())

    // Регистрация маршрутов
    r.POST("/shorten", h.CreateShortLink)
    r.GET("/link/:short_code", h.GetOriginalURL)
    r.GET("/links", h.GetAllLinks)
    r.DELETE("/link", h.DeleteLink)
    r.GET("/stats", h.GetStats)
    r.GET("/admin/stats", func(c *gin.Context) { c.JSON(200, statsMW.Data()) })
    r.GET("/health", h.HealthHandler)
    
    // Создание сервера
    srv := &http.Server{
        Addr:    cfg.ServerPort,
        Handler: r,
    }

    // Запуск сервера в отдельной горутине
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatalf("Ошибка: %v", err)
        }
    }()

    // Ожидание сигналов ОС для graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit

    // Graceful shutdown с таймаутом 5 секунд
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    if err := srv.Shutdown(ctx); err != nil {
            log.Fatalf("Ошибка: %v", err)
    }
}