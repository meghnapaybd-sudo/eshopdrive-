# eshopdrive

Standalone **Laravel Go** (github.com/laravel/go) integration panel for the
**EcomDrive External API** (portal.ecomdrivebd.com) — products, stock, orders,
tracking, KPI, OTP SMS, courier locations, and order-status / auto-call
webhooks, with a small mobile-responsive admin UI.

**Default mode is mock/demo**: an in-process fake EcomDrive API with demo data,
so the whole app works with no API key and makes **no real API calls, orders,
or SMS**. Real mode starts only when you enter your own API key + businessId
in Settings.

## Quick start

Requires Go 1.27+ (Node is *not* needed to run — the UI is server-rendered).

```bash
cp .env.example .env   # set ESHOPDRIVE_ADMIN_PASSWORD (first boot creates admin)
go run . key:generate
go run . serve            # http://127.0.0.1:8000
```

The panel is behind an **admin login** (username `admin`): on first boot the
account is created from `ESHOPDRIVE_ADMIN_PASSWORD` in `.env` and only a
bcrypt hash is stored (`storage/app/auth.json`, 0600, gitignored) — remove
the env value afterwards. Change the password anytime in Settings. Webhook
receivers stay public (HMAC signature is their auth).

Open http://127.0.0.1:8000 — dashboard, products, new order, tracking,
customer history, delivery locations, change feed, webhook events, OTP,
auto-call, settings. Demo order for tracking: `INV-DEMO-001` / `01712345678`.

## Go real

1. In EcomDrive: Settings > App Integration > External API — copy your
   **API key** (`ecd_…`) and **Business ID**.
2. In eshopdrive Settings: paste them, set Mode = Real, save.
   Secrets are stored server-side only (`storage/app/settings.json`, 0600)
   and shown masked afterwards.
3. Webhooks: in EcomDrive register
   `https://<your-domain>/webhooks/ecomdrive` (order status) and
   `https://<your-domain>/webhooks/autocall` (auto-call results), and put the
   same secrets in eshopdrive Settings.

## Tests

```bash
go test ./...     # client vs mock, webhook verify/dedupe, feature pages
go vet ./...
```

## Docs

- [docs/INSTALL.md](docs/INSTALL.md) — install & run, local and server
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) — layout, client, mock, webhooks
- [docs/DEPLOY.md](docs/DEPLOY.md) — production deploy (aaPanel/systemd/Nginx)
- [docs/HANDOFF.md](docs/HANDOFF.md) — status, what's left, doc gaps
- [AGENTS.md](AGENTS.md) — rules for AI agents working on this repo
- [CHANGELOG.md](CHANGELOG.md)

Repo: https://github.com/meghnapaybd-sudo/eshopdrive- (public by owner's
choice — secrets/.env/customer data are never committed; see .gitignore).
