// Package sitemap serves /sitemap.xml: every page and indexable row in each locale,
// with hreflang alternates so crawlers treat the five translations as one page.
package sitemap

import (
	"fmt"
	"html"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/urls"
	"go.laravel.com/web"

	"app/models"
)

// pages mirrors the main site's SitemapGenerator: path, changefreq, priority.
var pages = [][3]string{
	{"", "daily", "1.0"},
	{"/blog", "weekly", "0.9"},
	{"/projects", "daily", "0.9"},
	{"/articles", "daily", "0.9"},
	{"/news", "daily", "0.9"},
	{"/links", "weekly", "0.8"},
	{"/open-source", "weekly", "0.8"},
	{"/about", "monthly", "0.6"},
	{"/stack", "monthly", "0.6"},
	{"/sponsors", "monthly", "0.5"},
	{"/developers/mcp", "monthly", "0.4"},
	{"/contact", "yearly", "0.3"},
	{"/privacy", "yearly", "0.3"},
}

var rows = map[string][2]string{
	"blog":     {"monthly", "0.8"},
	"articles": {"monthly", "0.6"},
	"news":     {"monthly", "0.6"},
	"links":    {"monthly", "0.5"},
	"projects": {"weekly", "0.7"},
}

func Index(r *web.Request) *web.Response {
	projects, err := model.Query[models.Project]().WhereEq("indexable", true).OrderBy("slug").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	var xml strings.Builder
	xml.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n" +
		"<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\" xmlns:xhtml=\"http://www.w3.org/1999/xhtml\">\n")

	for _, page := range pages {
		write(r, &xml, page[0], page[1], page[2])
	}
	for _, project := range projects {
		section := models.Section(project.Category)
		write(r, &xml, "/"+section+"/"+project.Slug, rows[section][0], rows[section][1])
	}
	xml.WriteString("</urlset>\n")

	return web.Text(xml.String()).WithHeader("Content-Type", "application/xml; charset=utf-8")
}

func write(r *web.Request, xml *strings.Builder, path, frequency, priority string) {
	at := func(locale string) string { return html.EscapeString(urls.To(r, "/"+locale+path)) }

	var alternates strings.Builder
	for _, locale := range models.Locales {
		fmt.Fprintf(&alternates, `<xhtml:link rel="alternate" hreflang="%s" href="%s"/>`, strings.ReplaceAll(locale, "_", "-"), at(locale))
	}
	fmt.Fprintf(&alternates, `<xhtml:link rel="alternate" hreflang="x-default" href="%s"/>`, at("en"))

	for _, locale := range models.Locales {
		fmt.Fprintf(xml, "<url><loc>%s</loc>%s<changefreq>%s</changefreq><priority>%s</priority></url>\n", at(locale), alternates.String(), frequency, priority)
	}
}
