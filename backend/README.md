# Backend — Go API + Telegram bots

Go (chi + pgx) HTTP API for the Medicine Finder platform, plus the Telegram
bot integration for stock-verification notifications and subscription alerts.

## Run

```bash
cp ../.env.example ../.env      # fill in bot tokens (optional for local dev)
docker compose -f ../docker-compose.yml up -d db   # or DB_PORT=5433 if 5432 is taken
go mod tidy
DATABASE_URL="postgres://pharmacy:pharmacy@localhost:5432/pharmacy?sslmode=disable" \
ADMIN_EMAIL="admin@example.com" ADMIN_PASSWORD="secret" \
go run ./cmd/api
```

Migrations in `internal/db/migrations/` run automatically on boot. The first
admin is created from `ADMIN_EMAIL` / `ADMIN_PASSWORD` if no admin exists yet.

When no bot token is set, the Mini App auth endpoints accept **unsigned**
`initData` so you can develop in a plain browser. In production, set
`USER_BOT_TOKEN` and `PHARMACY_BOT_TOKEN` to enforce signature verification.

## Auth model

All sessions are JWTs (`Authorization: Bearer <token>`), with three roles:

| Role | How you get a token | Identified by |
|---|---|---|
| `user` | `POST /api/auth/telegram` with user-bot `initData` | Telegram id |
| `pharmacy` | `POST /api/pharmacy/auth/telegram` with pharmacy-bot `initData` | Telegram id |
| `admin` | `POST /api/admin/login` with email + password | admin id |

## Endpoints

### Public / user
- `POST /api/auth/telegram` → `{ token, user }`
- `GET  /api/medicines/search?q=` → `Medicine[]` (typeahead, Amharic + English)
- `GET  /api/search?q=&medicine_id=&lat=&lng=&radius=&sort=price|distance` → `SearchResult[]`
- `GET  /api/pharmacies/{id}` → `{ pharmacy, products, is_open }`
- `POST /api/products/{id}/report` *(user)* → opens/extends a verification round

### Pharmacy *(role: pharmacy)*
- `GET  /api/pharmacy/me`
- `POST /api/pharmacy` — register (opens trial), `PUT /api/pharmacy` — update
- `GET/POST /api/pharmacy/products`, `PUT /api/pharmacy/products/{id}`,
  `PATCH /api/pharmacy/products/{id}/active`, `DELETE /api/pharmacy/products/{id}`
- `GET  /api/pharmacy/subscription`, `GET /api/pharmacy/payments`
- `POST /api/pharmacy/payments/checkout`
- `POST /api/pharmacy/verify/{productID}` — respond `{ have: bool }`

### Admin *(role: admin)*
- `GET  /api/admin/overview`
- `GET  /api/admin/pharmacies?status=`, `GET /api/admin/pharmacies/{id}`
- `POST /api/admin/pharmacies/{id}/approve|reject|trial|flag`
- `GET  /api/admin/verifications`
- `GET  /api/admin/analytics/most-searched`, `/not-found`
- `GET  /api/admin/settings`, `PUT /api/admin/settings/{key}`
- `GET/POST /api/admin/medicines`

### Webhooks
- `POST /api/telegram/webhook/pharmacy` — pharmacy-bot inline-button callbacks
  (`verify:have:<id>` / `verify:out:<id>`)
- `POST /api/payments/webhook/{provider}` — Telebirr / Chapa success callback
  (verify the provider signature before trusting it in production)

## Background worker

`internal/worker` runs hourly:
1. **Subscription enforcement** — lists/unlists pharmacies by trial/payment
   state (with configurable grace period) and notifies owners who lapse.
2. **Stock-verification auto-hide** — hides products whose reports went
   unanswered past the deadline with enough distinct reporters.

## Layout

```
cmd/api            entrypoint (migrate, bootstrap admin, serve, worker)
internal/config    env config
internal/db        pool + embedded-SQL migration runner + migrations/
internal/telegram  initData validation + Bot API client
internal/auth      JWT issue/verify
internal/domain    models (JSON shapes)
internal/store     repositories (pgx + PostGIS)
internal/httpapi   router, middleware, handlers
internal/worker    periodic sweeps
```
