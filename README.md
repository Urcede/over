# Observability Stack

Полноценный стек для наблюдения (observability) с Go-бэкендом, PostgreSQL, Redis, Nginx, Prometheus, Grafana и Cloudflare Tunnel.

## Состав

| Сервис       | Описание                          | Порт   |
|--------------|-----------------------------------|--------|
| **backend-go** | Go-бэкенд (основной)             | 5001   |
| **nginx**      | Reverse proxy                    | 80     |
| **postgres**   | База данных                      | 5432   |
| **redis**      | Кэш / счётчики                   | 6379   |
| **prometheus** | Сбор метрик                      | 9090   |
| **grafana**    | Визуализация                     | 3000   |
| **cadvisor**   | Метрики контейнеров              | —      |
| **cloudflared**| Cloudflare Tunnel                | —      |

## Быстрый старт

```bash
# Клонируем репозиторий
git clone <твой-репозиторий>
cd observability-stack

# Создаём .env файл (пример)
cp .env.example .env
# Отредактируй .env — укажи пароли и токены

# Запускаем весь стек
docker compose up -d --build

# Проверяем статус
docker compose ps
