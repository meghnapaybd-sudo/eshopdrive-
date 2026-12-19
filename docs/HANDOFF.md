# Handoff — eshopdrive

## Status (2026-12-19)
v0.1.0 complete and tested locally. NOT pushed to GitHub yet — final batched
push to https://github.com/meghnapaybd-sudo/eshopdrive- after owner's one
allow (standing rule). Repo is public by owner's explicit choice; secrets,
.env and customer data are excluded via .gitignore + secret scan.

Built with Laravel Go starter (go.laravel.com v0.4.0) — same stack as
cp/sms/vsms. Verified locally with Go 1.27.5 (installed in workspace tools):
build, vet, 10/10 tests, app served, all 11 UI pages 200, mock flows end to
end (create product, direct order INV-MOCK-001, tracking, locations),
webhook good/dup/bad-signature behaviour, settings secret masked + 0600.

## What's left for Sophia
1. Allow the one final GitHub push.
2. Decide where it runs (local / a server + domain) — see DEPLOY.md.
3. Enter her own EcomDrive API key + businessId in Settings (real mode).
4. Register webhook endpoints + secrets in EcomDrive (see INSTALL.md).
5. First real-mode check: dashboard KPI + one tracking lookup (read-only)
   before creating any real order/SMS.

## Doc gaps hit (EcomDrive API docs)
- Rate limits conflict: 60/min + 1500/hr headline vs KPI 30/min + 250/hr.
- Error envelope inconsistent (flat vs nested object) — client handles both.
- No sandbox/test mode — mock mode is the substitute.
- WooCommerce Register Site / Read Status: paths only, undocumented.
- bahokData schema missing; several GET response schemas unspecified
  (client returns raw JSON for those).
- Change-feed example uses v2.ecomdrivebd.com vs portal base URL unexplained
  (base URL configurable in Settings).
- orderId / employeeEmail appear in prose but not schemas — not sent.

## Next ideas (not built)
Admin login/password for the panel before public deploy; order list page via
change feed sync into local store; product image upload; multi-business
(API Sites ecds_ keys); Bangla UI labels.
