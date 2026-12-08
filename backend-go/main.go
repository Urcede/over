package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

var (
	pgHost     = getEnv("POSTGRES_HOST", "postgres")
	pgUser     = getEnv("POSTGRES_USER", "appuser")
	pgPassword = getEnv("POSTGRES_PASSWORD", "")
	pgDB       = getEnv("POSTGRES_DB", "appdb")

	redisHost     = getEnv("REDIS_HOST", "redis")
	redisPassword = getEnv("REDIS_PASSWORD", "")
)

var (
	httpRequestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"method", "path", "status"},
	)
	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration in seconds",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path"},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal)
	prometheus.MustRegister(httpRequestDuration)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

var (
	db  *sql.DB
	rdb *redis.Client
)

func main() {
	var err error

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable",
		pgHost, pgUser, pgPassword, pgDB)
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal("Postgres open:", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		log.Fatal("Postgres ping:", err)
	}
	log.Println("PostgreSQL connected")

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS demo_visits (
			id SERIAL PRIMARY KEY,
			visitor_ip TEXT,
			page TEXT,
			visited_at TIMESTAMP DEFAULT NOW()
		)
	`)
	if err != nil {
		log.Fatal("Create table:", err)
	}

	rdb = redis.NewClient(&redis.Options{
		Addr:     redisHost + ":6379",
		Password: redisPassword,
	})
	if err = rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("Redis ping:", err)
	}
	log.Println("Redis connected")

	mux := http.NewServeMux()
	mux.HandleFunc("/", instrumentHandler("/", handleDashboard))
	mux.HandleFunc("/db", instrumentHandler("/db", handleDB))
	mux.HandleFunc("/redis", instrumentHandler("/redis", handleRedis))
	mux.HandleFunc("/health", instrumentHandler("/health", handleHealth))
	mux.Handle("/metrics", promhttp.Handler())

	log.Println("Go backend starting on :5000")
	log.Fatal(http.ListenAndServe(":5000", mux))
}

func instrumentHandler(path string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseWriter{ResponseWriter: w, status: 200}
		next(rw, r)
		duration := time.Since(start).Seconds()

		httpRequestsTotal.WithLabelValues(r.Method, path, fmt.Sprintf("%d", rw.status)).Inc()
		httpRequestDuration.WithLabelValues(r.Method, path).Observe(duration)
	}
}

type responseWriter struct {
	http.ResponseWriter
	status int
}

func (rw *responseWriter) WriteHeader(code int) {
	rw.status = code
	rw.ResponseWriter.WriteHeader(code)
}

func handleDashboard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ip := r.RemoteAddr
	_, err := db.Exec("INSERT INTO demo_visits (visitor_ip, page) VALUES ($1, $2)", ip, "/")
	if err != nil {
		log.Println("Insert error:", err)
	}

	ctx := r.Context()
	visits, _ := rdb.Incr(ctx, "dashboard_visits").Result()
	rdb.Set(ctx, "last_dashboard_visit", time.Now().Format(time.RFC3339), 0)

	// Получаем количество визитов из Postgres
	var dbVisits int
	db.QueryRow("SELECT COUNT(*) FROM demo_visits").Scan(&dbVisits)

	html := fmt.Sprintf(`<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Observability Stack</title>
  <style>
    :root {
      --bg: #0f1117;
      --card: #1a1d27;
      --accent: #00d4aa;
      --accent2: #7c5cfc;
      --text: #e8eaed;
      --muted: #9aa0a6;
      --border: #2d3139;
    }
    * { box-sizing: border-box; margin: 0; padding: 0; }
    body {
      font-family: 'Segoe UI', system-ui, -apple-system, sans-serif;
      background: var(--bg);
      color: var(--text);
      line-height: 1.6;
      min-height: 100vh;
    }
    .container { max-width: 1200px; margin: 0 auto; padding: 40px 20px; }
    header {
      text-align: center;
      margin-bottom: 50px;
    }
    header h1 {
      font-size: 3rem;
      background: linear-gradient(90deg, var(--accent), var(--accent2));
      -webkit-background-clip: text;
      -webkit-text-fill-color: transparent;
      margin-bottom: 10px;
    }
    header p { color: var(--muted); font-size: 1.2rem; }
    .stats {
      display: flex;
      gap: 20px;
      justify-content: center;
      margin: 30px 0 50px;
      flex-wrap: wrap;
    }
    .stat {
      background: var(--card);
      border: 1px solid var(--border);
      border-radius: 16px;
      padding: 20px 30px;
      text-align: center;
      min-width: 180px;
    }
    .stat .value {
      font-size: 2.2rem;
      font-weight: 700;
      color: var(--accent);
    }
    .stat .label { color: var(--muted); font-size: 0.9rem; }
    .grid {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
      gap: 20px;
    }
    .card {
      background: var(--card);
      border: 1px solid var(--border);
      border-radius: 16px;
      padding: 24px;
      transition: transform 0.2s, border-color 0.2s;
    }
    .card:hover {
      transform: translateY(-4px);
      border-color: var(--accent);
    }
    .card h3 {
      font-size: 1.3rem;
      margin-bottom: 8px;
      display: flex;
      align-items: center;
      gap: 10px;
    }
    .card p { color: var(--muted); font-size: 0.95rem; margin-bottom: 16px; }
    .card a {
      color: var(--accent);
      text-decoration: none;
      font-weight: 500;
    }
    .card a:hover { text-decoration: underline; }
    .badge {
      display: inline-block;
      padding: 4px 10px;
      border-radius: 20px;
      font-size: 0.75rem;
      font-weight: 600;
      background: #00d4aa22;
      color: var(--accent);
    }
    footer {
      text-align: center;
      margin-top: 60px;
      color: var(--muted);
      font-size: 0.9rem;
    }
  </style>
