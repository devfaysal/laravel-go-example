package upazilas

import (
	"app/handlers/locations"
	"github.com/devfaysal/laravel-bangladesh-geocode-go/models"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"
)

func Index(r *web.Request) *web.Response {
	district, err := model.FromRoute[models.District](r, "district")
	if err != nil {
		return web.Fail(err)
	}
	return locations.List(r, db.Table("upazilas").WhereEq("district_id", district.ID))
}
