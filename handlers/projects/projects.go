package projects

import (
	"context"
	"net/url"
	"regexp"
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

var topicPattern = regexp.MustCompile(`^[a-z0-9-]{1,50}$`)

type Filters struct {
	Search string `json:"search"`
	Cat    string `json:"cat"`
	Source string `json:"source"`
	Sort   string `json:"sort"`
	Topic  string `json:"topic"`
}

func Index(r *web.Request) *web.Response {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}
	filters = normalize(filters)

	query := model.Query[models.Project]()
	if filters.Cat != "" {
		query = query.WhereEq("category", filters.Cat)
	}
	if filters.Source == "own" {
		query = query.WhereEq("mine", true)
	}
	if filters.Topic != "" {
		query = query.WhereJSONContains("topics", filters.Topic)
	}
	if search := strings.TrimSpace(filters.Search); search != "" {
		like := "%" + strings.NewReplacer(`\`, `\\`, "%", `\%`, "_", `\_`).Replace(search) + "%"
		query = query.WhereGroup(func(q *model.Builder[models.Project]) *model.Builder[models.Project] {
			return q.WhereLike("name", like, false).OrWhereLike("repo", like, false)
		})
	}
	switch filters.Sort {
	case "downloads":
		query = query.OrderByDesc("downloads")
	case "name":
		query = query.OrderBy("name")
	default:
		query = query.OrderByDesc("stars")
	}

	projects, err := query.OrderBy("id").Paginate(r, r.Page(12))
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().WhereGt("projects", 0).OrderByDesc("projects").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: "Projects", Description: "Laravel, Filament and open-source projects, searchable by category, topic and popularity."})

	return inertia.Render("Projects/Index", inertia.Props{
		"projects": projects.Appends(url.Values{
			"search": {filters.Search},
			"cat":    {filters.Cat},
			"source": {filters.Source},
			"sort":   {filters.Sort},
			"topic":  {filters.Topic},
		}),
		"filters":    filters,
		"categories": categories,
	})
}

func Show(r *web.Request) *web.Response {
	project, err := model.Query[models.Project]().WhereEq("slug", r.PathValue("slug")).First(r)
	if err != nil {
		return web.Fail(err)
	}

	categories, err := model.Query[models.Category]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	head.Merge(r, head.Head{Title: project.Name, Description: description(project, r.PathValue("locale"))})
	if !project.Indexable {
		head.Merge(r, head.Head{Robots: "noindex, follow"})
	}

	return inertia.Render("Projects/Show", inertia.Props{
		"project":    project,
		"categories": categories,
		"readme": inertia.Defer(func(ctx context.Context) (*string, error) {
			return actions.Readme(ctx, project)
		}),
	})
}

func normalize(f Filters) Filters {
	if f.Source != "all" {
		f.Source = "own"
	}
	if f.Sort != "downloads" && f.Sort != "name" {
		f.Sort = "stars"
	}
	if !topicPattern.MatchString(f.Topic) {
		f.Topic = ""
	}
	if len(f.Search) > 100 {
		f.Search = f.Search[:100]
	}

	return f
}

func description(project models.Project, locale string) string {
	short := strings.ToLower(models.Locale(locale)[:2])
	if title := project.Title.V[short]; title != "" {
		return title
	}
	if title := project.Title.V["en"]; title != "" {
		return title
	}

	return project.Name
}
