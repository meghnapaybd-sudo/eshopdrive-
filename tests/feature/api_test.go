package feature_test

import (
	"testing"

	laravel "go.laravel.com"

	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.Login(tests.New(t))

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}
