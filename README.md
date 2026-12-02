# go.jeffersongoncalves.dev.br

The public side of [jeffersongoncalves.dev.br](https://jeffersongoncalves.dev.br) ported to [Laravel for Go](https://laravel.com/go), with Inertia and Vue. Sibling port: [rust.jeffersongoncalves.dev.br](https://github.com/jeffersongoncalves/rust.jeffersongoncalves.dev.br) (same frontend, Laravel for Rust backend).

> Laravel for Go is in beta, so this site may break on framework updates.

## What it serves

- `/{locale}`: home with featured projects and catalogue stats
- `/{locale}/projects`: the catalogue, with search, category, origin and sort filters and topic chips
- `/{locale}/projects/{slug}`: a project page; the README loads as a deferred prop

Locales: `pt_BR`, `en`, `es`, `fr`, `de`. A bare `/` redirects by `Accept-Language`.

## Data

The site keeps its own SQLite database, a mirror of the main site's catalogue:

- the `sync-projects` tick pulls `GET /api/export/projects` from the main site on boot and then hourly. Rows the main site stops publishing are deleted.
- READMEs come from `GET /api/export/projects/{slug}/readme`, already sanitized by the main site, and are cached for 24 hours.
- `projects:sync` runs a sync by hand.

| Env | Meaning |
| --- | --- |
| `MAIN_SITE_URL` | Main site base URL (default `https://jeffersongoncalves.dev.br`) |
| `EXPORT_API_TOKEN` | Bearer token, the same value as the main site's `EXPORT_API_TOKEN` |
| `APP_KEY` | `./app key:generate --show` |
| `APP_URL` | `https://go.jeffersongoncalves.dev.br` |

## Development

```shell
pnpm install && pnpm run build
cp .env.example .env && go run . key:generate && go run . migrate
go run .            # http://127.0.0.1:8000
go test ./...
```

## Docker

```shell
docker build -t go-site .
docker run -p 8000:8000 -e APP_KEY=... -e APP_URL=... -e EXPORT_API_TOKEN=... -v go-site-storage:/app/storage go-site
```

## License

MIT
