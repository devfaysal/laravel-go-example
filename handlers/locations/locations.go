package locations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/web"
)

type option struct {
	ID     int64   `json:"id"`
	Name   string  `json:"name"`
	BnName *string `db:"bn_name" json:"bn_name"`
}

func Index(r *web.Request) *web.Response {
	divisions, err := options(r, db.Table("divisions"))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Locations", inertia.Props{"divisions": divisions})
}

func List(r *web.Request, query *db.Query) *web.Response {
	children, err := options(r, query)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(children)
}

func options(ctx context.Context, query *db.Query) ([]option, error) {
	return query.Select("id", "name", "bn_name").OrderBy("name").OrderBy("id").Get[option](ctx)
}
