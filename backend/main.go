package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Config struct {
	Port           string
	BindAddr       string
	N8NWebhookURL  string
	N8NAPIKey      string
	DatabaseURL    string
	AppUsername    string
	AppPassword    string
	AllowedHosts   []string
	AllowedOrigins []string
	FrontendDir    string
}

func splitCSVEnv(key string) []string {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if v := strings.TrimSpace(p); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func loadConfig() Config {
	_ = godotenv.Load()
	c := Config{
		Port:           os.Getenv("PORT"),
		BindAddr:       strings.TrimSpace(os.Getenv("BIND_ADDR")),
		N8NWebhookURL:  os.Getenv("N8N_WEBHOOK_URL"),
		N8NAPIKey:      os.Getenv("N8N_API_KEY"),
		DatabaseURL:    os.Getenv("DATABASE_URL"),
		AppUsername:    os.Getenv("APP_USERNAME"),
		AppPassword:    os.Getenv("APP_PASSWORD"),
		AllowedHosts:   splitCSVEnv("ALLOWED_HOSTS"),
		AllowedOrigins: splitCSVEnv("ALLOWED_ORIGINS"),
		FrontendDir:    strings.TrimSpace(os.Getenv("FRONTEND_DIR")),
	}
	if c.Port == "" {
		c.Port = "8080"
	}
	if c.BindAddr == "" {
		c.BindAddr = "127.0.0.1"
	}
	p, err := strconv.Atoi(c.Port)
	if err != nil || p < 1 || p > 65535 {
		log.Fatal("Invalid PORT")
	}
	if c.N8NWebhookURL == "" || c.N8NAPIKey == "" || c.DatabaseURL == "" {
		log.Fatal("N8N_WEBHOOK_URL, N8N_API_KEY and DATABASE_URL are required")
	}
	if (c.AppUsername == "") != (c.AppPassword == "") {
		log.Fatal("Set both APP_USERNAME and APP_PASSWORD, or neither for localhost development")
	}
	if c.AppPassword != "" && len(c.AppPassword) < 16 {
		log.Fatal("APP_PASSWORD must be at least 16 characters")
	}
	return c
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Print("Response encoding failed")
	}
}
func apiError(w http.ResponseWriter, status int, reason, message string) {
	state := "error"
	if status >= 400 && status < 500 {
		state = "rejected"
	}
	writeJSON(w, status, map[string]any{"status": state, "reason": reason, "message": message})
}
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any, limit int64) bool {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		apiError(w, 415, "unsupported_media_type", "Use application/json")
		return false
	}
	r.Body = http.MaxBytesReader(w, r.Body, limit)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	err = dec.Decode(dst)
	if err == nil {
		var extra any
		if e := dec.Decode(&extra); e != io.EOF {
			if e == nil {
				err = errors.New("multiple JSON values")
			} else {
				err = e
			}
		}
	}
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			apiError(w, 413, "body_too_large", "Request body is too large")
		} else {
			apiError(w, 400, "invalid_json", "Invalid JSON request body")
		}
		return false
	}
	return true
}
func method(w http.ResponseWriter, r *http.Request, allowed string) bool {
	if r.Method != allowed {
		w.Header().Set("Allow", allowed)
		apiError(w, 405, "method_not_allowed", "Method not allowed")
		return false
	}
	return true
}
func positiveID(w http.ResponseWriter, r *http.Request) (int, bool) {
	n, e := strconv.ParseInt(r.PathValue("id"), 10, 32)
	if e != nil || n <= 0 {
		apiError(w, 400, "invalid_id", "ID must be a positive integer")
		return 0, false
	}
	return int(n), true
}
func dbError(w http.ResponseWriter) {
	log.Print("Database operation failed")
	apiError(w, 503, "database_unavailable", "Database operation failed")
}
func health(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 3*time.Second)
		defer cancel()
		if db.Ping(ctx) != nil {
			dbError(w)
			return
		}
		writeJSON(w, 200, map[string]any{"status": "ok", "database": "connected"})
	}
}
func stats(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		var total, b2b, consumer, companies, enriched int64
		err := db.QueryRow(r.Context(), `SELECT (SELECT count(*) FROM leads),(SELECT count(*) FROM leads WHERE lead_type='b2b'),(SELECT count(*) FROM leads WHERE lead_type='consumer'),(SELECT count(*) FROM companies),(SELECT count(*) FROM companies WHERE enrichment_status='enriched')`).Scan(&total, &b2b, &consumer, &companies, &enriched)
		if err != nil {
			dbError(w)
			return
		}
		writeJSON(w, 200, map[string]any{"status": "success", "totalLeads": total, "b2bLeads": b2b, "consumerLeads": consumer, "totalCompanies": companies, "enrichedCompanies": enriched})
	}
}
func main() {
	c := loadConfig()
	db, err := ConnectDatabase(c.DatabaseURL)
	if err != nil {
		log.Fatal("Database connection failed")
	}
	defer db.Close()
	log.Print("Database connected successfully")
	client := NewEnrichmentClient(c)
	quota := newQuota()
	mux := http.NewServeMux()
	mux.HandleFunc("/api/health", health(db))
	mux.HandleFunc("/api/stats", stats(db))
	mux.Handle("/api/enrich", corsMiddleware(c, enrichLead(client, quota)))
	mux.HandleFunc("/api/enrich/bulk", enrichBulk(client, quota))
	mux.HandleFunc("/api/leads", getLeads(db))
	mux.HandleFunc("/api/leads/export", exportLeads(db))
	mux.HandleFunc("/api/leads/{id}", leadDetail(db))
	mux.HandleFunc("/api/companies", getCompanies(db))
	mux.HandleFunc("/api/companies/{id}", companyDetail(db))
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) { apiError(w, 404, "not_found", "Endpoint not found") })
	if c.FrontendDir != "" {
		mux.Handle("/", http.FileServer(http.Dir(c.FrontendDir)))
	} else {
		mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { apiError(w, 404, "not_found", "Endpoint not found") })
	}
	server := &http.Server{Addr: c.BindAddr + ":" + c.Port, Handler: requestLog(accessProtection(c, mux)), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 130 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	if c.AppPassword == "" {
		log.Print("Local development mode: application authentication disabled")
	}
	log.Print("Server running at http://" + server.Addr)
	stop, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	shutdownDone := make(chan struct{})
	go func() {
		defer close(shutdownDone)
		<-stop.Done()
		ctx, done := context.WithTimeout(context.Background(), 10*time.Second)
		defer done()
		_ = server.Shutdown(ctx)
	}()
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Print("HTTP server failed")
		cancel()
	}
	<-shutdownDone
}

func clean(s string) string { return strings.TrimSpace(s) }
