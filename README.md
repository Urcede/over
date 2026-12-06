# Observability Stack

Полный стек мониторинга: Nginx + FastAPI + Prometheus + Grafana + Ansible.

## Что внутри

- FastAPI-приложение с метриками
- Nginx как reverse proxy
- Prometheus + Grafana
- node-exporter и cAdvisor
- Ansible-плейбук для автоматического деплоя

## Пошаговый запуск

### Локально (Docker Compose)

```bash
# 1. Перейти в проект
cd observability-stack

# 2. Запустить
docker compose up -d --build

# 3. Проверить
docker compose ps
