package feature_test

import (
	"net/url"
	"strconv"
	"testing"
	"time"

	"app/ecomdrive"
	"app/tests"
)

func TestDashboardAndPagesRenderInMockMode(t *testing.T) {
	client := tests.Login(tests.New(t))
	for _, path := range []string{"/", "/products", "/orders/new", "/tracking",
		"/customer", "/delivery", "/changes", "/events", "/otp", "/autocall", "/settings"} {
		client.Get(path).AssertOK()
	}
	client.Get("/").AssertSee("MOCK / DEMO")
	client.Get("/products").AssertSee("SHIRT-001")
	client.Get("/tracking?invoice=INV-DEMO-001&mobile=01712345678").AssertSee("SteadFast")
}

func TestWebhookReceiverVerifiesAndDedupes(t *testing.T) {
	client := tests.Login(tests.New(t))
	// Configure a webhook secret through settings.
	client.Post("/settings", url.Values{
		"mode": {"mock"}, "webhook_secret": {"whsec-feature"},
	}).AssertRedirect("/settings?saved=1")

	body := `{"event":"order.created","eventId":"evt-feature-1","order":{"ecomInvoiceNumber":"INV-1"}}`
	ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
	sig := ecomdrive.SignWebhook("whsec-feature", ts, []byte(body))
	signed := client.
		WithHeader("X-EcomDrive-Event", "order.created").
		WithHeader("X-EcomDrive-Event-Id", "evt-feature-1").
		WithHeader("X-EcomDrive-Timestamp", ts).
		WithHeader("X-EcomDrive-Signature", sig)
	signed.PostBody("/webhooks/ecomdrive", "application/json", []byte(body)).
		AssertOK().AssertJSON(map[string]any{"ok": true, "stored": true})
	// Duplicate delivery is acked but not stored twice.
	signed.PostBody("/webhooks/ecomdrive", "application/json", []byte(body)).
		AssertOK().AssertJSON(map[string]any{"ok": true, "duplicate": true})
	// Bad signature is rejected.
	client.WithHeader("X-EcomDrive-Timestamp", ts).
		WithHeader("X-EcomDrive-Signature", "00").
		PostBody("/webhooks/ecomdrive", "application/json", []byte(body)).AssertStatus(401)

	client.Get("/events").AssertSee("order.created")
}
