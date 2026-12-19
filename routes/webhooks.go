package routes

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/handlers/webhooks"
)

// Webhooks are Bare routes: no session, no CSRF — EcomDrive's HMAC signature
// is the authentication (verified in the handler).
func Webhooks(route *routing.Router, cfg *config.Config) {
	route.Post("/webhooks/ecomdrive", webhooks.OrderStatus)
	route.Post("/webhooks/autocall", webhooks.Autocall)
}
