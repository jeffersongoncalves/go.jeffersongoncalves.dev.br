// Package opensource serves /open-source: the numbers behind the work.
package opensource

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	site, err := actions.Site(r)
	if err != nil {
		return web.Fail(err)
	}

	top, err := models.Catalogue().OrderByDesc("stars").OrderBy("id").Limit(6).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	text := site.CopyFor(r.PathValue("locale"), "os", "home", "common", "seo")
	head.Merge(r, head.Head{Title: actions.Text(text["os"], "page_title"), Description: actions.Text(text["seo"], "open_source")})

	return inertia.Render("OpenSource", inertia.Props{
		"copy": map[string]any{
			"os":     text["os"],
			"common": text["common"],
			"home":   map[string]any{"sponsors_body": text["home"]["sponsors_body"]},
		},
		"stats":       site.Stats,
		"top":         top,
		"categories":  categories,
		"sponsorsUrl": site.Social["sponsors"],
	})
}
