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
|   |__ 001_create_links_table.down.sgl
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
2. Создание короткой ссылки: curl -X POST http://localhost:8080/shorten \
                                  -H "Content-Type: application/json" \
                                  -d '{"UrlCode": "адрес"}'.

При созданни короткой ссылки проверяется наличие "адреса" в БД. Если есть - выводим уже созданную ссылку. Если нет - создаем новую ссылку.

3. Переход по короткой ссылке: curl http://localhost:8080/link/"к.ссылка"
   
4. Просмотр статистики: curl http://localhost:8080/stats.
   
5. Удаление ссылки: curl -X DELETE http://localhost:8080/link/"к.ссылка"
