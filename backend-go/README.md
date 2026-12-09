# go-mon

Минималистичный observability-стек на Go.

Публичная страница — чистый тёмный лендинг.  
Вся техническая часть (метрики, логи, дашборды) доступна отдельно.

## Состав стека

| Сервис            | Образ / Сборка          | Назначение                              | Порт(ы)     |
|-------------------|-------------------------|-----------------------------------------|-------------|
| **backend-go**    | `./backend-go`          | Go-бэкенд (метрики, health, визиты)    | 5001 → 5000 |
| **caddy**         | `caddy:2-alpine`        | Reverse proxy                           | 80, 443     |
| **postgres**      | `postgres:16-alpine`    | База данных                             | 5432        |
| **redis**         | `redis:7-alpine`        | Кэш и счётчики                          | 6379        |
| **redis-exporter**| `oliver006/redis_exporter` | Метрики Redis                        | 9121        |
| **prometheus**    | `prom/prometheus`       | Сбор метрик                             | 9090        |
| **grafana**       | `grafana/grafana`       | Дашборды                                | 3000        |
| **loki**          | `grafana/loki`          | Хранение логов                          | 3100        |
| **alloy**         | `grafana/alloy`         | Сбор логов из Docker                    | 12345       |
| **cadvisor**      | `gcr.io/cadvisor/cadvisor` | Метрики контейнеров                  | —           |
| **cloudflared**   | `cloudflare/cloudflared`| Cloudflare Tunnel (опционально)         | —           |

## Структура проекта## Требования

- Docker + Docker Compose
- Файл `.env` с паролями (см. ниже)

## Запуск

### 1. Клонировать и перейти в проект

```bash
git clone <твой-репозиторий> go-mon
cd go-mon <<EOF
