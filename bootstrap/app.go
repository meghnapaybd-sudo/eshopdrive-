package bootstrap

import (
	laravel "go.laravel.com"

	"app/commands"
	"app/resources"
	"app/routes"
	"app/services"
)

// eshopdrive is a standalone EcomDrive integration panel. It needs no
// database: settings + webhook events + admin auth hash live in storage/app JSON files, and
// the admin UI is server-rendered (no Node build step to run it).
func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			API:    routes.API,
			Bare:   routes.Webhooks,
			Health: "/up",
		},
		Views:    resources.Views,
		Commands: commands.All,
		Schedule: commands.Schedule,
		Services: laravel.BuildServices(services.New),
	}
}
