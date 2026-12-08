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

	// Подключение к PostgreSQL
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

	// Создаём таблицу визитов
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

	// Подключение к Redis
	rdb = redis.NewClient(&redis.Options{
		Addr:     redisHost + ":6379",
		Password: redisPassword,
	})
	if err = rdb.Ping(ctx).Err(); err != nil {
		log.Fatal("Redis ping:", err)
	}
	log.Println("Redis connected")

	// Маршруты
	http.HandleFunc("/", handleDashboard)
	http.HandleFunc("/db", handleDB)
	http.HandleFunc("/redis", handleRedis)
	http.HandleFunc("/health", handleHealth)
	http.HandleFunc("/metrics", handleMetrics) // простой endpoint для Prometheus

	log.Println("Go backend starting on :5000")
	log.Fatal(http.ListenAndServe(":5000", nil))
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

	html := fmt.Sprintf(`<!DOCTYPE html>
<html><head><title>Go Dashboard</title></head>
<body>
  <h1>Go Backend (observability-stack)</h1>
  <p>IP: %s</p>
  <p>Visits (Redis): %d</p>
  <p><a href="/db">PostgreSQL</a> | <a href="/redis">Redis</a> | <a href="/health">Health</a> | <a href="/metrics">Metrics</a></p>
</body></html>`, ip, visits)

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

func handleMetrics(w http.ResponseWriter, r *http.Request) {
	// Простой текстовый endpoint для Prometheus (можно позже заменить на prometheus client)
	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprintf(w, "# HELP go_backend_up Backend is up\n# TYPE go_backend_up gauge\ngo_backend_up 1\n")
}

func jsonError(w http.ResponseWriter, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]string{"status": "error", "error": err.Error()})
}
