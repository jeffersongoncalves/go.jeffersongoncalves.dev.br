// Package editorial serves the dated sections: /articles, /news and /blog.
package editorial

import (
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// Section reads the editorial section from the request path (/{locale}/{section}/...).
func Section(r *web.Request) string {
	return strings.Split(r.URL.Path, "/")[2]
}

// Newest lists a section's rows newest first, undated ones last.
func Newest(section string) *model.Builder[models.Project] {
	return model.Query[models.Project]().
		WhereEq("category", models.EditorialSections[section]).
		OrderByRaw("published_at is null").
		OrderByDesc("published_at").
		OrderBy("id")
}

func Index(r *web.Request) *web.Response {
	section := Section(r)

	posts, err := Newest(section).Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	title, lede := actions.Heading(r, r.PathValue("locale"), section)
	head.Merge(r, head.Head{Title: title, Description: lede})

	return inertia.Render("Editorial/Index", inertia.Props{
		"section": section,
		"heading": title,
		"lede":    lede,
		"posts":   posts,
	})
}
