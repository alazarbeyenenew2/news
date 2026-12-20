# Medicine Finder

Find which nearby pharmacy has a specific medicine in stock, see its price, and get directions — built for Ethiopia, delivered as **Telegram Mini Apps**.

See [plan.md](plan.md) for the product plan.

## Architecture

| Part | Tech | Delivery |
|---|---|---|
| Backend API + bot | Go (chi, pgx) | HTTP API + Telegram bot |
| Database | PostgreSQL + PostGIS | — |
| User app | Next.js | Telegram Mini App (user bot) |
| Pharmacy app | Next.js | Telegram Mini App (pharmacy bot) |
| Admin panel | Next.js | Web app (browser) |
| Maps / tiles | OpenStreetMap + MapLibre | — |
| Routing | OSRM (self-host) or public demo | — |
| Payments | Telebirr / Chapa (Phase 2) | — |

```
pharmacy/
├── backend/            Go API + Telegram bot
├── apps/
│   ├── user-app/       Next.js Mini App (users)
│   ├── pharmacy-app/   Next.js Mini App (pharmacies)
│   └── admin/          Next.js web admin
├── packages/shared/    Shared TS types + Telegram SDK wrapper
└── docker-compose.yml  Postgres+PostGIS (+ backend)
```

## Quick start

1. Copy env: `cp .env.example .env` and fill in your bot tokens.
2. Start Postgres + PostGIS: `docker compose up -d db`
3. Backend:
   ```bash
   cd backend
   go mod tidy
   go run ./cmd/api          # runs migrations on boot, serves :8080
   ```
4. Frontends (from repo root, needs pnpm):
   ```bash
   pnpm install
   pnpm --filter user-app dev       # :3001
   pnpm --filter pharmacy-app dev   # :3002
   pnpm --filter admin dev          # :3000
   ```

## Telegram setup

Create **two** bots with @BotFather (one for users, one for pharmacies). For each,
set the Mini App URL (`/setmenubutton` or via Web App button) to the deployed
frontend URL. Put both tokens in `.env`. During local dev, expose the frontends
with a tunnel (e.g. `cloudflared` / `ngrok`) so Telegram can load them over HTTPS.

See [backend/README.md](backend/README.md) for API details.
