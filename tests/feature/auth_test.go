package feature_test

import (
	"net/url"
	"testing"

	"app/tests"
)

func TestUnauthenticatedRedirectsToLogin(t *testing.T) {
	client := tests.New(t)
	for _, path := range []string{"/", "/products", "/settings", "/events"} {
		client.Get(path).AssertRedirect("/login")
	}
	client.Get("/login").AssertOK().AssertSee("Admin login")
}

func TestLoginSuccessAndFailure(t *testing.T) {
	client := tests.New(t)
	// Wrong password stays on the login page with an error.
	client.Post("/login", url.Values{
		"username": {"admin"}, "password": {"wrong-password"},
	}).AssertOK().AssertSee("invalid username or password")
	client.Get("/").AssertRedirect("/login")
	// Correct password signs in.
	tests.Login(client)
	client.Get("/").AssertOK().AssertSee("MOCK / DEMO")
}

func TestLogout(t *testing.T) {
	client := tests.Login(tests.New(t))
	client.Get("/").AssertOK()
	client.Post("/logout", url.Values{}).AssertRedirect("/login")
	client.Get("/").AssertRedirect("/login")
}

func TestLoginLockout(t *testing.T) {
	client := tests.New(t)
	for i := 0; i < 5; i++ {
		client.Post("/login", url.Values{
			"username": {"admin"}, "password": {"wrong-password"},
		})
	}
	// Even the correct password is refused while locked out.
	client.Post("/login", url.Values{
		"username": {"admin"}, "password": {tests.AdminPassword},
	}).AssertOK().AssertSee("too many failed attempts")
}

func TestChangePassword(t *testing.T) {
	client := tests.Login(tests.New(t))
	client.Post("/settings/password", url.Values{
		"current_password": {tests.AdminPassword},
		"new_password":     {"new-strong-password-456"},
		"confirm_password": {"new-strong-password-456"},
	}).AssertRedirect("/settings?saved=1")
	client.Post("/logout", url.Values{}).AssertRedirect("/login")
	client.Post("/login", url.Values{
		"username": {"admin"}, "password": {"new-strong-password-456"},
	}).AssertRedirect("/")
}

func TestWebhookStaysPublicWithoutLogin(t *testing.T) {
	client := tests.New(t)
	// No login: reaches the webhook handler (503 = secret not configured in
	// this test), not a redirect to /login. HMAC is its authentication.
	client.PostBody("/webhooks/ecomdrive", "application/json",
		[]byte(`{"event":"order.created"}`)).AssertStatus(503)
}
