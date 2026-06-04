Остановка сервиса:
netstat -ano | findstr :8080
taskkill /PID <найденный_PID> /F

# Схема проекта:
link-service/
├── cmd/
│   └── server/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── handler/
│   │   └── handler.go
│   ├── model/
│   │   └── link.go
│   ├── repository/
│   │   └── postgres/
│   │       └── link_repository.go
│   ├── service/
│   │   └── link_service.go
│   └── middleware/
│       └── stats_middleware.go
├── migrations/
│   └── 001_init_links.up.sql
|   |__ 001_init_links.up.sql
|
├── pkg/
│   └── database/
│       └── postgres.go
├── go.mod
├── go.sum
├── README.md
|__ link_service.exe


# Cпособы запуска сервиса:
1. Базовый вариант:
  - go run ./cmd/server/main.go.
2. Запуск бинарника:
   ./link-service  или из папки запускаем файл link-service.exe. 

# Работа сервиса через bash:
1. Запуск сервиса : go run ./cmd/server/main.go.
2. Проверка здоровья сервиса: curl http://localhost:8080/health.
3. Создание короткой ссылки: curl -X POST http://localhost:8080/shorten \
                                  -H "Content-Type: application/json" \
                                  -d '{"UrlCode": "адрес"}'.
4. Переход по короткой ссылке: curl -I http://localhost:8080/link/"короткая ссылка"
5. Просмотр статистики: curl http://localhost:8080/stats.
6. Удаление ссылки: curl -X DELETE http://localhost:8080/link \
                         -H "Content-Type: application/json" \
                         -d '{"short_code": "короткая ссылка"}'
