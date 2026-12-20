# Install — eshopdrive

## Requirements
- Go **1.27+** (`go version`)
- Node is **not** required to run (server-rendered UI, no frontend build).
  The Laravel Go starter's Inertia/React files were removed on purpose.
- No database. Settings + webhook events are JSON files in `storage/app/`.

## Local run (verified 2026-12-19, Go 1.27.5)
```bash
git clone https://github.com/meghnapaybd-sudo/eshopdrive-.git
cd eshopdrive-
cp .env.example .env      # set ESHOPDRIVE_ADMIN_PASSWORD for first boot
go run . key:generate     # sets APP_KEY in .env (keep secret, never commit)
go run . serve            # http://127.0.0.1:8000  (health: /up)
```
Custom port: `go run . serve --port=8080`.
Production binary: `go build -o eshopdrive . && ./eshopdrive serve --port=8000`.

Login: username `admin`, password from `ESHOPDRIVE_ADMIN_PASSWORD` (first
boot stores only its bcrypt hash in `storage/app/auth.json`, 0600; remove the
env value after). 5 failed logins lock the IP+username for 15 minutes.
Change password in Settings. All UI routes require login; `/webhooks/*`
stay public with HMAC auth; `/api/version` is public (app name + framework
version only).

First open = **mock/demo mode** (badge "MOCK / DEMO"): demo products, KPI,
demo order `INV-DEMO-001` / phone `01712345678` for tracking. Nothing real
is called, ordered, or sent.

## Switch to real EcomDrive API
1. EcomDrive portal → Settings > App Integration > External API:
   enable External API, copy **API key** and **Business ID**
   (key is shown once; regenerate if lost — old key stops working).
2. eshopdrive → Settings: Mode = Real, paste API key + Business ID, Save.
   Stored in `storage/app/settings.json` (0600), shown masked afterwards.
   Blank secret field on later saves = keep existing value.
3. Optional env: `ESHOPDRIVE_DATA_DIR=/path` moves settings/events storage.

## Webhooks
In EcomDrive → Settings > App Integration > Order Webhooks, add endpoint
`https://<your-domain>/webhooks/ecomdrive`, choose events
(order.created / order.status_changed / order.updated), copy its secret into
eshopdrive Settings → Order Webhook Secret. Same for auto-call:
`https://<your-domain>/webhooks/autocall` + Auto Call Webhook Secret.
Received events appear under **Webhook Events** in the UI.

## Tests
```bash
go test ./...   # 16 tests: client vs mock, webhook HMAC, auth, feature pages
go vet ./...
```
