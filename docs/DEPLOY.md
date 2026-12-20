# Deploy — eshopdrive

Single Go binary; put it behind Nginx/aaPanel reverse proxy with HTTPS
(webhooks require a public HTTPS URL).

## Live deployment (2026-12-20, demo mode)
- URL: https://eshopdrive.softcents.com (HTTP 301 → HTTPS), demo/mock mode —
  no `settings.json`, no real API key, no real API calls/orders/SMS.
- Host: Sophia's cp server (same box as cp.softcents.com, which is untouched:
  cp app on 127.0.0.1:8000, unit `cp-go`).
- App: `/www/go/eshopdrive`, binary `eshopdrive` built on-server (Go 1.27.5),
  production `.env` (0600, APP_KEY generated on server), user `www`.
- systemd: unit `eshopdrive` (enabled, Restart=always),
  `serve --host 127.0.0.1 --port 8001`. Note: app returns 400 for unknown
  Host headers — always proxy with the real Host.
- Web: aaPanel nginx vhost
  `/www/server/panel/vhost/nginx/eshopdrive.softcents.com.conf`
  (80 → 301 HTTPS + ACME challenge root `/www/wwwroot/eshopdrive.softcents.com`;
  443 reverse-proxy → 127.0.0.1:8001). Reload with
  `/www/server/nginx/sbin/nginx -t -c /www/server/nginx/conf/nginx.conf`
  then `... -s reload -c /www/server/nginx/conf/nginx.conf`
  (plain `nginx -s reload` targets the wrong pid file).
  Pre-deploy vhost backup: `/www/go/backups/nginx-vhost-20261220171653.tar.gz`.
- TLS: Let's Encrypt via acme.sh (webroot), installed to
  `/www/server/panel/vhost/cert/eshopdrive.softcents.com/{fullchain,privkey}.pem`
  with nginx reloadcmd; acme.sh cron handles renewal.
- Verified 2026-12-20: HTTPS 200 + DEMO/MOCK badge, all UI pages 200,
  demo tracking INV-DEMO-001/01712345678 (SteadFast, Shipped),
  `systemctl restart eshopdrive` → 200 again, cp.softcents.com 200 throughout.
- Admin login added 2026-12-20: whole UI behind login (username `admin`,
  bcrypt hash in `storage/app/auth.json` 0600 on server, generated password
  given to owner in chat only), session cookie HttpOnly/Secure/SameSite=Lax
  (`SESSION_SECURE_COOKIE=true`, `SESSION_LIFETIME=720` in server `.env`),
  5-failure/15-minute lockout, CSRF via framework web group. `/webhooks/*`
  stay public (HMAC auth); `/api/version` public.
- Go live: enter API key + businessId in Settings, register webhook URLs
  `https://eshopdrive.softcents.com/webhooks/ecomdrive` (+ `/webhooks/autocall`)
  in EcomDrive.

## Build & run
```bash
go build -o eshopdrive .
cp .env.example .env   # set APP_ENV=production, APP_DEBUG=false, APP_URL=https://your-domain
go run . key:generate  # once; keep APP_KEY secret
./eshopdrive serve --port=8000
```

## systemd (example)
```ini
[Unit]
Description=eshopdrive
After=network.target
[Service]
WorkingDirectory=/www/go/eshopdrive
ExecStart=/www/go/eshopdrive/eshopdrive serve --port=8000
Restart=always
User=www
[Install]
WantedBy=multi-user.target
```
On Sophia's servers Go 1.27.5 + Node 26 + Laravel CLI 0.5.5 already exist
(cp/sms/vsms) — build there or upload the binary. Manage via aaPanel:
create site → reverse proxy to 127.0.0.1:8000 → Let's Encrypt SSL.

## Checklist
- [ ] `.env` production values, APP_KEY set, file not in git
- [ ] `storage/app/` writable by the service user, settings.json stays 0600
- [ ] HTTPS on; register webhook URLs in EcomDrive (see INSTALL)
- [ ] Settings: real API key + businessId + webhook secrets entered
- [ ] Dashboard badge shows REAL API; test tracking with a real invoice
- [ ] Back up `storage/app/settings.json` + `events.json` + `auth.json` with the server backup
