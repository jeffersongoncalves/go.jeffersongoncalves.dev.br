// Package about serves /about: the trajectory, education and principles.
package about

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

	text := site.CopyFor(r.PathValue("locale"), "about", "nav", "seo", "common")
	about := text["about"]
	head.Merge(r, head.Head{Title: actions.Text(text["nav"], "about"), Description: actions.Text(text["seo"], "about")})

	return inertia.Render("About", inertia.Props{
		"copy": map[string]any{
			"about":  about,
			"common": map[string]any{"view_projects": text["common"]["view_projects"], "view_github": text["common"]["view_github"]},
		},
		// The main site hard-codes these values in its view too.
		"metadata": []map[string]string{
			{"label": actions.Text(about, "location"), "value": "Assis, SP — BR"},
			{"label": actions.Text(about, "timezone"), "value": "BRT (UTC-3)"},
			{"label": actions.Text(about, "experience"), "value": actions.Text(about, "experience_v")},
			{"label": actions.Text(about, "main_stack"), "value": "Laravel · Filament"},
			{"label": actions.Text(about, "github_label"), "value": "@jeffersongoncalves"},
		},
		"timeline":   site.Timeline,
		"education":  site.Education,
		"principles": site.Principles,
		"githubUrl":  site.Social["github"],
	})
}
