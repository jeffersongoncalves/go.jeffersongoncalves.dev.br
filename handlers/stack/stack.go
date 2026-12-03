// Package stack serves /stack: the tools that build and run the site.
package stack

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Index(r *web.Request) *web.Response {
	site, err := actions.Site(r)
	if err != nil {
		return web.Fail(err)
	}

	text := site.CopyFor(r.PathValue("locale"), "stack", "seo")
	head.Merge(r, head.Head{Title: actions.Text(text["stack"], "title"), Description: actions.Text(text["seo"], "stack")})

	return inertia.Render("Stack", inertia.Props{
		"copy":  text["stack"],
		"items": site.Stack,
	})
}
