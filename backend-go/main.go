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

	mux := http.NewServeMux()
	mux.HandleFunc("/", instrumentHandler("/", handleArmstrong))
	mux.HandleFunc("/admin", instrumentHandler("/admin", handleAdmin)) // скрытый админ-дашборд
	mux.HandleFunc("/db", instrumentHandler("/db", handleDB))
	mux.HandleFunc("/redis", instrumentHandler("/redis", handleRedis))
	mux.HandleFunc("/health", instrumentHandler("/health", handleHealth))
	mux.Handle("/metrics", promhttp.Handler())

	log.Println("Server starting on :5000")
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

func handleArmstrong(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ip := r.RemoteAddr
	db.Exec("INSERT INTO demo_visits (visitor_ip, page) VALUES ($1, $2)", ip, "/")
	ctx := r.Context()
	rdb.Incr(ctx, "dashboard_visits")

	html := `<!DOCTYPE html>
<html lang="ru">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>Louis Armstrong</title>
  <style>
    :root {
      --bg: #0c0a09;
      --gold: #d4af37;
      --cream: #f5f0e6;
      --dark: #1a1612;
    }
    * { margin: 0; padding: 0; box-sizing: border-box; }
    body {
      font-family: 'Georgia', serif;
      background: var(--bg);
      color: var(--cream);
      line-height: 1.7;
    }
    .hero {
      min-height: 100vh;
      display: flex;
      flex-direction: column;
      justify-content: center;
      align-items: center;
      text-align: center;
      background: linear-gradient(rgba(0,0,0,0.6), rgba(0,0,0,0.8)),
                  url('https://upload.wikimedia.org/wikipedia/commons/thumb/0/0e/Louis_Armstrong_restored.jpg/800px-Louis_Armstrong_restored.jpg') center/cover;
      padding: 40px 20px;
    }
    .hero h1 {
      font-size: clamp(3rem, 8vw, 6rem);
      color: var(--gold);
      text-shadow: 0 4px 20px rgba(0,0,0,0.8);
      letter-spacing: 2px;
    }
    .hero .subtitle {
      font-size: 1.5rem;
      margin-top: 10px;
      font-style: italic;
      opacity: 0.9;
    }
    .hero .years {
      margin-top: 20px;
      font-size: 1.2rem;
      color: var(--gold);
    }
    section {
      max-width: 900px;
      margin: 0 auto;
      padding: 80px 20px;
    }
    h2 {
      font-size: 2.5rem;
      color: var(--gold);
      margin-bottom: 30px;
      text-align: center;
    }
    p { margin-bottom: 20px; font-size: 1.15rem; }
    .quote {
      font-size: 1.8rem;
      font-style: italic;
      text-align: center;
      color: var(--gold);
      margin: 40px 0;
      padding: 20px;
      border-left: 4px solid var(--gold);
    }
    .facts {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
      gap: 30px;
      margin-top: 40px;
    }
    .fact {
      background: var(--dark);
      padding: 30px;
      border-radius: 12px;
      border: 1px solid #333;
    }
    .fact h3 { color: var(--gold); margin-bottom: 10px; }
    footer {
      text-align: center;
      padding: 40px;
      color: #888;
      border-top: 1px solid #333;
    }
  </style>
</head>
<body>
  <div class="hero">
    <h1>Louis Armstrong</h1>
    <div class="subtitle">Satchmo • Pops • The Ambassador of Jazz</div>
    <div class="years">1901 — 1971</div>
  </div>

  <section>
    <h2>Легенда джаза</h2>
    <p>Луи Армстронг — один из самых влиятельных музыкантов XX века. Его уникальный голос, виртуозная игра на трубе и невероятная харизма изменили джаз навсегда.</p>
    
    <div class="quote">
      «Если ты должен это спросить — ты никогда не узнаешь.»
    </div>

    <p>Родился в Новом Орлеане, вырос в бедности, но благодаря таланту и упорству стал всемирной звездой. Его записи 1920-х годов с Hot Five и Hot Seven считаются основой современного джаза.</p>

    <div class="facts">
      <div class="fact">
        <h3>🎺 Труба</h3>
        <p>Революционная техника игры и невероятный диапазон сделали его одним из величайших трубачей в истории.</p>
      </div>
      <div class="fact">
        <h3>🎤 Голос</h3>
        <p>Хриплый, неповторимый вокал. Песни What a Wonderful World и Hello, Dolly! стали хитами.</p>
      </div>
      <div class="fact">
        <h3>🌍 Влияние</h3>
        <p>Посол джаза. Гастролировал по всему миру и вдохновил миллионы музыкантов.</p>
      </div>
    </div>
  </section>

  <footer>
    В честь Луи Армстронга • What a Wonderful World
  </footer>
</body>
</html>`

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func handleAdmin(w http.ResponseWriter, r *http.Request) {
	// Старый технический дашборд доступен только по /admin
	visits, _ := rdb.Get(r.Context(), "dashboard_visits").Result()
	var dbVisits int
	db.QueryRow("SELECT COUNT(*) FROM demo_visits").Scan(&dbVisits)

	html := fmt.Sprintf(`<!DOCTYPE html>
<html><head><title>Admin</title>
<style>body{font-family:system-ui;background:#111;color:#eee;padding:40px;} a{color:#0f0;}</style>
</head><body>
<h1>Admin Dashboard</h1>
<p>Redis visits: %s</p>
<p>Postgres visits: %d</p>
<p><a href="/metrics">Metrics</a> | <a href="/db">DB</a> | <a href="/redis">Redis</a> | <a href="/health">Health</a></p>
<p><a href="http://localhost:3000">Grafana</a> | <a href="http://localhost:9090">Prometheus</a></p>
</body></html>`, visits, dbVisits)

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
	db.QueryRow("SELECT COUNT(*) FROM demo_visits").Scan(&count)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "version": version, "visits_in_db": count})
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
	json.NewEncoder(w).Encode(map[string]any{"status": "ok", "dashboard_visits": visits, "last_visit": last})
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
