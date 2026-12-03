package main

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

type EnrichmentClient struct {
	WebhookURL string
	APIKey     string
	HTTPClient *http.Client
}
type EnrichmentRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func NewEnrichmentClient(c Config) *EnrichmentClient {
	u, e := url.Parse(c.N8NWebhookURL)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		log.Fatal("N8N_WEBHOOK_URL must be a valid HTTPS URL")
	}
	return &EnrichmentClient{WebhookURL: c.N8NWebhookURL, APIKey: c.N8NAPIKey, HTTPClient: &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func (c *EnrichmentClient) Enrich(ctx context.Context, lead EnrichmentRequest) (*http.Response, error) {
	b, e := json.Marshal(lead)
	if e != nil {
		return nil, e
	}
	r, e := http.NewRequestWithContext(ctx, http.MethodPost, c.WebhookURL, bytes.NewReader(b))
	if e != nil {
		return nil, e
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("X-API-Key", c.APIKey)
	return c.HTTPClient.Do(r)
}
func validateLead(l *EnrichmentRequest) string {
	l.Name = clean(l.Name)
	l.Email = strings.ToLower(clean(l.Email))
	a, e := mail.ParseAddress(l.Email)
	if e != nil || a.Address != l.Email || len(l.Email) > 254 || strings.Count(l.Email, "@") != 1 {
		return "invalid_email"
	}
	if l.Name == "" || utf8.RuneCountInString(l.Name) > 255 {
		return "invalid_name"
	}
	return ""
}
func requestEnrichment(ctx context.Context, c *EnrichmentClient, l EnrichmentRequest) (int, json.RawMessage) {
	resp, e := c.Enrich(ctx, l)
	if e != nil {
		return 502, nil
	}
	defer resp.Body.Close()
	b, e := io.ReadAll(io.LimitReader(resp.Body, 1048577))
	if e != nil || len(b) > 1048576 || !json.Valid(b) {
		return 502, nil
	}
	var envelope struct {
		Status   string          `json:"status"`
		Reason   string          `json:"reason"`
		LeadType string          `json:"leadType"`
		Lead     json.RawMessage `json:"lead"`
		Company  json.RawMessage `json:"company"`
	}
	if json.Unmarshal(b, &envelope) != nil {
		return 502, nil
	}
	switch resp.StatusCode {
	case 200:
		if envelope.Status != "enriched" && envelope.Status != "cached" && envelope.Status != "partial" && envelope.Status != "failed" {
			return 502, nil
		}
		if (envelope.LeadType != "b2b" && envelope.LeadType != "consumer") || len(envelope.Lead) == 0 || len(envelope.Company) == 0 {
			return 502, nil
		}
		return 200, b
	case 400:
		if envelope.Status == "rejected" && (envelope.Reason == "invalid_email" || envelope.Reason == "invalid_name" || envelope.Reason == "invalid_mx") {
			return 400, b
		}
	case 503:
		if envelope.Reason == "database_unavailable" || envelope.Reason == "dns_unavailable" {
			safe, _ := json.Marshal(map[string]string{"status": "error", "reason": envelope.Reason, "message": "Enrichment temporarily unavailable"})
			return 503, safe
		}
	}
	return 502, nil
}
func enrichLead(c *EnrichmentClient, q *quota) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		var l EnrichmentRequest
		if !decodeJSON(w, r, &l, 4096) {
			return
		}
		if reason := validateLead(&l); reason != "" {
			apiError(w, 400, reason, "Invalid lead input")
			return
		}
		if !allowEnrichment(w, q, 1) {
			return
		}
		code, b := requestEnrichment(r.Context(), c, l)
		if b == nil {
			apiError(w, code, "enrichment_unavailable", "Enrichment service unavailable")
			return
		}
		writeJSON(w, code, b)
	}
}
func enrichBulk(c *EnrichmentClient, q *quota) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "POST") {
			return
		}
		var input struct {
			Leads []EnrichmentRequest `json:"leads"`
		}
		if !decodeJSON(w, r, &input, 65536) {
			return
		}
		if len(input.Leads) < 1 || len(input.Leads) > 10 {
			apiError(w, 400, "invalid_batch_size", "Provide 1 to 10 leads")
			return
		}
		for i := range input.Leads {
			if reason := validateLead(&input.Leads[i]); reason != "" {
				apiError(w, 400, reason, "All leads must be valid before processing")
				return
			}
		}
		if !allowEnrichment(w, q, len(input.Leads)) {
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
		defer cancel()
		type result struct {
			Index      int    `json:"index"`
			Email      string `json:"email"`
			HTTPStatus int    `json:"httpStatus"`
			Response   any    `json:"response"`
		}
		out := make([]result, 0, len(input.Leads))
		success := 0
		for i, l := range input.Leads {
			code := 504
			var b json.RawMessage
			if ctx.Err() == nil {
				code, b = requestEnrichment(ctx, c, l)
			}
			var payload any = b
			if b == nil {
				payload = map[string]string{"status": "error", "reason": "enrichment_unavailable"}
			}
			if code == 200 {
				success++
			}
			out = append(out, result{i, l.Email, code, payload})
		}
		state := "partial"
		if success == len(out) {
			state = "success"
		} else if success == 0 {
			state = "failed"
		}
		writeJSON(w, 200, map[string]any{"status": state, "count": len(out), "processed": success, "results": out})
	}
}
