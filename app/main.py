from fastapi import FastAPI, Request
from fastapi.responses import HTMLResponse
from prometheus_fastapi_instrumentator import Instrumentator
import random
import time
import os
import psycopg2
import redis
from datetime import datetime
from contextlib import contextmanager

app = FastAPI(title="DEMO", version="1.0.0")
Instrumentator().instrument(app).expose(app)

# Настройки баз
POSTGRES_HOST = os.getenv("POSTGRES_HOST", "postgres")
POSTGRES_USER = os.getenv("POSTGRES_USER", "appuser")
POSTGRES_PASSWORD = os.getenv("POSTGRES_PASSWORD", "")
POSTGRES_DB = os.getenv("POSTGRES_DB", "appdb")

REDIS_HOST = os.getenv("REDIS_HOST", "redis")
REDIS_PASSWORD = os.getenv("REDIS_PASSWORD", "")

@contextmanager
def get_db():
    conn = psycopg2.connect(
        host=POSTGRES_HOST,
        user=POSTGRES_USER,
        password=POSTGRES_PASSWORD,
        dbname=POSTGRES_DB
    )
    try:
        yield conn
    finally:
        conn.close()

def get_redis():
    return redis.Redis(
        host=REDIS_HOST,
        password=REDIS_PASSWORD or None,
        decode_responses=True
    )

def init_db():
    try:
        with get_db() as conn:
            cur = conn.cursor()
            cur.execute("""
                CREATE TABLE IF NOT EXISTS demo_visits (
                    id SERIAL PRIMARY KEY,
                    visitor_ip TEXT,
                    page TEXT,
                    visited_at TIMESTAMP DEFAULT NOW()
                )
            """)
            conn.commit()
            cur.close()
    except Exception as e:
        print(f"DB init error: {e}")

@app.on_event("startup")
async def startup():
    init_db()

def base_layout(title: str, active: str, content: str) -> str:
    return f"""<!DOCTYPE html>
<html lang="ru">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>{title}</title>
<style>
  * {{ box-sizing: border-box; margin: 0; padding: 0; }}
  body {{
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, "Helvetica Neue", Arial, sans-serif;
    background: #0a0a0a;
    color: #e5e5e5;
    min-height: 100vh;
    display: flex;
  }}

  .sidebar {{
    width: 260px;
    background: #141414;
    border-right: 1px solid #262626;
    padding: 36px 0;
    flex-shrink: 0;
    min-height: 100vh;
  }}
  .logo {{
    padding: 0 32px 36px;
    font-size: 1.5rem;
    font-weight: 700;
    letter-spacing: 1px;
    color: #ffffff;
  }}
  .menu {{
    display: flex;
    flex-direction: column;
  }}
  .menu a {{
    display: block;
    padding: 15px 32px;
    color: #a3a3a3;
    text-decoration: none;
    font-size: 0.95rem;
    border-left: 3px solid transparent;
    transition: all 0.15s ease;
  }}
  .menu a:hover {{
    background: #1f1f1f;
    color: #ffffff;
  }}
  .menu a.active {{
    background: #1f1f1f;
    color: #ffffff;
    border-left-color: #525252;
  }}

  .main {{
    flex: 1;
    padding: 56px 64px;
    max-width: 900px;
  }}
  .main h1 {{
    font-size: 2.1rem;
    font-weight: 600;
    margin-bottom: 12px;
    color: #ffffff;
  }}
  .subtitle {{
    color: #737373;
    margin-bottom: 40px;
    font-size: 1.05rem;
  }}
  .card {{
    background: #141414;
    border: 1px solid #262626;
    border-radius: 10px;
    padding: 28px;
    margin-bottom: 24px;
  }}
  .card h2 {{
    font-size: 1.15rem;
    font-weight: 500;
    margin-bottom: 14px;
    color: #d4d4d4;
  }}
  .card p, .card li {{
    color: #a3a3a3;
    line-height: 1.7;
  }}
  .card ul {{
    padding-left: 20px;
    margin-top: 8px;
  }}
  .card li {{
    margin-bottom: 8px;
  }}
  .stat {{
    display: inline-block;
    margin-right: 40px;
    margin-top: 12px;
  }}
  .stat strong {{
    display: block;
    font-size: 1.8rem;
    color: #ffffff;
    font-weight: 600;
  }}
  .stat span {{
    font-size: 0.85rem;
    color: #737373;
  }}
  a.back {{
    color: #737373;
    text-decoration: none;
    font-size: 0.9rem;
  }}
  a.back:hover {{
    color: #a3a3a3;
  }}
</style>
</head>
<body>
  <aside class="sidebar">
    <div class="logo">DEMO</div>
    <nav class="menu">
      <a href="/" class="{'active' if active == 'home' else ''}">Главная</a>
      <a href="/about" class="{'active' if active == 'about' else ''}">О проекте</a>
      <a href="/features" class="{'active' if active == 'features' else ''}">Возможности</a>
      <a href="/contact" class="{'active' if active == 'contact' else ''}">Контакты</a>
    </nav>
  </aside>

  <main class="main">
    {content}
  </main>
</body>
</html>"""

