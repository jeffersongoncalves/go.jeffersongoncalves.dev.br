// Package contact serves /contact: email, issues and social links.
package contact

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

	text := site.CopyFor(r.PathValue("locale"), "contact")["contact"]
	head.Merge(r, head.Head{Title: actions.Text(text, "title"), Description: actions.Text(text, "sub")})

	return inertia.Render("Contact", inertia.Props{
		"copy":   text,
		"email":  site.Social["email"],
		"github": site.Social["github"],
		"social": []map[string]string{
			{"name": "LinkedIn", "url": site.Social["linkedin"]},
			{"name": "Mastodon", "url": site.Social["mastodon"]},
			{"name": "X", "url": site.Social["x"]},
		},
	})
}
