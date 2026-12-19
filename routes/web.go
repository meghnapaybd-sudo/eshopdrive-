package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", admin.Dashboard)
	route.Get("/settings", admin.Settings)
	route.Post("/settings", admin.SaveSettings)
	route.Get("/products", admin.Products)
	route.Post("/products", admin.CreateProduct)
	route.Post("/products/update", admin.UpdateProduct)
	route.Post("/products/stock", admin.SyncStock)
	route.Get("/orders/new", admin.NewOrder)
	route.Post("/orders/web", admin.CreateWebOrder)
	route.Post("/orders/incomplete", admin.CreateIncompleteOrder)
	route.Post("/orders/direct", admin.CreateDirectOrder)
	route.Get("/tracking", admin.Tracking)
	route.Get("/customer", admin.Customer)
	route.Get("/delivery", admin.Delivery)
	route.Get("/changes", admin.Changes)
	route.Get("/events", admin.Events)
	route.Get("/otp", admin.OTP)
	route.Post("/otp", admin.SendOTP)
	route.Get("/autocall", admin.Autocall)
	route.Post("/autocall", admin.VerifyAutocall)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
