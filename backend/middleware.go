package main

import (
	"crypto/sha256"
	"crypto/subtle"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

func isAllowedHost(host string, allowed []string) bool {
	if host == "127.0.0.1" || strings.EqualFold(host, "localhost") {
		return true
	}
	for _, h := range allowed {
		if strings.EqualFold(host, h) {
			return true
		}
	}
	return false
}

func isAllowedOrigin(origin string, allowed []string) bool {
	if origin == "http://127.0.0.1:5500" || origin == "http://localhost:5500" {
		return true
	}
	for _, o := range allowed {
		if strings.EqualFold(origin, o) {
			return true
		}
	}
	return false
}

func isProtectedRoute(path string) bool {
	if !strings.HasPrefix(path, "/api/") {
		return false
	}
	return path != "/api/health" && path != "/api/enrich"
}

func accessProtection(c Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil {
			host = r.Host
		}
		if !isAllowedHost(host, c.AllowedHosts) {
			apiError(w, 403, "invalid_host", "Invalid host header")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, e := url.Parse(origin)

			sameOrigin := e == nil &&
				(u.Scheme == "http" || u.Scheme == "https") &&
				strings.EqualFold(u.Host, r.Host)

			allowedFrontend := r.URL.Path == "/api/enrich" && isAllowedOrigin(origin, c.AllowedOrigins)

			if !sameOrigin && !allowedFrontend {
				apiError(w, 403, "invalid_origin", "Cross-origin requests are not allowed")
				return
			}
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if c.AppPassword != "" && isProtectedRoute(r.URL.Path) {
			u, p, ok := r.BasicAuth()
			uh, ph := sha256.Sum256([]byte(u)), sha256.Sum256([]byte(p))
			eu, ep := sha256.Sum256([]byte(c.AppUsername)), sha256.Sum256([]byte(c.AppPassword))
			match := subtle.ConstantTimeCompare(uh[:], eu[:]) & subtle.ConstantTimeCompare(ph[:], ep[:])
			if !ok || match != 1 {
				w.Header().Set("WWW-Authenticate", `Basic realm="LeadFlow"`)
				apiError(w, 401, "unauthorized", "Authentication required")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

type responseLog struct {
	http.ResponseWriter
	status int
}

func (w *responseLog) WriteHeader(s int) {
	if w.status == 0 {
		w.status = s
		w.ResponseWriter.WriteHeader(s)
	}
}
func (w *responseLog) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.WriteHeader(200)
	}
	return w.ResponseWriter.Write(b)
}
func requestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rw := &responseLog{ResponseWriter: w}
		defer func() {
			if recover() != nil {
				log.Print("Unexpected handler failure")
				if rw.status == 0 {
					apiError(rw, 500, "internal_error", "Unexpected server error")
				}
			}
			log.Printf("%s %s status=%d duration=%s", r.Method, r.Pattern, rw.status, time.Since(start))
		}()
		next.ServeHTTP(rw, r)
	})
}

// In-memory, global sliding minute window and UTC calendar-day quota. Counts attempted enrichment leads.
type quota struct {
	mu     sync.Mutex
	recent []time.Time
	day    string
	used   int
}

func newQuota() *quota { return &quota{} }
func (q *quota) reserve(n int) (bool, int) {
	q.mu.Lock()
	defer q.mu.Unlock()
	now := time.Now()
	day := now.UTC().Format("2006-01-02")
	if q.day != day {
		q.day = day
		q.used = 0
	}
	i := 0
	for i < len(q.recent) && now.Sub(q.recent[i]) >= time.Minute {
		i++
	}
	q.recent = append([]time.Time(nil), q.recent[i:]...)
	if q.used+n > 1000 {
		utc := now.UTC()
		next := time.Date(utc.Year(), utc.Month(), utc.Day()+1, 0, 0, 0, 0, time.UTC)
		return false, int(next.Sub(now).Seconds()) + 1
	}
	if len(q.recent)+n > 30 {
		return false, 60
	}
	for i := 0; i < n; i++ {
		q.recent = append(q.recent, now)
	}
	q.used += n
	return true, 0
}
func allowEnrichment(w http.ResponseWriter, q *quota, n int) bool {
	ok, retry := q.reserve(n)
	if !ok {
		w.Header().Set("Retry-After", strconv.Itoa(retry))
		apiError(w, 429, "rate_limit_exceeded", "Enrichment quota exceeded")
	}
	return ok
}
func corsMiddleware(c Config, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if origin != "" && isAllowedOrigin(origin, c.AllowedOrigins) {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.Header().Add("Vary", "Origin")

			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}

		next.ServeHTTP(w, r)
	})
}
