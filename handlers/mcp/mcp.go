// Package mcp serves /developers/mcp: how to point an AI assistant at the
// main site's MCP server. The server itself only runs on the main site.
package mcp

import (
	"strings"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
	"app/services"
)

func Index(r *web.Request) *web.Response {
	site, err := actions.Site(r)
	if err != nil {
		return web.Fail(err)
	}

	locale := r.PathValue("locale")
	text := site.CopyFor(locale, "mcp_guide", "seo")
	head.Merge(r, head.Head{Title: actions.Text(text["mcp_guide"], "title"), Description: actions.Text(text["seo"], "mcp_guide")})

	return inertia.Render("Mcp", inertia.Props{
		"copy":     text["mcp_guide"],
		"endpoint": strings.TrimRight(services.From(r).MainURL, "/") + "/mcp",
		// Sanitized by the main site's export.
		"body": models.Translated(site.McpBody, locale),
	})
}
