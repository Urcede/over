# Louis Armstrong Tribute Site

Публичный сайт в честь легенды джаза Луи Армстронга.  
Под капотом — современный observability-стек на Go.

## Публичная часть

- **Сайт**: http://localhost  
  Красивая страница о Луи Армстронге.

## Техническая часть (скрыта от обычных посетителей)

| Сервис | Адрес | Описание |
|--------|-------|----------|
| Admin Dashboard | http://localhost/admin | Техническая панель |
| Go Metrics | http://localhost/metrics | Prometheus-метрики |
| Health | http://localhost/health | Health-check |
| Grafana | http://localhost:3000 | Дашборды (admin/admin) |
| Prometheus | http://localhost:9090 | Метрики |
| Alloy | http://localhost:12345 | Сборщик логов |

## Быстрый старт

```bash
cp .env.example .env
# Отредактируй .env
