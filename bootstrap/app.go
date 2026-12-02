package bootstrap

import (
	"context"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/mysql"
	"go.laravel.com/db/postgres"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
	"app/commands"
	"app/database/migrations"
	"app/database/schema"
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
		},
		Views: resources.Views,
		Head: head.Config{
			Defaults: head.Head{
				TitleTemplate: "%s · Jefferson Gonçalves",
				Canonical:     head.CurrentURL("page"),
				Type:          "website",
				SiteName:      "Jefferson Gonçalves",
			},
			Errors: func(int) head.Head {
				return head.Head{Robots: "noindex, follow"}
			},
		},

		// Postgres/MySQL too: Kronn injects DATABASE_URL for its provisioned database.
		Drivers:    []db.Driver{sqlite.Driver, postgres.Driver, mysql.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,

		Commands: commands.All,
		Ticks: []laravel.Tick{{
			Name:        "sync-projects",
			Every:       time.Hour,
			Immediately: true,
			When:        func(host laravel.Host) bool { return host.IsServer() },
			Run: func(ctx context.Context) error {
				_, err := actions.SyncCatalogue(ctx)
				return err
			},
		}},

		Services: laravel.BuildServices(services.New),
	}
}

func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		"locale":  models.Locale(r.PathValue("locale")),
		"locales": models.Locales,
		"mainUrl": services.From(r).MainURL,
		"stack":   "go",
	}, nil
}

// htmlLang sets the root view's <html lang> to the page's locale...
type htmlLang struct{}

func (htmlLang) Handle(r *web.Request, next web.Next) *web.Response {
	inertia.ViewData(r, "lang", strings.ReplaceAll(models.Locale(r.PathValue("locale")), "_", "-"))

	return next(r)
}
