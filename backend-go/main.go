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
		prometheus.CounterOpts{Name: "http_requests_total", Help: "Total HTTP requests"},
		[]string{"method", "path", "status"},
	)
	httpRequestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{Name: "http_request_duration_seconds", Help: "Request duration"},
		[]string{"method", "path"},
	)
)

func init() {
	prometheus.MustRegister(httpRequestsTotal, httpRequestDuration)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

var db *sql.DB
var rdb *redis.Client

func main() {
	var err error
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=disable", pgHost, pgUser, pgPassword, pgDB)
	db, err = sql.Open("postgres", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		log.Fatal(err)
	}

	db.Exec(`CREATE TABLE IF NOT EXISTS demo_visits (
		id SERIAL PRIMARY KEY,
		visitor_ip TEXT,
		page TEXT,
		visited_at TIMESTAMP DEFAULT NOW()
	)`)

	rdb = redis.NewClient(&redis.Options{Addr: redisHost + ":6379", Password: redisPassword})
	rdb.Ping(ctx)

	mux := http.NewServeMux()
	mux.HandleFunc("/", instrument("/", handleHome))
	mux.HandleFunc("/admin", instrument("/admin", handleAdmin))
	mux.HandleFunc("/health", instrument("/health", handleHealth))
	mux.HandleFunc("/db", instrument("/db", handleDB))
	mux.HandleFunc("/redis", instrument("/redis", handleRedis))
	mux.Handle("/metrics", promhttp.Handler())

	log.Println("go-mon listening on :5000")
	log.Fatal(http.ListenAndServe(":5000", mux))
}

func instrument(path string, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &statusWriter{ResponseWriter: w, code: 200}
		next(rw, r)
		httpRequestsTotal.WithLabelValues(r.Method, path, fmt.Sprintf("%d", rw.code)).Inc()
		httpRequestDuration.WithLabelValues(r.Method, path).Observe(time.Since(start).Seconds())
	}
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (s *statusWriter) WriteHeader(code int) {
	s.code = code
	s.ResponseWriter.WriteHeader(code)
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	db.Exec("INSERT INTO demo_visits (visitor_ip, page) VALUES ($1, $2)", r.RemoteAddr, "/")
	rdb.Incr(r.Context(), "visits")

	html := `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>go-mon</title>
<style>
  :root { --bg:#0a0a0a; --fg:#e8e8e8; --muted:#888; --accent:#00add8; }
  * { margin:0; padding:0; box-sizing:border-box; }
  body {
    background:var(--bg);
    color:var(--fg);
    font-family: system-ui, -apple-system, sans-serif;
    min-height:100vh;
    display:flex;
    align-items:center;
    justify-content:center;
    text-align:center;
  }
  .wrap { max-width:640px; padding:40px 20px; }
  h1 { font-size:4.5rem; font-weight:300; letter-spacing:-2px; }
  h1 span { color:var(--accent); }
  p { margin-top:16px; color:var(--muted); font-size:1.1rem; }
  .meta { margin-top:48px; font-size:0.85rem; color:#555; }
</style>
</head>
<body>
  <div class="wrap">
    <h1>go<span>-mon</span></h1>
    <p>Minimal observability stack written in Go.</p>
    <div class="meta">PostgreSQL · Redis · Prometheus · Grafana · Loki · Alloy</div>
  </div>
</body>
</html>`
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(html))
}

func handleAdmin(w http.ResponseWriter, r *http.Request) {
	visits, _ := rdb.Get(r.Context(), "visits").Result()
	var count int
	db.QueryRow("SELECT COUNT(*) FROM demo_visits").Scan(&count)

	fmt.Fprintf(w, `<!DOCTYPE html><html><head><title>admin</title>
<style>body{background:#0a0a0a;color:#e8e8e8;font-family:system-ui;padding:40px;}a{color:#00add8;}</style></head>
<body><h1>admin</h1>
<p>redis visits: %s</p><p>postgres visits: %d</p>
<p><a href="/metrics">metrics</a> · <a href="/health">health</a> · <a href="/db">db</a> · <a href="/redis">redis</a></p>
<p><a href="http://localhost:3000">grafana</a> · <a href="http://localhost:9090">prometheus</a></p>
</body></html>`, visits, count)
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleDB(w http.ResponseWriter, r *http.Request) {
	var v string
	var c int
	db.QueryRow("SELECT version()").Scan(&v)
	db.QueryRow("SELECT COUNT(*) FROM demo_visits").Scan(&c)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"version": v, "visits": c})
}

func handleRedis(w http.ResponseWriter, r *http.Request) {
	v, _ := rdb.Get(r.Context(), "visits").Result()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"visits": v})
}
