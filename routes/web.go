package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Public: login only. Everything else requires the admin session.
	route.Get("/login", admin.Login)
	route.Post("/login", admin.DoLogin)

	adminRoutes := route.Middleware(admin.RequireAuth{})
	adminRoutes.Post("/logout", admin.Logout)
	adminRoutes.Get("/", admin.Dashboard)
	adminRoutes.Get("/settings", admin.Settings)
	adminRoutes.Post("/settings", admin.SaveSettings)
	adminRoutes.Post("/settings/password", admin.ChangePassword)
	adminRoutes.Get("/products", admin.Products)
	adminRoutes.Post("/products", admin.CreateProduct)
	adminRoutes.Post("/products/update", admin.UpdateProduct)
	adminRoutes.Post("/products/stock", admin.SyncStock)
	adminRoutes.Get("/orders/new", admin.NewOrder)
	adminRoutes.Post("/orders/web", admin.CreateWebOrder)
	adminRoutes.Post("/orders/incomplete", admin.CreateIncompleteOrder)
	adminRoutes.Post("/orders/direct", admin.CreateDirectOrder)
	adminRoutes.Get("/tracking", admin.Tracking)
	adminRoutes.Get("/customer", admin.Customer)
	adminRoutes.Get("/delivery", admin.Delivery)
	adminRoutes.Get("/changes", admin.Changes)
	adminRoutes.Get("/events", admin.Events)
	adminRoutes.Get("/otp", admin.OTP)
	adminRoutes.Post("/otp", admin.SendOTP)
	adminRoutes.Get("/autocall", admin.Autocall)
	adminRoutes.Post("/autocall", admin.VerifyAutocall)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
