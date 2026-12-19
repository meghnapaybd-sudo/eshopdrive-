# Deploy — eshopdrive

Single Go binary; put it behind Nginx/aaPanel reverse proxy with HTTPS
(webhooks require a public HTTPS URL).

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
- [ ] Back up `storage/app/settings.json` + `events.json` with the server backup
