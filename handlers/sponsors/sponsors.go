// Package sponsors serves /sponsors: the ways to fund the work.
package sponsors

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

	text := site.CopyFor(r.PathValue("locale"), "sponsors", "nav")
	head.Merge(r, head.Head{Title: actions.Text(text["nav"], "sponsors"), Description: actions.Text(text["sponsors"], "sub")})

	return inertia.Render("Sponsors", inertia.Props{
		"copy":           text["sponsors"],
		"publicSponsors": site.Stats["public_sponsors"],
		"channels": []map[string]string{
			{"key": "github_sponsors", "sub": "github_sub", "url": site.Social["sponsors"]},
			{"key": "buymeacoffee", "sub": "buymeacoffee_sub", "url": site.Social["buymeacoffee"]},
			{"key": "patreon", "sub": "patreon_sub", "url": site.Social["patreon"]},
		},
	})
}