@app.get("/", response_class=HTMLResponse)
async def demo_page(request: Request):
    client_ip = request.client.host if request.client else "unknown"
    total_visits = 0
    recent_count = 0

    try:
        with get_db() as conn:
            cur = conn.cursor()
            cur.execute(
                "INSERT INTO demo_visits (visitor_ip, page) VALUES (%s, %s)",
                (client_ip, "/")
            )
            conn.commit()
            cur.execute("SELECT COUNT(*) FROM demo_visits")
            total_visits = cur.fetchone()[0]
            cur.execute("SELECT COUNT(*) FROM demo_visits WHERE visited_at > NOW() - INTERVAL '1 hour'")
            recent_count = cur.fetchone()[0]
            cur.close()
    except Exception:
        pass

    try:
        r = get_redis()
        r.incr("demo_page_views")
    except Exception:
        pass

    content = f"""
    <h1>Главная</h1>
    <p class="subtitle">Демонстрационная страница проекта</p>

    <div class="card">
      <h2>О платформе</h2>
      <p>Это официальная демонстрационная страница. Здесь представлена общая информация о проекте. Все технические детали и мониторинг вынесены в отдельные сервисы.</p>
    </div>

    <div class="card">
      <h2>Активность</h2>
      <div class="stat">
        <strong>{total_visits}</strong>
        <span>всего посещений</span>
      </div>
      <div class="stat">
        <strong>{recent_count}</strong>
        <span>за последний час</span>
      </div>
      <p style="margin-top: 16px;">Данные обновляются в реальном времени.</p>
    </div>
    """
    return base_layout("DEMO", "home", content)

@app.get("/about", response_class=HTMLResponse)
async def about():
    content = """
    <h1>О проекте</h1>
    <p class="subtitle">Что это и зачем</p>

    <div class="card">
      <h2>Описание</h2>
      <p>DEMO — учебный и демонстрационный стек, собранный для изучения DevOps-практик. Проект показывает, как собрать современное приложение с мониторингом, базами данных и безопасным внешним доступом.</p>
    </div>

    <div class="card">
      <h2>Состав стека</h2>
      <ul>
        <li><strong>FastAPI</strong> — бэкенд приложения</li>
        <li><strong>PostgreSQL</strong> — основная база данных (таблица посещений)</li>
        <li><strong>Redis</strong> — счётчики и кэш</li>
        <li><strong>Nginx</strong> — reverse proxy</li>
        <li><strong>Prometheus + Grafana + cAdvisor</strong> — мониторинг</li>
        <li><strong>Cloudflare Tunnel</strong> — внешний доступ без открытия портов</li>
      </ul>
    </div>

    <div class="card">
      <h2>Как развивался проект</h2>
      <p>Изначально был простой Nginx. Затем добавили базы данных (PostgreSQL и Redis), подключили бэкенд, настроили мониторинг и сделали демонстрационную страницу, которая наглядно показывает работу инфраструктуры без прямого отображения технических деталей.</p>
    </div>

    <p style="margin-top: 24px;"><a href="/" class="back">← Назад</a></p>
    """
    return base_layout("О проекте — DEMO", "about", content)

@app.get("/features", response_class=HTMLResponse)
async def features():
    content = """
    <h1>Возможности</h1>
    <p class="subtitle">Что умеет стек и куда развивать</p>

    <div class="card">
      <h2>Текущие возможности</h2>
      <ul>
        <li>Сбор метрик приложения и инфраструктуры (Prometheus + cAdvisor)</li>
        <li>Визуализация в Grafana</li>
        <li>Хранение данных в PostgreSQL с автоматическим созданием таблиц</li>
        <li>Счётчики в реальном времени через Redis</li>
        <li>Безопасный внешний доступ через Cloudflare Tunnel</li>
        <li>Health-checks и правильный порядок запуска сервисов</li>
      </ul>
    </div>

    <div class="card">
      <h2>Куда копать дальше</h2>
      <ul>
        <li><strong>CI/CD</strong> — GitHub Actions или GitLab CI для автоматической сборки и деплоя</li>
        <li><strong>Миграции БД</strong> — Alembic вместо ручного CREATE TABLE</li>
        <li><strong>Секреты</strong> — Docker Secrets или внешний vault вместо .env</li>
        <li><strong>Логирование</strong> — Loki + Promtail или ELK</li>
        <li><strong>Алерты</strong> — Alertmanager в Prometheus</li>
        <li><strong>Масштабирование</strong> — несколько реплик приложения за Nginx</li>
        <li><strong>Тесты</strong> — pytest + интеграционные тесты с Testcontainers</li>
        <li><strong>HTTPS</strong> — полноценный сертификат вместо только Cloudflare</li>
      </ul>
    </div>

    <p style="margin-top: 24px;"><a href="/" class="back">← Назад</a></p>
    """
    return base_layout("Возможности — DEMO", "features", content)

@app.get("/contact", response_class=HTMLResponse)
async def contact():
    content = """
    <h1>Контакты</h1>
    <p class="subtitle">Как связаться</p>

    <div class="card">
      <h2>GitHub</h2>
      <p>ghkl</p>
    </div>

    <div class="card">
      <h2>Проект</h2>
      <p>Учебный DevOps-стек. Вопросы и предложения по улучшению приветствуются.</p>
    </div>

    <p style="margin-top: 24px;"><a href="/" class="back">← Назад</a></p>
    """
    return base_layout("Контакты — DEMO", "contact", content)

@app.get("/db")
async def check_db():
    try:
        with get_db() as conn:
            cur = conn.cursor()
            cur.execute("SELECT COUNT(*) FROM demo_visits")
            count = cur.fetchone()[0]
            cur.close()
        return {"status": "ok", "total_visits": count}
    except Exception as e:
        return {"status": "error", "error": str(e)}

@app.get("/redis")
async def check_redis():
    try:
        r = get_redis()
        views = r.get("demo_page_views") or "0"
        return {"status": "ok", "page_views": views}
    except Exception as e:
        return {"status": "error", "error": str(e)}

@app.get("/health")
async def health():
    return {"status": "healthy"}
