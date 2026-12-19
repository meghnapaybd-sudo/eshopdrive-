package ecomdrive

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"strings"
	"time"
)

// Webhook headers (Order Status Webhook + WooCommerce Auto Call result).
const (
	HeaderEvent     = "X-EcomDrive-Event"
	HeaderEventID   = "X-EcomDrive-Event-Id"
	HeaderTimestamp = "X-EcomDrive-Timestamp" // Unix milliseconds
	HeaderSignature = "X-EcomDrive-Signature" // hex HMAC-SHA256 of "<timestamp>.<rawBody>"
)

// SignWebhook computes the signature EcomDrive sends; used by tests and the
// mock "send test event" button.
func SignWebhook(secret, timestamp string, rawBody []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(rawBody)
	return hex.EncodeToString(mac.Sum(nil))
}

var (
	ErrMissingSignature = errors.New("missing webhook signature/timestamp")
	ErrBadSignature     = errors.New("webhook signature mismatch")
	ErrStaleTimestamp   = errors.New("webhook timestamp outside replay window")
)

// VerifyWebhook checks the HMAC over the raw body (verify before JSON parsing)
// and enforces a replay window on the timestamp. maxAge <= 0 disables the
// window check. Comparison is constant-time.
func VerifyWebhook(secret, timestamp, signature string, rawBody []byte, now time.Time, maxAge time.Duration) error {
	if secret == "" || timestamp == "" || signature == "" {
		return ErrMissingSignature
	}
	if maxAge > 0 {
		ms, err := strconv.ParseInt(strings.TrimSpace(timestamp), 10, 64)
		if err != nil {
			return ErrStaleTimestamp
		}
		ts := time.UnixMilli(ms)
		if now.Sub(ts) > maxAge || ts.Sub(now) > maxAge {
			return ErrStaleTimestamp
		}
	}
	expected := SignWebhook(secret, timestamp, rawBody)
	if !hmac.Equal([]byte(strings.ToLower(signature)), []byte(expected)) {
		return ErrBadSignature
	}
	return nil
}
