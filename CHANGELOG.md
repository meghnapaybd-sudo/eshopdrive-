# Changelog

## 2026-12-20 — admin login
- Whole UI behind admin login (username `admin`, bcrypt hash only in
  `storage/app/auth.json` 0600 gitignored, first-boot creation from
  `ESHOPDRIVE_ADMIN_PASSWORD`), login/logout pages, session regenerate on
  login / invalidate on logout, 5-failure 15-minute lockout, change
  password in Settings. Webhooks stay public (HMAC auth); `/api/version`
  public. 16 tests passing (6 new auth tests). Deployed live same day.

## 2026-12-20 — deployed (demo mode)
- Live at https://eshopdrive.softcents.com on the cp server (separate app
  `/www/go/eshopdrive`, systemd unit `eshopdrive`, 127.0.0.1:8001, aaPanel
  nginx vhost reverse proxy, Let's Encrypt via acme.sh, HTTP→HTTPS 301).
- Demo/mock mode only: no settings.json/API key, no real API calls/orders/SMS.
  cp.softcents.com untouched and verified 200 throughout. See docs/DEPLOY.md.

## 2026-12-19 — v0.1.0 (initial)
- Scaffolded with Laravel Go starter (go.laravel.com v0.4.0), app name eshopdrive.
- EcomDrive External API client covering all documented endpoints: products
  CRUD/bulk/stock sync, web/incomplete/direct orders (idempotency keys),
  delivery methods, order sources, tracking, journey lookup, customer history,
  order change feed, KPI revenue/summary, SiteDrive OTP SMS, WooCommerce
  auto-call verify, courier locations (Pathao/RedX/Carrybee/Paperfly).
  Both error-envelope shapes normalised; 429/503 retry with Retry-After.
- In-process mock EcomDrive API (demo data) — default mode, no network.
- Server-rendered mobile-responsive admin UI: dashboard KPI, products,
  order forms, tracking/journey, customer, delivery locations, change feed,
  webhook events, OTP, auto-call, settings (secrets masked, 0600 store).
- Webhook receivers: order status + auto-call, HMAC-SHA256 verify over raw
  body, 5-minute replay window, dedupe by event id, JSON event store.
- 10 tests passing (client vs mock, webhook verify, feature pages/dedupe).
- Agent-ready docs: README, AGENTS, INSTALL, ARCHITECTURE, HANDOFF, DEPLOY.
