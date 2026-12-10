package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"time"

	_ "github.com/lib/pq"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
)

var (
	pgHost     = getEnv("POSTGRES_HOST", "postgres")
	pgPort     = getEnv("POSTGRES_PORT", "5432")
	pgUser     = getEnv("POSTGRES_USER", "appuser")
	pgPassword = getEnv("POSTGRES_PASSWORD", "")
	pgDB       = getEnv("POSTGRES_DB", "appdb")

	redisHost     = getEnv("REDIS_HOST", "redis")
	redisPort     = getEnv("REDIS_PORT", "6379")
	redisPassword = getEnv("REDIS_PASSWORD", "")

	grafanaURL    = getEnv("GRAFANA_URL", "http://127.0.0.1:3000")
	prometheusURL = getEnv("PROMETHEUS_URL", "http://127.0.0.1:9090")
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
	dsn := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(pgUser, pgPassword),
		Host:     net.JoinHostPort(pgHost, pgPort),
		Path:     "/" + pgDB,
		RawQuery: "sslmode=disable&connect_timeout=5",
	}
	db, err = sql.Open("postgres", dsn.String())
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err = db.PingContext(ctx); err != nil {
		log.Fatalf("connect to PostgreSQL: %v", err)
	}

	if _, err = db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS demo_visits (
		id SERIAL PRIMARY KEY,
		visitor_ip TEXT,
		page TEXT,
		visited_at TIMESTAMP DEFAULT NOW()
	)`); err != nil {
		log.Fatalf("initialize visits table: %v", err)
	}

	rdb = redis.NewClient(&redis.Options{Addr: net.JoinHostPort(redisHost, redisPort), Password: redisPassword, ContextTimeoutEnabled: true})
	defer rdb.Close()
	if err = rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("connect to Redis: %v", err)
	}
	cancel()

	server := &http.Server{Addr: ":5000", Handler: newMux(), ReadHeaderTimeout: 5 * time.Second}
	log.Println("go-mon listening on :5000")
	log.Fatal(server.ListenAndServe())
}

func newMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", instrument("/", handleHome))
	mux.HandleFunc("GET /admin", instrument("/admin", handleAdmin))
	mux.HandleFunc("GET /health", instrument("/health", handleHealth))
	mux.HandleFunc("GET /ready", instrument("/ready", handleReady))
	mux.HandleFunc("GET /db", instrument("/db", handleDB))
	mux.HandleFunc("GET /redis", instrument("/redis", handleRedis))
	mux.Handle("GET /metrics", promhttp.Handler())
	return mux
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
	if r.Method == http.MethodGet {
		if _, err := db.ExecContext(r.Context(), "INSERT INTO demo_visits (visitor_ip, page) VALUES ($1, $2)", r.RemoteAddr, "/"); err != nil {
			dependencyError(w, "record PostgreSQL visit", err)
			return
		}
		if err := rdb.Incr(r.Context(), "visits").Err(); err != nil {
			log.Printf("increment Redis visits: %v", err)
		}
	}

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

var adminPage = template.Must(template.New("admin").Parse(`<!DOCTYPE html><html><head><title>admin</title>
<style>body{background:#0a0a0a;color:#e8e8e8;font-family:system-ui;padding:40px;}a{color:#00add8;}</style></head>
<body><h1>admin</h1>
<p>redis visits: {{.RedisVisits}}</p><p>postgres visits: {{.PostgresVisits}}</p>
<p><a href="/metrics">metrics</a> · <a href="/health">health</a> · <a href="/ready">ready</a> · <a href="/db">db</a> · <a href="/redis">redis</a></p>
<p><a href="{{.GrafanaURL}}">grafana</a> · <a href="{{.PrometheusURL}}">prometheus</a></p>
</body></html>`))

func handleAdmin(w http.ResponseWriter, r *http.Request) {
	visits, err := redisVisits(r.Context())
	if err != nil {
		dependencyError(w, "read Redis visits", err)
		return
	}
	var count int64
	if err := db.QueryRowContext(r.Context(), "SELECT COUNT(*) FROM demo_visits").Scan(&count); err != nil {
		dependencyError(w, "read PostgreSQL visits", err)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := struct {
		RedisVisits    string
		PostgresVisits int64
		GrafanaURL     string
		PrometheusURL  string
	}{visits, count, grafanaURL, prometheusURL}
	if err := adminPage.Execute(w, data); err != nil {
		log.Printf("render admin page: %v", err)
	}
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		dependencyError(w, "check PostgreSQL readiness", err)
		return
	}
	if err := rdb.Ping(ctx).Err(); err != nil {
		dependencyError(w, "check Redis readiness", err)
		return
	}
	handleHealth(w, r)
}

func handleDB(w http.ResponseWriter, r *http.Request) {
	var v string
	var c int64
	if err := db.QueryRowContext(r.Context(), "SELECT version(), COUNT(*) FROM demo_visits").Scan(&v, &c); err != nil {
		dependencyError(w, "read PostgreSQL status", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"version": v, "visits": c})
}

func handleRedis(w http.ResponseWriter, r *http.Request) {
	v, err := redisVisits(r.Context())
	if err != nil {
		dependencyError(w, "read Redis visits", err)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"visits": v})
}

func redisVisits(ctx context.Context) (string, error) {
	v, err := rdb.Get(ctx, "visits").Result()
	if errors.Is(err, redis.Nil) {
		return "0", nil
	}
	return v, err
}

func dependencyError(w http.ResponseWriter, operation string, err error) {
	log.Printf("%s: %v", operation, err)
	http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
}
