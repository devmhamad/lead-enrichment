package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidation(t *testing.T) {
	for _, tc := range []struct {
		lead EnrichmentRequest
		want string
	}{
		{EnrichmentRequest{" Example ", " TEST@GMAIL.COM "}, ""},
		{EnrichmentRequest{"Example", "invalid-email"}, "invalid_email"},
		{EnrichmentRequest{" ", "test@gmail.com"}, "invalid_name"},
	} {
		if got := validateLead(&tc.lead); got != tc.want {
			t.Errorf("got %q; want %q", got, tc.want)
		}
	}
}
func TestQuota(t *testing.T) {
	q := newQuota()
	if ok, _ := q.reserve(30); !ok {
		t.Fatal("initial quota denied")
	}
	if ok, _ := q.reserve(1); ok {
		t.Fatal("quota exceeded")
	}
}
func TestCSVSafe(t *testing.T) {
	if csvSafe("=1+1") != "'=1+1" || csvSafe("Normal") != "Normal" {
		t.Fatal("CSV escaping failed")
	}
}
func TestEnrichmentProxy(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "test-key" || r.Method != "POST" {
			t.Error("unexpected upstream request")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"status":"enriched","leadType":"consumer","lead":{"email":"test@gmail.com"},"company":null}`))
	}))
	defer upstream.Close()
	c := &EnrichmentClient{WebhookURL: upstream.URL, APIKey: "test-key", HTTPClient: upstream.Client()}
	handler := enrichLead(c, newQuota())
	r := httptest.NewRequest("POST", "/api/enrich", strings.NewReader(`{"name":"Test","email":"test@gmail.com"}`))
	r.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 200 || !json.Valid(w.Body.Bytes()) {
		t.Fatalf("unexpected status %d", w.Code)
	}
}
func TestInvalidRequests(t *testing.T) {
	handler := enrichLead(nil, newQuota())
	for _, body := range []string{`{}`, `{"name":123,"email":456}`, `{"name":"Test","email":"invalid"}`, `{"name":"Test","email":"test@gmail.com"} {}`} {
		r := httptest.NewRequest("POST", "/api/enrich", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 400 {
			t.Fatalf("got %d", w.Code)
		}
	}
}
