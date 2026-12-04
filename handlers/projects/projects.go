package projects

import (
	"context"
	"net/http"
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

	query := models.Catalogue()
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

	categories, err := model.Query[models.Category]().WhereGt("projects", 0).WhereNotIn("value", models.NonCatalogue()).OrderByDesc("projects").Get(r)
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

	// Each row has one canonical section; /projects/{slug} for an article 301s to /articles/{slug}.
	locale := r.PathValue("locale")
	section := models.Section(project.Category)
	if strings.Split(r.URL.Path, "/")[2] != section {
		return web.Redirect("/" + locale + "/" + section + "/" + project.Slug).WithStatus(http.StatusMovedPermanently)
	}

	categories, err := model.Query[models.Category]().Get(r)
	if err != nil {
		return web.Fail(err)
	}

	content := ""
	if project.Content != nil {
		content = models.Translated(project.Content.V, locale)
	}

	head.Merge(r, head.Head{Title: project.Name, Description: description(project, locale)})
	if !project.Indexable {
		head.Merge(r, head.Head{Robots: "noindex, nofollow"})
	}

	return inertia.Render("Projects/Show", inertia.Props{
		"project":    project,
		"categories": categories,
		"section":    section,
		"content":    content,
		"external":   external(project, section),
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
	if title := models.Translated(project.Title.V, locale); title != "" {
		return title
	}

	return project.Name
}

// external is the link an editorial or site page points readers to, as the main site picks it.
func external(project models.Project, section string) *string {
	if _, editorial := models.EditorialSections[section]; !editorial && project.Category != "website" {
		return nil
	}
	for _, link := range []*string{project.DocsURL, project.DemoURL, project.GithubURL} {
		if link != nil && *link != "" {
			return link
		}
	}

	return nil
}
