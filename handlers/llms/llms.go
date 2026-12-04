// Package llms serves /llms.txt (llmstxt.org): a plain-text map of the site for language models.
package llms

import (
	"fmt"
	"strings"

	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/handlers/editorial"
	"app/models"
)

var pages = [][3]string{
	{"", "Home", "overview, featured work and live stats"},
	{"/about", "About", "background, experience and working principles"},
	{"/projects", "Projects", "searchable catalogue of plugins, packages and starter kits"},
	{"/articles", "Articles", "technical writing and notes"},
	{"/news", "News", "curated tech and market news"},
	{"/links", "Links", "curated external resources, sites and channels"},
	{"/open-source", "Open Source", "maintained packages and contribution stats"},
	{"/stack", "Stack", "the Go stack powering this port"},
	{"/sponsors", "Sponsors", "GitHub Sponsors and supporters"},
	{"/developers/mcp", "MCP Server", "how to query this portfolio from an AI assistant via MCP"},
}

func Index(r *web.Request) *web.Response {
	lines := []string{
		"# Jefferson Gonçalves",
		"",
		"> Full-stack developer (Laravel, Livewire, Filament). Maintainer of open-source Filament plugins, " +
			"Laravel packages and starter kits, all MIT-licensed, with CI, tests and regular releases.",
		"",
		"The Laravel for Go port of jeffersongoncalves.dev.br. Every page is available in " +
			"English, Portuguese (Brazil), Spanish, French and German.",
		"",
		"## Pages",
	}
	for _, page := range pages {
		lines = append(lines, fmt.Sprintf("- [%s](%s): %s", page[1], urls.To(r, "/en"+page[0]), page[2]))
	}

	mine, err := models.Catalogue().WhereEq("mine", true).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	lines = section(r, lines, "Open Source Projects", mine)

	for _, s := range [][2]string{{"Blog", "blog"}, {"Articles", "articles"}, {"News", "news"}} {
		rows, err := editorial.Newest(s[1]).Get(r)
		if err != nil {
			return web.Fail(err)
		}
		lines = section(r, lines, s[0], rows)
	}

	return web.Text(strings.Join(lines, "\n")+"\n").WithHeader("Content-Type", "text/plain; charset=utf-8")
}

func section(r *web.Request, lines []string, heading string, projects []models.Project) []string {
	lines = append(lines, "", "## "+heading)
	for _, project := range projects {
		line := fmt.Sprintf("- [%s](%s)", project.Name, urls.To(r, "/en/"+models.Section(project.Category)+"/"+project.Slug))
		if title := models.Translated(project.Title.V, "en"); title != "" && title != project.Name {
			line += ": " + title
		}
		lines = append(lines, line)
	}

	return lines
}
