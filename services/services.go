package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

type Services struct {
	MainURL string
	Export  *httpclient.Client
}

func New(env *config.Env, app *laravel.App) Services {
	mainURL := env.String("MAIN_SITE_URL", "https://jeffersongoncalves.dev.br")

	return Services{
		MainURL: mainURL,
		Export: httpclient.BaseURL(mainURL).
			Token(env.String("EXPORT_API_TOKEN", "")).
			AcceptJSON(),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
