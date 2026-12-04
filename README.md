# LeadFlow

An automated lead enrichment tool built with **Go**, **n8n**, **PostgreSQL**, and **Oxylabs**.

Give it a name and an email address—it checks PostgreSQL first, verifies DNS MX records, classifies consumer vs. B2B domains, scrapes the company site directly via HTTP + JSON-LD, and only falls back to Oxylabs AI Studio when needed.

## Architecture

```text
Browser (frontend/)
  │  POST /api/enrich
  ▼
Go API (backend/)
  │  Validation, rate limits (30/min, 1000/day), auth, PostgreSQL queries
  ▼
n8n Workflow (Lead Flow)
  ├─ 1. Syntax check
  ├─ 2. PostgreSQL lead cache (30d / 7d / 24h failure cooldown)
  ├─ 3. DNS MX & provider lookup (consumer vs. B2B)
  ├─ 4. PostgreSQL company cache
  ├─ 5. Direct HTTP + JSON-LD / Open Graph extraction (8s timeout)
  └─ 6. Oxylabs AI fallback (only if direct HTTP fails or is incomplete)
```

## Project Structure

- `backend/` — Go HTTP server (`net/http` + `pgx/v5`), middleware, rate limiting, CSV export, and unit tests.
- `frontend/` — Vanilla HTML/CSS/JS lookup UI and interactive documentation viewer (`docs.html`).
- `doc.md` — Full chronological development log, schema notes, and architecture decisions.

## Endpoints

| Method | Route | Access | Description |
|---|---|---|---|
| `POST` | `/api/enrich` | Public (rate-limited) | Validate and enrich a single lead |
| `GET` | `/api/health` | Public | Database connectivity check |
| `POST` | `/api/enrich/bulk` | Basic Auth (when set) | Enrich 1–10 leads |
| `GET` | `/api/leads` | Basic Auth (when set) | Search, filter, and paginate leads |
| `GET / DELETE` | `/api/leads/{id}` | Basic Auth (when set) | Inspect or delete a lead |
| `GET` | `/api/leads/export` | Basic Auth (when set) | Export filtered leads as CSV |
| `GET` | `/api/companies` | Basic Auth (when set) | Search and paginate companies |
| `GET` | `/api/stats` | Basic Auth (when set) | Lead and company counts |

## Local Setup

1. Copy the environment template and fill in your credentials:
   ```bash
   cp backend/.env.example backend/.env
   ```
2. Run the Go backend (also serves `frontend/` if `FRONTEND_DIR=../frontend` is set):
   ```bash
   cd backend
   go run .
   ```
3. Run tests:
   ```bash
   cd backend
   go test -v ./...
   ```

## Production / Hostinger Deployment

Set these in `backend/.env` when deploying behind Nginx/Caddy on a VPS:

```env
PORT=8080
BIND_ADDR=127.0.0.1
ALLOWED_HOSTS=your-domain.com
ALLOWED_ORIGINS=https://your-domain.com
FRONTEND_DIR=../frontend
APP_USERNAME=admin
APP_PASSWORD=use-at-least-16-characters-here
```

Point your reverse proxy (HTTPS) to `127.0.0.1:8080`. The Go server serves both the static frontend and `/api/*` from the same origin, keeping `/api/enrich` open for the demo while protecting `/api/leads*`, `/api/companies*`, `/api/stats`, and `/api/enrich/bulk` behind HTTP Basic Auth.
