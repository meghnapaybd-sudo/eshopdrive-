# eshopdrive — agent guide

Laravel Go (go.laravel.com v0.4.0, Go 1.27+) standalone panel for the
EcomDrive External API. Read README.md + docs/HANDOFF.md first.

## Layout
- `ecomdrive/` — API client (all documented endpoints), in-process mock, webhook HMAC verify
- `handlers/admin/` — server-rendered admin UI (no Node build)
- `handlers/webhooks/` — webhook receivers (Bare routes, signature = auth)
- `services/` — settings + webhook-event JSON store (storage/app, 0600)
- `routes/` — web.go (UI), api.go (/api/version), webhooks.go (Bare)
- `bootstrap/app.go` — app options (no DB, no Inertia)
- Auth: single admin (`admin`), bcrypt hash in `storage/app/auth.json` (0600, gitignored, NEVER commit), first boot from `ESHOPDRIVE_ADMIN_PASSWORD`; `handlers/admin/auth.go` + `services/auth.go`; webhooks stay public (HMAC), `/api/version` public
- `tests/feature/` — HTTP feature tests; `ecomdrive/*_test.go` — client tests

## Commands
- Run: `cp .env.example .env && go run . key:generate && go run . serve`
- Test: `go test ./...` · Vet: `go vet ./...` · Format: `gofmt -w .`

## Hard rules
- NEVER commit secrets: .env, storage/app/settings.json, events.json,
  API keys, webhook secrets, customer data. Secret-scan before any push.
- Default mode stays mock. No real API calls/orders/SMS in tests or demos.
  Real mode only via Settings with the owner's own key + businessId.
- API key is server-side only; UI shows it masked, never in full.
- Webhook handlers verify HMAC over the raw body before parsing, enforce the
  replay window, dedupe on X-EcomDrive-Event-Id, ack 200 fast.
- EcomDrive error envelopes have two shapes (flat and nested object) —
  client normalises both into ecomdrive.APIError; keep it that way.
- Update docs (README/INSTALL/ARCHITECTURE/HANDOFF/DEPLOY/CHANGELOG) in the
  same change as the code. GitHub updates are batched: finish + test first,
  one final push after the owner's single allow. No intermediate pushes.
- Framework APIs: check the installed go.laravel.com docs in the module cache
  (`$(go env GOMODCACHE)/go.laravel.com@v0.4.0/docs`) — don't guess from PHP Laravel.
