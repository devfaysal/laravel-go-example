package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/districts"
	"app/handlers/locations"
	"app/handlers/unions"
	"app/handlers/upazilas"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show)
	route.Get("/locations", locations.Index).Name("locations.index")
	route.Get("/locations/divisions/{division}/districts", districts.Index)
	route.Get("/locations/districts/{district}/upazilas", upazilas.Index)
	route.Get("/locations/upazilas/{upazila}/unions", unions.Index)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
