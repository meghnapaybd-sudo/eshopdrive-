package admin

import (
	"html"
	"net"
	"strings"

	"go.laravel.com/web"
)

// RequireAuth protects every UI route: unauthenticated visitors are sent to
// /login. Webhook receivers are Bare routes and stay public (HMAC = auth).
type RequireAuth struct{}

func (RequireAuth) Handle(r *web.Request, next web.Next) *web.Response {
	if r.HasSession() {
		if user, ok := r.Session().Value[string]("admin_user"); ok && user != "" {
			return next(r)
		}
	}
	return web.Redirect("/login")
}

func loginPage(errMsg string) string {
	err := ""
	if errMsg != "" {
		err = `<div class="err">` + html.EscapeString(errMsg) + `</div>`
	}
	return `<!DOCTYPE html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Login · eshopdrive</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,Segoe UI,Roboto,sans-serif;background:#f4f6f8;color:#17202a;display:flex;min-height:100vh;align-items:center;justify-content:center;padding:16px}
.card{background:#fff;border:1px solid #dfe6ea;border-radius:12px;padding:28px 24px;width:100%;max-width:380px}
.brand{font-weight:700;font-size:24px;color:#0f3d2e;margin-bottom:4px}
.muted{color:#5d6d7e;font-size:13px;margin-bottom:14px}
label{display:block;font-size:13px;font-weight:600;margin:12px 0 4px}
input{width:100%;padding:10px;border:1px solid #b8c4cc;border-radius:7px;font-size:16px}
button{width:100%;background:#0f7a4d;color:#fff;border:0;padding:12px;border-radius:7px;font-size:16px;font-weight:600;cursor:pointer;margin-top:18px}
button:hover{background:#0b5f3c}
.err{background:#fdedec;border:1px solid #f5b7b1;color:#922b21;padding:12px;border-radius:8px;margin-bottom:8px;font-size:14px}
</style></head><body>
<div class="card"><div class="brand">eshopdrive</div>
<div class="muted">Admin login</div>` + err + `
<form method="POST" action="/login">%CSRF%
<label>Username</label><input name="username" autocomplete="username" required autofocus>
<label>Password</label><input name="password" type="password" autocomplete="current-password" required>
<button type="submit">Login</button></form></div>
</body></html>`
}

func Login(r *web.Request) *web.Response {
	if r.HasSession() {
		if user, ok := r.Session().Value[string]("admin_user"); ok && user != "" {
			return web.Redirect("/")
		}
	}
	return web.HTML(strings.Replace(loginPage(""), "%CSRF%", csrf(r), 1))
}

type loginForm struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func clientIP(r *web.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return strings.TrimSpace(strings.Split(xff, ",")[0])
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func DoLogin(r *web.Request) *web.Response {
	form, err := r.Bind[loginForm]()
	if err != nil {
		return web.Fail(err)
	}
	username := strings.TrimSpace(form.Username)
	if err := svc(r).CheckLogin(clientIP(r)+"|"+username, username, form.Password); err != nil {
		return web.HTML(strings.Replace(loginPage(err.Error()), "%CSRF%", csrf(r), 1))
	}
	r.Session().Regenerate()
	r.Session().Put("admin_user", username)
	return web.Redirect("/")
}

func Logout(r *web.Request) *web.Response {
	if r.HasSession() {
		r.Session().Invalidate()
	}
	return web.Redirect("/login")
}

type passwordForm struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
	ConfirmPassword string `json:"confirm_password"`
}

func ChangePassword(r *web.Request) *web.Response {
	form, err := r.Bind[passwordForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.NewPassword != form.ConfirmPassword {
		return layout(r, "Settings", `<h1>Settings</h1>`+errBox(errMismatch)+`<p><a href="/settings">← Back to settings</a></p>`)
	}
	if err := svc(r).ChangePassword(form.CurrentPassword, form.NewPassword); err != nil {
		return layout(r, "Settings", `<h1>Settings</h1>`+errBox(err)+`<p><a href="/settings">← Back to settings</a></p>`)
	}
	r.Session().Regenerate()
	return web.Redirect("/settings?saved=1")
}

var errMismatch = &simpleError{"new password and confirmation do not match"}

type simpleError struct{ s string }

func (e *simpleError) Error() string { return e.s }
