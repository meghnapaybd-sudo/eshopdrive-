package tests

import (
	"net/url"
	"os"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	// Isolate settings/events files per test run.
	dir, err := os.MkdirTemp("", "eshopdrive-test-*")
	if err == nil {
		t.Setenv("ESHOPDRIVE_DATA_DIR", dir)
		t.Cleanup(func() { os.RemoveAll(dir) })
	}
	t.Setenv("ESHOPDRIVE_ADMIN_PASSWORD", AdminPassword)
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":           "testing",
			"APP_DEBUG":         "true",
			"CACHE_STORE":       "memory",
			"QUEUE_CONNECTION":  "sync",
			"SESSION_DRIVER":    "memory",
			"OTEL_SDK_DISABLED": "true",
		}),
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// AdminPassword is the test-only admin password (never used in production).
const AdminPassword = "test-admin-password-123"

// Login signs the test client in as admin.
func Login(client *laraveltest.Client) *laraveltest.Client {
	client.Post("/login", url.Values{
		"username": {"admin"}, "password": {AdminPassword},
	}).AssertRedirect("/")
	return client
}
