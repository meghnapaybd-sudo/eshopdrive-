// Package webhooks receives EcomDrive callbacks. Signatures are verified
// over the raw body before JSON parsing; deliveries are at-least-once, so
// events are deduped on X-EcomDrive-Event-Id and acked fast with 200.
package webhooks

import (
	"encoding/json"
	"io"
	"time"

	"go.laravel.com/web"

	"app/ecomdrive"
	"app/services"
)

const replayWindow = 5 * time.Minute

func receive(r *web.Request, source, secret string) *web.Response {
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": "read body"}).WithStatus(400)
	}
	if secret == "" {
		return web.JSON(map[string]any{"ok": false, "error": "webhook secret not configured in Settings"}).WithStatus(503)
	}
	err = ecomdrive.VerifyWebhook(secret,
		r.Header.Get(ecomdrive.HeaderTimestamp),
		r.Header.Get(ecomdrive.HeaderSignature),
		raw, time.Now(), replayWindow)
	if err != nil {
		return web.JSON(map[string]any{"ok": false, "error": err.Error()}).WithStatus(401)
	}
	var payload struct {
		Event   string `json:"event"`
		EventID string `json:"eventId"`
	}
	_ = json.Unmarshal(raw, &payload)
	eventType := r.Header.Get(ecomdrive.HeaderEvent)
	if eventType == "" {
		eventType = payload.Event
	}
	eventID := r.Header.Get(ecomdrive.HeaderEventID)
	if eventID == "" {
		eventID = payload.EventID
	}
	stored := services.From(r.Context()).AddEvent(services.Event{
		ID: eventID, Type: eventType, Source: source,
		ReceivedAt: time.Now(), Payload: json.RawMessage(raw),
	})
	return web.JSON(map[string]any{"ok": true, "stored": stored, "duplicate": !stored})
}

// OrderStatus handles order.created / order.status_changed / order.updated.
func OrderStatus(r *web.Request) *web.Response {
	return receive(r, "order-status", services.From(r.Context()).Settings().WebhookSecret)
}

// Autocall handles autocall.verification.completed results.
func Autocall(r *web.Request) *web.Response {
	return receive(r, "autocall", services.From(r.Context()).Settings().AutocallSecret)
}
