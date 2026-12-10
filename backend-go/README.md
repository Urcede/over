# Go-бэкенд go-mon

Бэкенд слушает `:5000` внутри контейнера. Он создаёт таблицу `demo_visits` в PostgreSQL при старте и подключается к Redis. `/health` проверяет HTTP-процесс, `/ready` — подключения к PostgreSQL и Redis.

Для запуска приложения с базами и мониторингом используйте [инструкцию для Ubuntu](../README.md). Для проверки кода установите Go 1.27.5 или новее и выполните команды в Bash из корня проекта.

```bash
cd backend-go
go mod verify
go vet ./...
go test -v ./...
```

Если запускаете бинарь отдельно от Compose с уже доступными базами, задайте `POSTGRES_HOST`, `POSTGRES_PORT`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`, `REDIS_HOST`, `REDIS_PORT` и `REDIS_PASSWORD` в окружении. Для локальных адресов без Compose задайте хосты `127.0.0.1` с портами ваших экземпляров PostgreSQL и Redis. Для отладки используйте `go run .`.
