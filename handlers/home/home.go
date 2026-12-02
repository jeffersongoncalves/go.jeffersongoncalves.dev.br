package home

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	featured, err := model.Query[models.Project]().
		WhereEq("featured", true).
		OrderByDesc("stars").
		OrderBy("id").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	stats := map[string]int{}
	for key, query := range map[string]*model.Builder[models.Project]{
		"total":    model.Query[models.Project](),
		"mine":     model.Query[models.Project]().WhereEq("mine", true),
		"filament": model.Query[models.Project]().WhereEq("category", "filament_plugin").WhereEq("mine", true),
		"laravel":  model.Query[models.Project]().WhereEq("category", "laravel_package").WhereEq("mine", true),
	} {
		if stats[key], err = query.Count(r); err != nil {
			return web.Fail(err)
		}
	}

	categories, err := model.Query[models.Category]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Laravel, Filament & open source", Description: "Open-source Laravel and Filament packages by Jefferson Gonçalves — this copy of the site runs on Laravel for Go."})

	return inertia.Render("Home", inertia.Props{
		"featured":   featured,
		"stats":      stats,
		"categories": categories,
	})
}
