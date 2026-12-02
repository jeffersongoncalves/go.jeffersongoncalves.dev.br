package routes

import (
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/home"
	"app/handlers/projects"
	"app/models"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", preferredLocale)

	localized := route.Prefix("/{locale}").Where("locale", routing.Matches(strings.Join(models.Locales, "|")))
	localized.Get("/", home.Index).Name("home")
	localized.Get("/projects", projects.Index).Name("projects.index")
	localized.Get("/projects/{slug}", projects.Show).Name("projects.show")

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// preferredLocale sends a bare / to the first Accept-Language the site serves, else English.
func preferredLocale(r *web.Request) *web.Response {
	for _, part := range strings.Split(r.Header.Get("Accept-Language"), ",") {
		tag := strings.ToLower(strings.TrimSpace(strings.SplitN(part, ";", 2)[0]))
		for _, locale := range models.Locales {
			if tag == strings.ToLower(strings.ReplaceAll(locale, "_", "-")) || strings.SplitN(tag, "-", 2)[0] == strings.ToLower(locale[:2]) {
				return web.Redirect("/" + locale)
			}
		}
	}

	return web.Redirect("/en")
}
