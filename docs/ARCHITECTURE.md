# Architecture — eshopdrive

Laravel Go app (go.laravel.com v0.4.0). No DB, no Inertia. Single-admin session auth (bcrypt hash in `storage/app/auth.json`, login lockout) protects all UI routes; webhooks are public with HMAC auth:
server-rendered HTML keeps it one static Go binary, fast and simple.

## Packages
- `main.go` → `bootstrap.Options()`: routes (Web/API/Bare), views, services.
- `ecomdrive/client.go` — HTTP client: `X-API-Key` header + `businessId`
  query on every call, envelope parsing, both error shapes → `APIError`,
  429/503 retry honouring `Retry-After` (max 3), `X-Idempotency-Key` support.
- `ecomdrive/endpoints.go` — every documented endpoint, typed where the docs
  specify a schema, `json.RawMessage` where they don't (locations, journey,
  change feed, customer history).
- `ecomdrive/mock.go` — in-process fake EcomDrive API (all endpoints, demo
  seed data, idempotency replay, both error shapes, `FailNext` for retry
  tests). Wired as an `http.RoundTripper`, so mock mode uses the exact same
  client code path as real mode, with zero network.
- `ecomdrive/webhook.go` — HMAC-SHA256 verify of `<timestamp>.<rawBody>`,
  constant-time compare, replay window.
- `services/` — settings + events JSON store (`storage/app`, 0600, atomic
  rename for settings). `Client()` returns mock or real client by mode.
- `handlers/admin/` — UI pages/forms (CSRF via session token, responsive CSS).
- `handlers/webhooks/` — Bare-route receivers: verify → dedupe → store → 200.
- `routes/` — web (UI), api (`/api/version`), webhooks (Bare, no session/CSRF).

## Data flow
Browser → admin handler → services.Client() → (mock transport | real HTTPS)
→ EcomDrive. API key never reaches the browser; settings page masks it.
EcomDrive → POST /webhooks/* → HMAC verify → dedupe by event id →
events.json (last 500) → Webhook Events page.

## Known EcomDrive doc gaps (handled, see HANDOFF)
Rate-limit conflict (60/min headline vs KPI 30/min) — client retries on 429
either way. Error envelope varies — normalised. No sandbox — mock fills in.
Woo Register Site / Read Status undocumented — only Verify implemented.
bahokData schema missing — field exists in client, UI doesn't send it.
One change-feed example uses v2.ecomdrivebd.com — base URL is configurable
in Settings if that host turns out to be required.
