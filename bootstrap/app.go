package bootstrap

import (
	"context"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/commands"
	"app/database/migrations"
	"app/database/schema"
	"app/jobs"
	"app/models"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(inertia.Middleware{
				Share:     share,
				ErrorPage: "Error",
			})
			m.Web.Append(htmlLang{})
			m.Web.Append(mainCanonical{})
		},
		Views: resources.Views,
		// The host has injected CACHE_STORE=memory and QUEUE_CONNECTION=sync over
		// the image's values, so production pins both to Redis whenever it is set.
		Configure: func(cfg *config.Config, env *config.Env) {
			if cfg.App.Env == config.Production && env.String("REDIS_URL", "") != "" {
				cfg.Cache.Store = "redis"
				cfg.Queue.Default = "redis"
			}
		},
		Head: head.Config{
			// The port mirrors the main site, so search engines index only the main site.
			Defaults: head.Head{
				TitleTemplate: "%s · Jefferson Gonçalves",
				Robots:        "noindex, follow",
				Type:          "website",
				SiteName:      "Jefferson Gonçalves",
			},
			Errors: func(int) head.Head {
				return head.Head{Robots: "noindex, follow"}
			},
		},

		// Production runs Postgres; SQLite only backs the tests.
		Drivers:    []db.Driver{postgres.Driver, sqlite.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,

		Commands: commands.All,
		Jobs:     jobs.All,
		// The server only queues the sync; the entrypoint's queue:work runs it.
		Ticks: []laravel.Tick{{
			Name:        "sync-projects",
			Every:       time.Hour,
			Immediately: true,
			When:        func(host laravel.Host) bool { return host.IsServer() },
			Run: func(ctx context.Context) error {
				_, err := queue.Dispatch(ctx, jobs.SyncCatalogue{})
				return err
			},
		}},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"locale":  models.PathLocale(r.URL.Path),
		"locales": models.Locales,
		"mainUrl": services.From(r).MainURL,
		"stack":   "go",
	}, nil
}

// htmlLang sets the root view's <html lang> to the page's locale...
type htmlLang struct{}

func (htmlLang) Handle(r *web.Request, next web.Next) *web.Response {
	inertia.ViewData(r, "lang", strings.ReplaceAll(models.PathLocale(r.URL.Path), "_", "-"))

	return next(r)
}

// mainCanonical points every page's canonical at the same page on the main site,
// keeping only the page number so paginated listings stay distinct.
type mainCanonical struct{}

func (mainCanonical) Handle(r *web.Request, next web.Next) *web.Response {
	target := strings.TrimRight(services.From(r).MainURL, "/") + r.URL.Path
	if page := r.URL.Query().Get("page"); page != "" {
		target += "?" + url.Values{"page": {page}}.Encode()
	}
	head.Merge(r, head.Head{Canonical: head.CanonicalURL(target)})

	return next(r)
}
