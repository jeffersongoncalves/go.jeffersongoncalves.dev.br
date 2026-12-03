// Package links serves the /links hub: sites, channels, videos, learning resources and lists.
package links

import (
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type section struct {
	Category string           `json:"category"`
	Anchor   string           `json:"anchor"`
	Items    []models.Project `json:"items"`
}

// ponytail: every link in one response, filtered in the browser; paginate per section if it grows past a few hundred.
func Index(r *web.Request) *web.Response {
	categories := make([]string, 0, len(models.LinkCategories))
	for _, link := range models.LinkCategories {
		categories = append(categories, link.Category)
	}

	rows, err := model.Query[models.Project]().WhereIn("category", categories).OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	sections := []section{}
	for _, link := range models.LinkCategories {
		current := section{Category: link.Category, Anchor: link.Anchor}
		for _, row := range rows {
			if row.Category == link.Category {
				current.Items = append(current.Items, row)
			}
		}
		if len(current.Items) > 0 {
			sections = append(sections, current)
		}
	}

	labels, err := model.Query[models.Category]().WhereIn("value", categories).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	title, lede := actions.Heading(r, r.PathValue("locale"), "links")
	head.Merge(r, head.Head{Title: title, Description: lede})

	return inertia.Render("Links/Index", inertia.Props{
		"heading":    title,
		"lede":       lede,
		"sections":   sections,
		"categories": labels,
	})
}
