package main

import (
	"encoding/csv"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type SavedLead struct {
	ID            int       `json:"id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Domain        string    `json:"domain"`
	CompanyID     *int      `json:"companyId"`
	EmailProvider *string   `json:"emailProvider"`
	LeadType      string    `json:"leadType"`
	IsRoleEmail   bool      `json:"isRoleEmail"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

const leadCols = `l.id,l.name,l.email,l.domain,l.company_id,l.email_provider,l.lead_type,l.is_role_email,l.created_at,l.updated_at`

func leadFields(l *SavedLead) []any {
	return []any{&l.ID, &l.Name, &l.Email, &l.Domain, &l.CompanyID, &l.EmailProvider, &l.LeadType, &l.IsRoleEmail, &l.CreatedAt, &l.UpdatedAt}
}
func pagination(w http.ResponseWriter, r *http.Request) (int, int, bool) {
	limit, offset := 100, 0
	var e error
	if v := r.URL.Query().Get("limit"); v != "" {
		limit, e = strconv.Atoi(v)
		if e != nil || limit < 1 || limit > 100 {
			apiError(w, 400, "invalid_limit", "Limit must be 1 to 100")
			return 0, 0, false
		}
	}
	if v := r.URL.Query().Get("offset"); v != "" {
		offset, e = strconv.Atoi(v)
		if e != nil || offset < 0 || offset > 1000000 {
			apiError(w, 400, "invalid_offset", "Invalid offset")
			return 0, 0, false
		}
	}
	return limit, offset, true
}
func leadFilters(w http.ResponseWriter, r *http.Request) (string, string, bool) {
	s, t := clean(r.URL.Query().Get("search")), clean(r.URL.Query().Get("type"))
	if len(s) > 254 || (t != "" && t != "b2b" && t != "consumer") {
		apiError(w, 400, "invalid_filter", "Invalid search or lead type")
		return "", "", false
	}
	return s, t, true
}

const leadWhere = ` WHERE ($1::text='' OR strpos(lower(l.name),lower($1))>0 OR strpos(lower(l.email),lower($1))>0 OR strpos(lower(l.domain),lower($1))>0) AND ($2::text='' OR l.lead_type=$2)`

func getLeads(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		limit, offset, ok := pagination(w, r)
		if !ok {
			return
		}
		s, t, ok := leadFilters(w, r)
		if !ok {
			return
		}
		rows, e := db.Query(r.Context(), `SELECT `+leadCols+` FROM leads l`+leadWhere+` ORDER BY l.created_at DESC,l.id DESC LIMIT $3 OFFSET $4`, s, t, limit, offset)
		if e != nil {
			dbError(w)
			return
		}
		defer rows.Close()
		out := make([]SavedLead, 0)
		for rows.Next() {
			var l SavedLead
			if rows.Scan(leadFields(&l)...) != nil {
				dbError(w)
				return
			}
			out = append(out, l)
		}
		if rows.Err() != nil {
			dbError(w)
			return
		}
		writeJSON(w, 200, map[string]any{"status": "success", "count": len(out), "limit": limit, "offset": offset, "leads": out})
	}
}
func leadDetail(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" && r.Method != "DELETE" {
			w.Header().Set("Allow", "GET, DELETE")
			apiError(w, 405, "method_not_allowed", "Method not allowed")
			return
		}
		id, ok := positiveID(w, r)
		if !ok {
			return
		}
		if r.Method == "DELETE" {
			tag, e := db.Exec(r.Context(), `DELETE FROM leads WHERE id=$1`, id)
			if e != nil {
				dbError(w)
				return
			}
			if tag.RowsAffected() == 0 {
				apiError(w, 404, "not_found", "Lead not found")
				return
			}
			writeJSON(w, 200, map[string]any{"status": "success", "id": id})
			return
		}
		var l SavedLead
		var c json.RawMessage
		e := db.QueryRow(r.Context(), `SELECT `+leadCols+`, CASE WHEN c.id IS NULL THEN NULL ELSE `+companyJSON+` END FROM leads l LEFT JOIN companies c ON c.id=l.company_id WHERE l.id=$1`, id).Scan(append(leadFields(&l), &c)...)
		if errors.Is(e, pgx.ErrNoRows) {
			apiError(w, 404, "not_found", "Lead not found")
			return
		}
		if e != nil {
			dbError(w)
			return
		}
		writeJSON(w, 200, map[string]any{"status": "success", "lead": l, "company": c})
	}
}
func csvSafe(s string) string {
	t := strings.TrimLeft(s, " \t\r\n")
	if t != "" && strings.ContainsAny(t[:1], "=+-@") || strings.HasPrefix(s, "\t") || strings.HasPrefix(s, "\r") || strings.HasPrefix(s, "\n") {
		return "'" + s
	}
	return s
}
func exportLeads(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		s, t, ok := leadFilters(w, r)
		if !ok {
			return
		}
		rows, e := db.Query(r.Context(), `SELECT `+leadCols+` FROM leads l`+leadWhere+` ORDER BY l.id LIMIT 10001`, s, t)
		if e != nil {
			dbError(w)
			return
		}
		defer rows.Close()
		out := make([][]string, 0)
		for rows.Next() {
			var l SavedLead
			if rows.Scan(leadFields(&l)...) != nil {
				dbError(w)
				return
			}
			if len(out) == 10000 {
				apiError(w, 413, "export_too_large", "Filter the export to 10000 leads or fewer")
				return
			}
			company, provider := "", ""
			if l.CompanyID != nil {
				company = strconv.Itoa(*l.CompanyID)
			}
			if l.EmailProvider != nil {
				provider = *l.EmailProvider
			}
			out = append(out, []string{strconv.Itoa(l.ID), csvSafe(l.Name), csvSafe(l.Email), csvSafe(l.Domain), company, csvSafe(provider), csvSafe(l.LeadType), strconv.FormatBool(l.IsRoleEmail), l.CreatedAt.Format(time.RFC3339), l.UpdatedAt.Format(time.RFC3339)})
		}
		if rows.Err() != nil {
			dbError(w)
			return
		}
		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="leadflow-leads.csv"`)
		writer := csv.NewWriter(w)
		_ = writer.Write([]string{"id", "name", "email", "domain", "company_id", "email_provider", "lead_type", "is_role_email", "created_at", "updated_at"})
		_ = writer.WriteAll(out)
	}
}
