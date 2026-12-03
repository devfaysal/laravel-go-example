package districts

import (
	"app/handlers/locations"
	"github.com/devfaysal/laravel-bangladesh-geocode-go/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	division, err := model.FromRoute[models.Division](r, "division")
	if err != nil {
		return web.Fail(err)
	}
	return locations.List(r, db.Table("districts").WhereEq("division_id", division.ID))
}
