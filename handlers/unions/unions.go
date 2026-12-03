package unions

import (
	"app/handlers/locations"
	"github.com/devfaysal/laravel-bangladesh-geocode-go/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	upazila, err := model.FromRoute[models.Upazila](r, "upazila")
	if err != nil {
		return web.Fail(err)
	}
	return locations.List(r, db.Table("unions").WhereEq("upazila_id", upazila.ID))
}
