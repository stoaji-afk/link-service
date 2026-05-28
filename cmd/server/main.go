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
    if cfg.GINMode == "release" { // добавьте поле GINMode в config
        gin.SetMode(gin.ReleaseMode)
    }

    db, err := database.NewPostgresDB(cfg)
    if err != nil {
        log.Fatalf("Failed to connect to database: %v", err)
    }
    defer db.Close()

    // Инициализация репозитория
    linkRepo := postgres.NewLinkRepository(db)

    // Инициализация сервиса
    linkService := service.NewLinkService(linkRepo)

    statsMW := middleware.NewStatsMiddleware()

    // Инициализация обработчиков
    h := handler.NewHandler(linkService)

    // Настройка Gin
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

    // Создание сервера
    srv := &http.Server{
        Addr:    cfg.ServerPort,
        Handler: r,
    }

    // Запуск сервера в отдельной горутине
    go func() {
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            panic(err)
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
        panic(err)
    }
}