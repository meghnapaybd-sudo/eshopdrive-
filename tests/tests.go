package tests

import (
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
