package routes

import (
	"net/http"
	"slices"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/about"
	"app/handlers/contact"
	"app/handlers/editorial"
	"app/handlers/feeds"
	"app/handlers/home"
	"app/handlers/links"
	"app/handlers/llms"
	"app/handlers/mcp"
	"app/handlers/opensource"
	"app/handlers/privacy"
	"app/handlers/projects"
	"app/handlers/sitemap"
	"app/handlers/sponsors"
	"app/handlers/stack"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", func(r *web.Request) *web.Response {
		return web.Redirect("/"+preferredLocale(r)).WithHeader("Vary", "Accept-Language")
	})
	route.Get("/sitemap.xml", sitemap.Index)
	route.Get("/llms.txt", llms.Index)

	// Pre-i18n URLs still linked from elsewhere 301 to their locale-prefixed page, query kept.
	for _, path := range legacyPaths {
		route.Get(path, legacy)
	}

	// Literal home routes: a /{locale} pattern also matches /favicon.ico and every other
	// root file, and its Where miss answers 404 instead of falling through to public/.
	for _, locale := range models.Locales {
		route.Get("/"+locale, home.Index)
	}

	localized := route.Prefix("/{locale}").Where("locale", routing.Matches(strings.Join(models.Locales, "|")))
	localized.Get("/projects", projects.Index).Name("projects.index")
	localized.Get("/projects/{slug}", projects.Show).Name("projects.show")

	for section := range models.EditorialSections {
		localized.Get("/"+section, editorial.Index).Name(section + ".index")
		localized.Get("/"+section+"/feed", feeds.Show).Name(section + ".feed")
		localized.Get("/"+section+"/{slug}", projects.Show).Name(section + ".show")
	}

	localized.Get("/links", links.Index).Name("links.index")
	localized.Get("/links/{slug}", projects.Show).Name("links.show")

	localized.Get("/stack", stack.Index).Name("stack")
	localized.Get("/open-source", opensource.Index).Name("open-source")
	localized.Get("/sponsors", sponsors.Index).Name("sponsors")
	localized.Get("/about", about.Index).Name("about")
	localized.Get("/contact", contact.Index).Name("contact")
	localized.Get("/privacy", privacy.Index).Name("privacy")
	localized.Get("/developers/mcp", mcp.Index).Name("mcp")

	// A legacy /{section}/{slug} pattern would conflict with /{locale}/{section}, so those land here.
	route.Fallback(func(r *web.Request) *web.Response {
		if parts := strings.Split(r.URL.Path, "/"); len(parts) == 3 && parts[2] != "" && slices.Contains(legacySections, parts[1]) {
			return legacy(r)
		}

		return web.Abort(http.StatusNotFound)
	})
}

var (
	legacyPaths = []string{
		"/about", "/projects", "/articles", "/articles/feed", "/news", "/news/feed", "/blog", "/blog/feed",
		"/links", "/open-source", "/stack", "/sponsors", "/developers/mcp", "/privacy", "/contact",
	}
	legacySections = []string{"projects", "articles", "news", "blog", "links"}
)

func legacy(r *web.Request) *web.Response {
	target := "/" + preferredLocale(r) + r.URL.Path
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}

	return web.Redirect(target).WithStatus(http.StatusMovedPermanently).WithHeader("Vary", "Accept-Language")
}

// preferredLocale is the first Accept-Language the site serves, else English.
func preferredLocale(r *web.Request) string {
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag := strings.ToLower(strings.TrimSpace(strings.SplitN(part, ";", 2)[0]))
		for _, locale := range models.Locales {
			if tag == strings.ToLower(strings.ReplaceAll(locale, "_", "-")) || strings.SplitN(tag, "-", 2)[0] == strings.ToLower(locale[:2]) {
				return locale
			}
		}
	}

	return "en"
}