</head>
<body>
  <div class="container">
    <header>
      <h1>Observability Stack</h1>
      <p>Полноценный стек мониторинга на Go + Prometheus + Grafana + Loki</p>
    </header>

    <div class="stats">
      <div class="stat">
        <div class="value">%d</div>
        <div class="label">Визитов (Redis)</div>
      </div>
      <div class="stat">
        <div class="value">%d</div>
        <div class="label">Записей в Postgres</div>
      </div>
      <div class="stat">
        <div class="value">%s</div>
        <div class="label">Твой IP</div>
      </div>
    </div>

    <div class="grid">
      <div class="card">
        <h3>🐹 Go Backend <span class="badge">Core</span></h3>
        <p>Основной бэкенд на Go. Отдаёт метрики, пишет визиты в Postgres и Redis.</p>
        <a href="/health">Health</a> · <a href="/metrics">Metrics</a> · <a href="/db">DB</a>
      </div>

      <div class="card">
        <h3>⚡ Caddy <span class="badge">Proxy</span></h3>
        <p>Современный reverse proxy с автоматическим HTTPS и красивыми логами.</p>
        <a href="/">Главная</a>
      </div>

      <div class="card">
        <h3>🐘 PostgreSQL <span class="badge">Database</span></h3>
        <p>Основная база данных. Хранит историю визитов.</p>
        <a href="/db">Статус</a>
      </div>

      <div class="card">
        <h3>🔴 Redis <span class="badge">Cache</span></h3>
        <p>Кэш и счётчики в реальном времени.</p>
        <a href="/redis">Статус</a>
      </div>

      <div class="card">
        <h3>📊 Prometheus <span class="badge">Metrics</span></h3>
        <p>Сбор и хранение метрик со всех сервисов.</p>
        <a href="http://localhost:9090" target="_blank">Открыть UI</a>
      </div>

      <div class="card">
        <h3>📈 Grafana <span class="badge">Dashboards</span></h3>
        <p>Визуализация метрик и логов. Логин: admin / admin</p>
        <a href="http://localhost:3000" target="_blank">Открыть Grafana</a>
      </div>

      <div class="card">
        <h3>📝 Loki + Alloy <span class="badge">Logs</span></h3>
        <p>Централизованный сбор логов через Grafana Alloy.</p>
        <a href="http://localhost:3100" target="_blank">Loki</a> · <a href="http://localhost:12345" target="_blank">Alloy</a>
      </div>

      <div class="card">
        <h3>📦 cAdvisor <span class="badge">Containers</span></h3>
        <p>Метрики потребления ресурсов контейнерами.</p>
        <span style="color:var(--muted)">Работает в фоне</span>
      </div>
    </div>

    <footer>
      Observability Stack • Go Backend • %s
    </footer>
  </div>
</body>
</html>`, visits, dbVisits, ip, time.Now().Format("02.01.2006 15:04"))

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func handleDB(w http.ResponseWriter, r *http.Request) {
	var version string
	var count int
	err := db.QueryRow("SELECT version()").Scan(&version)
	if err != nil {
		jsonError(w, err)
		return
	}
	err = db.QueryRow("SELECT COUNT(*) FROM demo_visits").Scan(&count)
	if err != nil {
		jsonError(w, err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"status": "ok", "version": version, "visits_in_db": count,
	})
}

func handleRedis(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	if err := rdb.Ping(ctx).Err(); err != nil {
		jsonError(w, err)
		return
	}
	visits, _ := rdb.Get(ctx, "dashboard_visits").Result()
	last, _ := rdb.Get(ctx, "last_dashboard_visit").Result()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"status": "ok", "dashboard_visits": visits, "last_visit": last,
	})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}

func jsonError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]string{"status": "error", "error": err.Error()})
}
