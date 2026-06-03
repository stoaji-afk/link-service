Остановка сервиса:
netstat -ano | findstr :8080
taskkill /PID <найденный_PID> /F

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
                                  -d '{"url": "адрес"}'.
4. Переход по короткой ссылке: curl -I http://localhost:8080/link/.[короткая ссылка]
5. Просмотр статистики: curl http://localhost:8080/stats.
6. Удаление ссылки: curl -X DELETE http://localhost:8080/link \
                         -H "Content-Type: application/json" \
                         -d '{"short_code": "короткая ссылка"}'

migrate -path migrations -database 'postgres://postgres:Qwerty!23456@localhost:5432/postgres?sslmode=disable' up
