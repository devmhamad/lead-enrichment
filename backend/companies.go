package main

import (
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
)

const companyJSON = `jsonb_build_object('id',c.id,'domain',c.domain,'name',c.company_name,'websiteUrl',c.website_url,'title',c.site_title,'description',c.site_description,'industry',c.industry,'logo',c.logo_url,'linkedinUrl',c.linkedin_url,'facebookUrl',c.facebook_url,'instagramUrl',c.instagram_url,'phone',c.phone,'businessEmail',c.business_email,'address',c.address,'generator',c.website_generator,'extractionMethod',c.extraction_method,'enrichmentStatus',c.enrichment_status,'services',c.services,'techStack',c.tech_stack,'contactEmail',c.contact_email,'domainRegisteredAt',c.domain_registered_at,'foundedYear',c.founded_year,'lastEnrichedAt',c.last_enriched_at,'leadCount',(SELECT count(*) FROM leads l2 WHERE l2.company_id=c.id))`

func getCompanies(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		limit, offset, ok := pagination(w, r)
		if !ok {
			return
		}
		s := clean(r.URL.Query().Get("search"))
		if len(s) > 254 {
			apiError(w, 400, "invalid_filter", "Search too long")
			return
		}
		rows, e := db.Query(r.Context(), `SELECT `+companyJSON+` FROM companies c WHERE ($1::text='' OR strpos(lower(c.domain),lower($1))>0 OR strpos(lower(coalesce(c.company_name,'')),lower($1))>0 OR strpos(lower(coalesce(c.industry,'')),lower($1))>0) ORDER BY c.created_at DESC,c.id DESC LIMIT $2 OFFSET $3`, s, limit, offset)
		if e != nil {
			dbError(w)
			return
		}
		defer rows.Close()
		out := make([]json.RawMessage, 0)
		for rows.Next() {
			var c json.RawMessage
			if rows.Scan(&c) != nil {
				dbError(w)
				return
			}
			out = append(out, c)
		}
		if rows.Err() != nil {
			dbError(w)
			return
		}
		writeJSON(w, 200, map[string]any{"status": "success", "count": len(out), "limit": limit, "offset": offset, "companies": out})
	}
}
func companyDetail(db *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !method(w, r, "GET") {
			return
		}
		id, ok := positiveID(w, r)
		if !ok {
			return
		}
		var c json.RawMessage
		e := db.QueryRow(r.Context(), `SELECT `+companyJSON+` FROM companies c WHERE c.id=$1`, id).Scan(&c)
		if errors.Is(e, pgx.ErrNoRows) {
			apiError(w, 404, "not_found", "Company not found")
			return
		}
		if e != nil {
			dbError(w)
			return
		}
		writeJSON(w, 200, map[string]any{"status": "success", "company": c})
	}
}
