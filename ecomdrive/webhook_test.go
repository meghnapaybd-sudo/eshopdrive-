package ecomdrive_test

import (
	"errors"
	"strconv"
	"testing"
	"time"

	"app/ecomdrive"
)

func TestVerifyWebhook(t *testing.T) {
	secret := "whsec-test"
	body := []byte(`{"event":"order.status_changed","eventId":"evt-1"}`)
	now := time.Now()
	ts := strconv.FormatInt(now.UnixMilli(), 10)
	sig := ecomdrive.SignWebhook(secret, ts, body)

	if err := ecomdrive.VerifyWebhook(secret, ts, sig, body, now, 5*time.Minute); err != nil {
		t.Fatalf("valid signature rejected: %v", err)
	}
	if err := ecomdrive.VerifyWebhook(secret, ts, sig, []byte(`{"event":"tampered"}`), now, 5*time.Minute); !errors.Is(err, ecomdrive.ErrBadSignature) {
		t.Fatalf("tampered body: %v", err)
	}
	if err := ecomdrive.VerifyWebhook("wrong", ts, sig, body, now, 5*time.Minute); !errors.Is(err, ecomdrive.ErrBadSignature) {
		t.Fatalf("wrong secret: %v", err)
	}
	old := strconv.FormatInt(now.Add(-time.Hour).UnixMilli(), 10)
	oldSig := ecomdrive.SignWebhook(secret, old, body)
	if err := ecomdrive.VerifyWebhook(secret, old, oldSig, body, now, 5*time.Minute); !errors.Is(err, ecomdrive.ErrStaleTimestamp) {
		t.Fatalf("stale timestamp: %v", err)
	}
	if err := ecomdrive.VerifyWebhook("", ts, sig, body, now, 5*time.Minute); !errors.Is(err, ecomdrive.ErrMissingSignature) {
		t.Fatalf("missing secret: %v", err)
	}
}
